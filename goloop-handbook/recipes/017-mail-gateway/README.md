# Recipe 017: receive mail and check its sender

Part of the [GoLoop One handbook](../../main.md). Read the chapter:
[17. Receive mail and check its sender](../../chapters/17-mail-gateway.md).

```sh
go test ./...   # signed, forwarded, forged and altered mail, and DNS and storage outages
go run .        # delivers three letters to a gateway on the loopback interface
```

No environment or network access is required. The DNS records live in a small
in-memory resolver.
