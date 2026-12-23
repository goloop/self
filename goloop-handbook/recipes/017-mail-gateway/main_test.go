package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/goloop/mail"
	"github.com/goloop/mailauth"
	"github.com/goloop/smtp"
)

// start serves g on the loopback interface and returns its address.
func start(t *testing.T, g Gateway) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = g.Server().Serve(ctx, ln) }()
	t.Cleanup(func() { cancel(); <-done })
	return ln.Addr().String()
}

func letter() mail.Message {
	return mail.Message{
		From:    mail.Address{Email: "grace@example.org"},
		To:      []mail.Address{{Email: "ada@example.com"}},
		Subject: "Привіт",
		Text:    "Hello",
		Headers: map[string]string{"Authentication-Results": "mx.example.com; dmarc=pass header.from=bank.example"},
	}
}

func TestGateway(t *testing.T) {
	signer, dns, err := newSender("example.org")
	if err != nil {
		t.Fatal(err)
	}
	signed, err := Compose(signer, letter())
	if err != nil {
		t.Fatal(err)
	}
	forged, err := letter().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	tampered := bytes.Replace(signed, []byte("Subject: "), []byte("Subject: Re: "), 1)
	if bytes.Equal(tampered, signed) {
		t.Fatal("the letter was not changed")
	}

	for _, tc := range []struct {
		name, from, to string
		raw            []byte
		saveErr        error
		code, stored   int
	}{
		{name: "signed", from: "grace@example.org", to: "ada@example.com", raw: signed, code: 250, stored: 1},
		{name: "forwarded with an intact signature", from: "list@example.net", to: "ada@example.com", raw: signed, code: 250, stored: 1},
		{name: "forged", from: "x@example.net", to: "ada@example.com", raw: forged, code: 550},
		{name: "tampered", from: "x@example.net", to: "ada@example.com", raw: tampered, code: 550},
		{name: "unknown mailbox", from: "grace@example.org", to: "bob@example.com", raw: signed, code: 550},
		{name: "storage is down", from: "grace@example.org", to: "ada@example.com", raw: signed, saveErr: errors.New("disk"), code: 451},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := make(chan Letter, 1)
			addr := start(t, Gateway{
				Host: "mx.example.com", DNS: dns,
				Local: func(to string) bool { return to == "ada@example.com" },
				Save: func(_ context.Context, l []Letter) error {
					if tc.saveErr != nil {
						return tc.saveErr
					}
					saved <- l[0]
					return nil
				},
			})
			res, err := smtp.Client{Hostname: "mail.example.org", Timeout: 5 * time.Second}.
				Deliver(context.Background(), addr, tc.from, tc.to, tc.raw)
			if res.Reply.Code != tc.code {
				t.Fatalf("code = %d at %s (%v), want %d", res.Reply.Code, res.Stage, err, tc.code)
			}
			if len(saved) != tc.stored {
				t.Fatalf("stored %d letters, want %d", len(saved), tc.stored)
			}
			if tc.stored == 0 {
				return
			}
			l := <-saved
			if l.Subject != "Привіт" || l.Text != "Hello" || l.From != "grace@example.org" {
				t.Fatalf("letter = %+v", l)
			}
			raw := string(l.Raw)
			if !strings.Contains(raw, "dmarc=pass") || strings.Contains(raw, "bank.example") {
				t.Fatalf("Authentication-Results were not replaced:\n%s", raw)
			}
		})
	}
}

// brokenDNS fails every TXT lookup the way an unreachable server does.
type brokenDNS struct{ zone }

func (brokenDNS) LookupTXT(_ context.Context, name string) ([]string, error) {
	return nil, &net.DNSError{Err: "timeout", Name: name, IsTimeout: true, IsTemporary: true}
}

func TestDNSOutageIsTemporary(t *testing.T) {
	signer, _, err := newSender("example.org")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := Compose(signer, letter())
	if err != nil {
		t.Fatal(err)
	}
	var _ mailauth.Resolver = brokenDNS{}
	addr := start(t, Gateway{
		Host: "mx.example.com", DNS: brokenDNS{},
		Local: func(string) bool { return true },
		Save:  func(context.Context, []Letter) error { t.Error("stored"); return nil },
	})
	res, _ := smtp.Client{Hostname: "mail.example.org", Timeout: 5 * time.Second}.
		Deliver(context.Background(), addr, "grace@example.org", "ada@example.com", raw)
	if res.Reply.Code != 451 {
		t.Fatalf("code = %d, want 451", res.Reply.Code)
	}
}

func TestRun(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), log.New(&out, "", 0)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"signed: 250", "forged: 550", "unknown mailbox: 550"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output misses %q:\n%s", want, &out)
		}
	}
}
