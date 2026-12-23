[« A catalog people edit by hand](16-yaml-catalog.md) · [Contents](../main.md)

---

# 17. Receive mail and check its sender

**Task.** Your service accepts email: replies to a support ticket, documents sent
to an import address, or mail for its own users. Anyone can write any address
into the From header, so the service must check the sender before it trusts the
letter, and it must not lose a letter it has accepted.

**Modules.** [`smtp`](https://github.com/goloop/smtp) speaks the protocol,
[`mailauth`](https://github.com/goloop/mailauth) checks SPF, DKIM and DMARC,
[`message`](https://github.com/goloop/message) parses the letter, and
[`mail`](https://github.com/goloop/mail) builds the outgoing one.

**Recipe.** [`recipes/017-mail-gateway`](../recipes/017-mail-gateway/)

## Refuse unknown recipients early

The server asks about each recipient before it reads the letter:

```go
Recipient: func(_ context.Context, _ smtp.Envelope, to string) error {
	if !g.Local(to) {
		return smtp.Reject(550, "5.1.1", "No such mailbox")
	}
	return nil
},
```

Accept only addresses you serve. A server that accepts everything becomes a relay
for other people's spam.

## Check the bytes you received

SPF looks at the connecting IP address, DKIM at the signature over the letter, and
DMARC ties both to the domain in the From header:

```go
spf := mailauth.SPF(ctx, g.DNS, peer.Addr().Unmap(), env.From, env.Hello)
dkim := mailauth.Verify(ctx, g.DNS, raw, time.Time{})
dmarc := mailauth.DMARC(ctx, g.DNS, author, false, spf.Result, dkim)
```

Verify the original bytes, before you change any header. The recipe then makes one
of three decisions:

- DNS did not answer: refuse with 451, and the sender retries later.
- DMARC failed and the domain asks for `reject`: refuse with 550.
- Anything else: accept, and store the result with the letter.

A failed SPF check alone is not a reason to refuse. A forwarded letter arrives from
another server, but its DKIM signature still holds, and DMARC passes.

`mailauth.DMARC` takes the author domain as existing here. If you want to honor
the policy for non-existent subdomains, use `mailauth.AssessDMARC` with a lookup
that recognizes NXDOMAIN.

## Do not trust a verdict you did not write

A sender can add its own `Authentication-Results: dmarc=pass`. Remove the field
before adding yours:

```go
stored, err := m.Rewrite(nil, "Authentication-Results")
if err != nil {
	return err
}
stored = append([]byte(results), stored...)
```

## Return nil only after saving

A nil error from `Data` tells the sender that the letter is yours now, and it will
delete its own copy. Commit to storage first. If saving fails, return the error:
the server answers 451, and the sender keeps the letter in its queue.

## Sign what you send

`mail` builds the MIME message, and `Signer.Sign` returns the `DKIM-Signature`
field for those exact bytes. Put it in front:

```go
raw, err := letter.Bytes()
if err != nil {
	return nil, err
}
field, err := s.Sign(raw) // only the DKIM-Signature field
if err != nil {
	return nil, err
}
return append(field, raw...), nil
```

Store the result and reuse it for retries. Each call to `Bytes` creates a new
Message-ID, so a rebuilt letter is a different letter.

## Run it

The program delivers a signed letter, a forged one with the same From, and one for
a mailbox that does not exist:

```
stored for ada@example.com: "Привіт" from grace@example.org: The compiler works.
signed: 250 at commit
forged: 550 at commit
unknown mailbox: 550 at rcpt
```

## Before production

- Set `TLSConfig` on the server so that it offers STARTTLS. The recipe runs on the
  loopback interface without TLS.
- Replace the in-memory `zone` with `net.DefaultResolver`.
- Behind a TCP load balancer, every letter seems to come from the balancer and SPF
  fails. Wrap the listener with
  [`proxyproto`](https://github.com/goloop/proxyproto) to restore the real address.
- To deliver mail to other domains, find their servers with
  [`maildns`](https://github.com/goloop/maildns).

## Takeaways

- Check recipients before the letter, and the sender before storage.
- Use 451 for your own problems and 550 for a final refusal.
- DMARC decides about the From domain. SPF or DKIM alone does not.
- Remove foreign `Authentication-Results` before adding your own.
- Return nil from `Data` only when the letter is saved.

---

[« A catalog people edit by hand](16-yaml-catalog.md) · [Contents](../main.md)
