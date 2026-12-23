// Command 017-mail-gateway receives a letter over SMTP, checks who sent it,
// and stores the parsed result. It runs both sides on the loopback interface.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/goloop/mail"
	"github.com/goloop/mailauth"
	"github.com/goloop/message"
	"github.com/goloop/smtp"
)

// Letter is what the application keeps. Raw is the message as received, with
// our own Authentication-Results on top.
type Letter struct {
	To      string
	From    string
	Subject string
	Text    string
	Raw     []byte
}

// Gateway accepts mail for local recipients.
type Gateway struct {
	Host  string
	DNS   mailauth.Resolver
	Local func(address string) bool
	// Save must store the letter for every recipient before returning nil.
	Save func(context.Context, []Letter) error
}

// Server connects the gateway's policy to the SMTP session.
func (g Gateway) Server() smtp.Server {
	return smtp.Server{
		Hostname: g.Host,
		MaxBytes: 1 << 20,
		Handler: smtp.Handler{
			Recipient: func(_ context.Context, _ smtp.Envelope, to string) error {
				if !g.Local(to) {
					return smtp.Reject(550, "5.1.1", "No such mailbox")
				}
				return nil
			},
			Data: g.receive,
		},
	}
}

func (g Gateway) receive(ctx context.Context, env smtp.Envelope, r io.Reader) error {
	raw, err := io.ReadAll(r) // the server already enforces MaxBytes
	if err != nil {
		return err
	}
	m, err := message.Parse(raw, message.Options{})
	if err != nil {
		return smtp.Reject(554, "5.6.0", "Malformed message")
	}
	from, err := m.Address("From")
	if err != nil {
		return smtp.Reject(554, "5.6.0", "One From address is required")
	}

	results, err := g.authenticate(ctx, env, raw, from.Address)
	if err != nil {
		return err
	}
	text, err := plainText(m)
	if err != nil {
		return smtp.Reject(554, "5.6.0", "Malformed MIME content")
	}
	// Remove results claimed by the sender, then add our own.
	stored, err := m.Rewrite(nil, "Authentication-Results")
	if err != nil {
		return err
	}
	stored = append([]byte(results), stored...)

	letters := make([]Letter, 0, len(env.To))
	for _, to := range env.To {
		letters = append(letters, Letter{
			To: to, From: from.Address, Subject: m.Subject(), Text: text, Raw: stored,
		})
	}
	// Any other error becomes a temporary refusal, so the sender retries.
	return g.Save(ctx, letters)
}

// authenticate returns the header to store, or a refusal.
func (g Gateway) authenticate(ctx context.Context, env smtp.Envelope, raw []byte, from string) (string, error) {
	peer, err := netip.ParseAddrPort(env.Remote.String())
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	author := from[strings.LastIndexByte(from, '@')+1:]
	spf := mailauth.SPF(ctx, g.DNS, peer.Addr().Unmap(), env.From, env.Hello)
	dkim := mailauth.Verify(ctx, g.DNS, raw, time.Time{})
	dmarc := mailauth.DMARC(ctx, g.DNS, author, false, spf.Result, dkim)

	switch {
	case dmarc.Status == mailauth.TempError:
		return "", smtp.Reject(451, "4.7.0", "Cannot check the sender right now")
	case dmarc.Status == mailauth.Fail && dmarc.Requested == "reject":
		return "", smtp.Reject(550, "5.7.1", "Refused by the policy of the author's domain")
	}
	return mailauth.AuthenticationResults(g.Host, spf.Result, dkim, dmarc), nil
}

var errFound = errors.New("found")

// plainText returns the first text/plain part.
func plainText(m *message.Message) (string, error) {
	var text string
	err := m.Walk(func(p message.Part) error {
		if p.Type != "text/plain" {
			return nil
		}
		text = strings.TrimSpace(string(p.Data))
		return errFound
	})
	if err != nil && !errors.Is(err, errFound) {
		return "", err
	}
	return text, nil
}

// Compose builds the letter and signs its exact bytes.
func Compose(s mailauth.Signer, letter mail.Message) ([]byte, error) {
	raw, err := letter.Bytes()
	if err != nil {
		return nil, err
	}
	field, err := s.Sign(raw) // only the DKIM-Signature field
	if err != nil {
		return nil, err
	}
	return append(field, raw...), nil
}

// zone is a DNS resolver for the demo and the tests. Production code passes
// net.DefaultResolver.
type zone map[string]string

func (z zone) LookupTXT(_ context.Context, name string) ([]string, error) {
	if v, ok := z[strings.TrimSuffix(name, ".")]; ok {
		return []string{v}, nil
	}
	return nil, notFound(name)
}

func (z zone) LookupNetIP(_ context.Context, _, name string) ([]netip.Addr, error) {
	return nil, notFound(name)
}

func (z zone) LookupMX(_ context.Context, name string) ([]*net.MX, error) {
	return nil, notFound(name)
}

func (z zone) LookupAddr(_ context.Context, addr string) ([]string, error) {
	return nil, notFound(addr)
}

func notFound(name string) error {
	return &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

// newSender creates a signing key and the DNS records that publish it.
func newSender(domain string) (mailauth.Signer, zone, error) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return mailauth.Signer{}, nil, err
	}
	record, err := mailauth.PublicRecord(pub)
	if err != nil {
		return mailauth.Signer{}, nil, err
	}
	return mailauth.Signer{Domain: domain, Selector: "s1", Key: key}, zone{
		"s1._domainkey." + domain: record,
		"_dmarc." + domain:        "v=DMARC1; p=reject",
		domain:                    "v=spf1 ip4:127.0.0.1 -all",
	}, nil
}

func main() {
	if err := run(context.Background(), log.New(log.Writer(), "", 0)); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, out *log.Logger) error {
	signer, dns, err := newSender("example.org")
	if err != nil {
		return err
	}
	gateway := Gateway{
		Host:  "mx.example.com",
		DNS:   dns,
		Local: func(to string) bool { return to == "ada@example.com" },
		Save: func(_ context.Context, letters []Letter) error {
			for _, l := range letters {
				out.Printf("stored for %s: %q from %s: %s", l.To, l.Subject, l.From, l.Text)
			}
			return nil
		},
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- gateway.Server().Serve(ctx, ln) }()
	defer func() { stop(); <-done }()

	letter := mail.Message{
		From:    mail.Address{Name: "Grace", Email: "grace@example.org"},
		To:      []mail.Address{{Email: "ada@example.com"}},
		Subject: "Привіт",
		Text:    "The compiler works.",
	}
	signed, err := Compose(signer, letter)
	if err != nil {
		return err
	}
	forged, err := letter.Bytes() // the same From, without a signature
	if err != nil {
		return err
	}

	client := smtp.Client{Hostname: "mail.example.org", Timeout: 10 * time.Second}
	for _, try := range []struct {
		name, from, to string
		raw            []byte
	}{
		{"signed", "grace@example.org", "ada@example.com", signed},
		{"forged", "someone@example.net", "ada@example.com", forged},
		{"unknown mailbox", "grace@example.org", "bob@example.com", signed},
	} {
		res, err := client.Deliver(ctx, ln.Addr().String(), try.from, try.to, try.raw)
		if err != nil && res.Reply.Code == 0 {
			return fmt.Errorf("%s: %w", try.name, err)
		}
		out.Printf("%s: %d at %s", try.name, res.Reply.Code, res.Stage)
	}
	return nil
}
