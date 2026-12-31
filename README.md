[![Stay with Ukraine](https://img.shields.io/static/v1?label=Stay%20with&message=Ukraine%20♥&color=ffD700&labelColor=0057B8&style=flat)](https://u24.gov.ua/)

# goloop

📖 **English** · [Українська](README.UK.md)

`goloop` is a group of small, focused Go modules for the everyday work around
configuration, command-line tools, HTTP handlers, routing and middleware,
WebSocket connections, large language model APIs, typed PostgreSQL queries,
validation, logging, collections, identifiers, strings, type reflection and
three-valued logic - plus a thin application layer (service lifecycle, health
endpoints, authentication, sessions and email) that builds on those pieces. The
modules are independent: you import only the package you need, and each package
keeps its own versioned module path.

The group has two layers. A **foundation layer** of independent, mostly
zero-dependency utilities, and a small **application layer** that composes them
into the recurring parts of a network service. New to goloop? Read
[Building a service](#building-a-service) first for the whole picture, then dip
into the per-module reference below.

The current group is:

- **Foundation:** `ai` (with the provider drivers `anthropic`, `openai`,
  `gemini`, `grok`, `deepseek`, `openrouter`, `ollama`, `mistral`, `cohere`),
  `env`, `g`, `git`, `imap`, `is`, `jmap`, `key`, `kind`, `log`, `mailauth`,
  `maildns`, `message`, `middlewares`, `mmdb`, `mux`, `netguard`, `norm`, `opt`,
  `pgc`, `pgerr`, `proxyproto`, `qp`, `queue`, `redis`, `resp`, `scs`, `seal`,
  `set`, `slug`, `smtp`, `t13n`, `trit`, `websocket`, `yaml`.
- **Application:** `app`, `observe`, `jwt`, `auth`, `argon2id`, `session`, `mail`, `cli`, `creem`, `paddle`, `ledger`.

Together they cover the boring but important edges of application code: reading
configuration from `.env` files, parsing CLI arguments, validating user input,
reading query parameters, routing requests, chaining middleware, writing HTTP
responses, speaking the WebSocket protocol, producing logs, converting string
styles, building slugs, transliterating Unicode text, working with sets, short
reversible keys, generic helpers and nullable/unknown boolean logic - and then
running a service with an ordered start/stop lifecycle, health and readiness
probes, signed tokens and cookie sessions, and outbound email.

## What goloop means

GoLoop is a stdlib-first Go toolkit. It does not try to replace Go's standard
library or hide it behind a framework. Each module keeps the standard library
as the default vocabulary, then adds the small missing layer that application
code would otherwise rewrite in every project.

The design rules are practical:

- **Small modules, clear ownership.** A package should solve one ordinary
  problem well: environment config, options, responses, routing, validation,
  logging, WebSocket, generated PostgreSQL queries, and so on.
- **Explicit behavior.** Public APIs should make control flow, errors and data
  movement visible. Generated code should look like code a careful Go developer
  would write by hand.
- **Stdlib first.** Prefer `net/http`, `database/sql`, `log/slog`, `context`,
  `encoding/json`, `iter`, `slices`, `maps`, `cmp` and other standard packages
  over custom runtime abstractions.
- **Zero dependencies by default.** A module may depend on another GoLoop
  module when that is the point of the design, but third-party dependencies are
  exceptional and must pay for themselves.
- **No framework lock-in.** Use one module without adopting the rest. Generated
  code should not require a GoLoop runtime package unless that dependency is the
  feature being requested.
- **Measured quality.** Keep hot paths allocation-aware, race-clean and covered
  by tests. Benchmarks are private engineering tools, not marketing.
- **Boring surface, strong internals.** The best GoLoop package feels obvious
  from the outside, even when it contains protocol work, parsing, caching or
  code generation inside.

In short: GoLoop is for applications that want explicit Go, standard-library
interfaces, small focused packages and production-grade edges without adopting a
large framework.

This philosophy is why `pgc` generates plain `database/sql` code instead of a
runtime ORM, why `websocket` implements RFC 6455 without pulling a framework,
why `mux` builds on `net/http.ServeMux`, and why provider packages such as
`anthropic` or `openai` expose native APIs while sharing only the small `ai`
contract where it is useful.

## Building a service

This is the part to read first. The modules are independent, but they are
designed to slot together in a predictable order. A typical goloop service is
assembled in layers, each one closing a specific gap the standard library
leaves open:

| Stage | Modules | What they do |
|-------|---------|--------------|
| **Configuration** | `env`, `opt`, `yaml` | Read `.env`/environment into a typed config struct; parse CLI flags; read YAML manifests and catalogs. |
| **Lifecycle** | `app` | Own the ordered start/stop sequence and graceful shutdown so `main` does not. |
| **HTTP edge** | `mux`, `middlewares` | Route requests over `net/http.ServeMux`; add request IDs, real IP, recovery, logging, CORS. |
| **Handlers** | `qp`, `resp`, `is` | Read typed query parameters, validate input, write JSON/other responses. |
| **Identity** | `auth`, `argon2id`, `jwt`, `session` | Hash passwords, issue and verify tokens, protect routes, keep browser sessions. |
| **Data** | `pgc`, `pgerr`, `seal` | Compile SQL into typed Go, classify PostgreSQL errors, and encrypt sensitive fields before storage. |
| **Background jobs** | `queue` | Run typed jobs from PostgreSQL with retries and schedules, saved in the same transaction as your data. |
| **Cache and Pub/Sub** | `redis` | Keep shared short-lived data in Redis, run scripts and pass messages between processes. |
| **Outbound connections** | `netguard` | Check URLs and restrict the destination IPs and ports a client can dial. |
| **Mail servers** | `smtp`, `mailauth`, `message`, `maildns`, `imap`, `jmap` | Receive and deliver mail, check senders, parse messages, plan DNS records and serve mail clients. |
| **TCP load balancers** | `proxyproto` | Restore client addresses from PROXY protocol v2 headers. |
| **IP geolocation** | `mmdb` | Look up countries and other location data in a local MMDB file. |
| **Realtime / AI** | `websocket`, `ai` | Speak RFC 6455; call LLM providers behind one interface. |
| **Observability** | `observe`, `log` | Expose `/healthz` and `/readyz`; produce operational logs. |
| **Scaffolding** | `cli` | A command-line tool that generates and inspects goloop-first projects. |

The dependency direction is one-way: the application layer imports the
foundation, never the reverse. `app` knows nothing about HTTP or health; `mux`
knows nothing about the lifecycle; `observe` never imports `app`. You bridge
them in your own wiring code, which keeps every module independently usable and
independently testable.

A minimal but complete service wires configuration, lifecycle, routing,
middleware, health and responses together:

```go
package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/goloop/app"
	"github.com/goloop/env/v2"
	"github.com/goloop/middlewares"
	"github.com/goloop/mux"
	"github.com/goloop/observe"
	"github.com/goloop/resp/v2"
)

type Config struct {
	Addr string `env:"ADDR" def:":8080"`
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// 1. Configuration from the environment.
	var cfg Config
	if err := env.Unmarshal(&cfg); err != nil {
		return err
	}

	// 2. Health and readiness probes (observe never imports the lifecycle).
	obs := observe.New(observe.WithService("api"))
	obs.Check("self", func(context.Context) error { return nil })

	// 3. Routes over net/http.ServeMux, then a middleware chain.
	r := mux.New()
	r.Get("/healthz", obs.HealthHandler().ServeHTTP)
	r.Get("/readyz", obs.ReadyHandler().ServeHTTP)
	r.Get("/hello", func(w http.ResponseWriter, _ *http.Request) {
		_ = resp.JSON(w, resp.R{"message": "hello"})
	})
	handler := middlewares.Chain(
		middlewares.RequestID(),
		middlewares.RealIP(),
		middlewares.Recoverer(),
		middlewares.Logger(),
	)(r)

	// 4. Lifecycle: ordered start, signal-aware wait, graceful shutdown.
	a := app.New("api",
		app.WithLogger(slog.New(slog.NewTextHandler(os.Stdout, nil))),
		app.WithShutdownTimeout(10*time.Second),
	)
	a.Use(app.HTTPServer("http", &http.Server{Addr: cfg.Addr, Handler: handler}))
	return a.Run(context.Background())
}
```

Add identity by issuing tokens with `auth` (which signs HS256 JWTs through
`jwt`) and guarding routes with its bearer middleware, or keep browser state in
a signed cookie with `session`; send transactional email with `mail`; reach a
database with `pgc`. Each is a separate import you add only when you need it -
nothing above requires the rest of the group.

## Contents

Jump to a package for its API and usage examples.
See [Building a service](#building-a-service) for how they fit together.

**Foundation**

- [**ai** - one interface for LLM APIs, with drivers for the major providers](#ai)
- [**env** - .env files, process environment and struct mapping](#env)
- [**g** - generic helpers for slices, numbers, conditions and conversions](#g)
- [**git** - repository history, bare storage and authorized Git smart HTTP](#git)
- [**imap** - IMAP client and server over TLS](#imap)
- [**is** - format and value validation](#is)
- [**jmap** - JMAP request dispatching for mail clients](#jmap)
- [**key** - reversible short keys for uint64 IDs](#key)
- [**kind** - cached reflection for parser and decoder authors](#kind)
- [**log** - multi-output leveled logging](#log)
- [**mailauth** - SPF, DKIM, DMARC and ARC checks and signing](#mailauth)
- [**maildns** - DNS records and routing for a mail domain](#maildns)
- [**message** - email messages and MIME parts within limits](#message)
- [**middlewares** - net/http middleware: request ID, real IP, recovery, logging and more](#middlewares)
- [**mmdb** - country and geolocation lookups by IP address](#mmdb)
- [**mux** - ergonomic routing over net/http.ServeMux](#mux)
- [**netguard** - SSRF protection for outbound HTTP and TCP](#netguard)
- [**norm** - normalize user input to canonical form and validate](#norm)
- [**opt** - command-line argument parsing into structs](#opt)
- [**pgc** - SQL queries compiled into type-safe Go for PostgreSQL](#pgc)
- [**pgerr** - PostgreSQL error codes and constraint names](#pgerr)
- [**proxyproto** - client addresses behind a TCP load balancer](#proxyproto)
- [**qp** - typed URL query parameter parsing](#qp)
- [**queue** - background jobs in PostgreSQL](#queue)
- [**redis** - Redis client with pooling, pipelines and Pub/Sub](#redis)
- [**resp** - HTTP response helpers on top of net/http](#resp)
- [**scs** - string case conversion and detection](#scs)
- [**seal** - authenticated encryption for database fields with key rotation](#seal)
- [**set** - generic comparable sets](#set)
- [**slug** - URL-friendly slugs from Unicode text](#slug)
- [**smtp** - SMTP server and delivery client](#smtp)
- [**t13n** - Unicode-to-ASCII transliteration](#t13n)
- [**trit** - three-valued logic: False, Unknown, True](#trit)
- [**websocket** - RFC 6455 WebSocket client and server](#websocket)
- [**yaml** - YAML configuration files with the encoding/json API](#yaml)

**Application**

- [**app** - service lifecycle: ordered start/stop and graceful shutdown](#app)
- [**observe** - health, readiness and build-info endpoints](#observe)
- [**jwt** - compact HS256 JSON Web Tokens](#jwt)
- [**auth** - password hashing, access tokens and bearer middleware](#auth)
- [**argon2id** - memory-hard Argon2id password hashing](#argon2id)
- [**session** - signed-cookie sessions for browser apps](#session)
- [**mail** - build and send outbound email over SMTP](#mail)
- [**cli** - scaffold and inspect goloop-first projects](#cli)

- [**creem** - payments, subscriptions and webhooks](#creem)
- [**paddle** - billing transactions and subscriptions](#paddle)
- [**ledger** - credit balances, holds and captures](#ledger)
- [Module versions](#module-versions)

## ai

`ai` is one provider-agnostic interface for large language model APIs, plus the
shared request and response types every provider driver speaks. Like the
standard library's `database/sql` with its drivers, `ai` holds the common
contract - `Generate` and streaming `Stream`, messages, tools and multimodal
parts - while a separate package per provider implements it. Code written
against the interface runs on any provider; endpoints a provider does not share
are exposed as that driver's own native methods. Every driver depends only on
`ai`, so the whole set stays free of third-party dependencies.

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/goloop/ai"
	"github.com/goloop/anthropic"
)

func main() {
	var client ai.Client = anthropic.New(os.Getenv("ANTHROPIC_API_KEY"))

	resp, err := client.Generate(context.Background(), &ai.Request{
		Model:    anthropic.ModelClaudeSonnet5,
		Messages: []ai.Message{ai.UserText("Say hello in one word.")},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Text())
}
```

The provider drivers, each implementing `ai.Client` and importing only `ai`:

- **anthropic** - Claude Messages API, batches and token counting - [repo](https://github.com/goloop/anthropic) · [reference](https://pkg.go.dev/github.com/goloop/anthropic)
- **openai** - Chat Completions, the Responses API, embeddings, images and audio - [repo](https://github.com/goloop/openai) · [reference](https://pkg.go.dev/github.com/goloop/openai)
- **gemini** - Google Gemini `generateContent`, embeddings and token counting - [repo](https://github.com/goloop/gemini) · [reference](https://pkg.go.dev/github.com/goloop/gemini)
- **grok** - xAI Grok, chat-completions compatible, with image generation - [repo](https://github.com/goloop/grok) · [reference](https://pkg.go.dev/github.com/goloop/grok)
- **deepseek** - DeepSeek chat and the reasoning model's chain-of-thought - [repo](https://github.com/goloop/deepseek) · [reference](https://pkg.go.dev/github.com/goloop/deepseek)
- **openrouter** - the OpenRouter gateway to many models behind one key - [repo](https://github.com/goloop/openrouter) · [reference](https://pkg.go.dev/github.com/goloop/openrouter)
- **ollama** - local models over the native Ollama API - [repo](https://github.com/goloop/ollama) · [reference](https://pkg.go.dev/github.com/goloop/ollama)
- **mistral** - Mistral chat, embeddings and fill-in-the-middle - [repo](https://github.com/goloop/mistral) · [reference](https://pkg.go.dev/github.com/goloop/mistral)
- **cohere** - Cohere v2 chat, embeddings and rerank - [repo](https://github.com/goloop/cohere) · [reference](https://pkg.go.dev/github.com/goloop/cohere)

**Learn more:** [github.com/goloop/ai](https://github.com/goloop/ai) · [reference](https://pkg.go.dev/github.com/goloop/ai)

## env

`env` connects `.env` files, the process environment and Go structs. Use it
when configuration is stored in environment variables but the application wants
a typed config object with defaults, required fields, slices, arrays, nested
structs, `time.Duration`, `time.Time`, `url.URL` and other ordinary Go types.

It can load files into the process environment (`Load`, `Overload`), parse
`.env` data into maps without side effects (`Read`, `Parse`), unmarshal the
environment into a struct, and marshal a struct back to `.env` text or files.
That makes it useful both for applications and for tests where mutating global
environment state is undesirable.

```go
package main

import (
	"log"
	"time"

	"github.com/goloop/env/v2"
)

type Config struct {
	Host    string        `env:"HOST" def:"127.0.0.1"`
	Port    int           `env:"PORT" def:"8080"`
	Timeout time.Duration `env:"TIMEOUT" def:"5s"`
}

func main() {
	var cfg Config
	if err := env.Unmarshal(&cfg); err != nil {
		log.Fatal(err)
	}
}
```

**Learn more:** [github.com/goloop/env](https://github.com/goloop/env) · [reference](https://pkg.go.dev/github.com/goloop/env/v2)

## g

`g` is a generic helper toolbox. It collects compact functions that Go
programs often rewrite locally: conditional values, lazy conditionals, min/max
helpers, clamp, mapping and filtering slices, membership checks, conversions,
safe arithmetic and common numeric utilities.

The package is best used as a small convenience layer around standard-library
semantics. In v2 the hot paths lean on modern Go packages such as `slices`,
`maps`, `cmp`, `iter` and `math/rand/v2` where that is the correct thing to do,
while keeping a short `g.*` facade for application code.

```go
package main

import (
	"fmt"

	g "github.com/goloop/g/v2"
)

func main() {
	name := g.If(len("admin") > 0, "admin", "guest")
	page := g.Clamp(250, 1, 100)
	ids := g.Filter([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 })

	fmt.Println(name, page, ids) // admin 100 [2 4]
}
```

**Learn more:** [github.com/goloop/g](https://github.com/goloop/g) · [reference](https://pkg.go.dev/github.com/goloop/g/v2)

## git

`git` exposes native Git through Go for history, trees, files, branches,
synchronization and backups. For an internal Git server, mount the
`githttp` smart HTTP handler and supply the application's per-repository
team authorization. The current release is v0.2.5.

```go
repo, err := client.OpenManaged(ctx, root, "team/tools.git")
if err != nil { return err }
entries, err := repo.Tree(ctx, "HEAD", false)
if err != nil { return err }
for _, entry := range entries { fmt.Println(entry.Path) }
```

[github.com/goloop/git](https://github.com/goloop/git)

## imap

`github.com/goloop/imap` is an IMAP client and server. Connections are always
encrypted: implicit TLS by default, or mandatory STARTTLS in the client. The
server speaks IMAP4rev1 and opt-in IMAP4rev2 over a `Store` you implement, and
adds IDLE, SORT, THREAD and quick resynchronization for offline clients. The
client reads message content as a stream. It uses `golang.org/x/text` for
character sets.

```go
func eachMessage(ctx context.Context, user, password string, visit func(imap.Entry, io.Reader) error) error {
	c, err := imap.Dial(ctx, "imap.example.com:993", imap.ClientOptions{})
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Login(ctx, user, password); err != nil {
		return err
	}
	if _, err := c.Select(ctx, "INBOX", true); err != nil {
		return err
	}
	ids, err := c.UIDs(ctx, 1)
	if err != nil {
		return err
	}
	return c.Fetch(ctx, ids, visit)
}
```

[API reference](https://github.com/goloop/imap/blob/v1.1.1/DOC.md)

## is

`is` is a validation package. Each function answers one question about a value:
is this an email, an IP address, an IBAN, a UUID, a phone number, a hex color,
a JWT, a numeric string, a valid latitude, a variable name, and so on.

The package validates the input as given; it is not a sanitizer or normalizer.
That distinction is important in HTTP handlers and forms: normalize data first
if your application needs normalization (see [norm](#norm)), then call `is.*` to
check whether the result matches the expected format or rule.

```go
package main

import (
	"fmt"

	"github.com/goloop/is/v2"
)

func main() {
	fmt.Println(is.Email("user@example.com"))                    // true
	fmt.Println(is.UUID("550e8400-e29b-41d4-a716-446655440000")) // true
	fmt.Println(is.IP("2001:db8::1"))                            // true
}
```

**Learn more:** [github.com/goloop/is](https://github.com/goloop/is) · [reference](https://pkg.go.dev/github.com/goloop/is/v2)

## jmap

`github.com/goloop/jmap` handles the request side of JMAP, the JSON protocol for
mail clients. It limits the batch, resolves references between calls and keeps
the responses in order, while your `Handle` function implements the methods.
Authentication and storage stay in your application.

```go
func api(d jmap.Dispatcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		answer, problem := d.Process(r.Context(), r.Body, "session-1")
		if problem != nil {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(problem.Status)
			_ = json.NewEncoder(w).Encode(problem)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(answer)
	}
}
```

[API reference](https://github.com/goloop/jmap/blob/v1.0.3/DOC.md)

## key

`key` converts `uint64` identifiers to short reversible string keys using a
custom alphabet. It is useful for public IDs, invite codes, ticket numbers,
coupon codes and URL-safe representations of internal numeric IDs.

The core abstraction is a `Locksmith`: a base-N encoder/decoder over your
alphabet. Dynamic keys are as short as the number allows; fixed keys always
have exactly the requested size. Decoding is strict, so every valid key has one
canonical textual form and one numeric ID.

```go
package main

import (
	"fmt"

	"github.com/goloop/key/v2"
)

func main() {
	ls := key.MustNewFixed(key.Base62, 8)

	s, _ := ls.Marshal(12345)
	id, _ := ls.Unmarshal(s)

	fmt.Println(s, id) // 000003D7 12345
}
```

**Learn more:** [github.com/goloop/key](https://github.com/goloop/key) · [reference](https://pkg.go.dev/github.com/goloop/key/v2)

## kind

`kind` answers one question - "what is this type, and what can it do?" - for
code that must handle arbitrary Go types at runtime. Its home ground is
parsers, decoders and binders: env vars, config files, CLI flags, query
parameters or database rows being pushed into structs the *caller* defines.
Instead of hand-rolling `reflect` ("is this an int? a pointer to a struct? does
it implement `TextUnmarshaler` on a pointer receiver?"), you ask one cached
descriptor with a flat vocabulary of predicates. Beyond parsing it covers
capability detection (does the type - or a pointer to it - implement
`sql.Scanner`, `flag.Value`, a `Set(string) error` method?) and struct/tag
walking for validators and generators; descriptors are cached per type, so hot
parse loops pay for classification once. It is deliberately narrow: if your
types are known at compile time, if one small `reflect` check would do, or if
you need to *write* values rather than classify them, you do not need `kind`.

```go
package main

import (
	"fmt"

	"github.com/goloop/kind"
)

func main() {
	k := kind.Of([]int{1, 2, 3})

	fmt.Println(k.IsSlice())      // true
	fmt.Println(k.Elem().IsInt()) // true - the element type
	fmt.Println(k.IsAnyInt())     // true - leaf-aware: the slice's leaf is int
}
```

**Learn more:** [github.com/goloop/kind](https://github.com/goloop/kind) · [reference](https://pkg.go.dev/github.com/goloop/kind)

## log

`log` is a leveled logger with multiple outputs. It can write different levels
to different writers, render text or JSON, include timestamps and caller
layout fields, add prefixes, use colors for terminals and report write errors
through an error handler.

In modern Go it should be treated as a practical logging facade and output
router, not as a replacement for every `log/slog` use case. It is useful when
an application wants simple multi-destination logging with level masks and
format control while still staying close to Go's standard logging model.

```go
package main

import "github.com/goloop/log/v2"

func main() {
	logger := log.New("APP")

	logger.Info("service started")
	logger.Warnf("cache miss for key %q", "user:42")
	logger.Error("background job failed")
}
```

**Learn more:** [github.com/goloop/log](https://github.com/goloop/log) · [reference](https://pkg.go.dev/github.com/goloop/log/v2)

## mailauth

`github.com/goloop/mailauth` tells you whether a message really comes from the
domain in its From header. It checks SPF, DKIM, DMARC and ARC, signs outgoing
mail, and reads and writes DMARC and TLS reports. `Signer.Sign` returns only the
`DKIM-Signature` field: put it in front of the message. The result describes
authentication, and your code decides what to accept.

```go
func check(ctx context.Context, ip netip.Addr, sender, hello, author string, raw []byte) mailauth.DMARCResult {
	dns := net.DefaultResolver
	spf := mailauth.SPF(ctx, dns, ip, sender, hello)
	dkim := mailauth.Verify(ctx, dns, raw, time.Time{})
	return mailauth.DMARC(ctx, dns, author, false, spf.Result, dkim)
}
```

[Receiving mail and checking its sender](goloop-handbook/chapters/17-mail-gateway.md)
· [API reference](https://github.com/goloop/mailauth/blob/v1.0.2/DOC.md)

## maildns

`github.com/goloop/maildns` covers the DNS side of a mail domain. It plans the
MX, SPF, DKIM and DMARC records a customer has to publish and compares them with
what the resolver returns. It also finds the servers that accept mail for a
domain and checks MTA-STS, DANE and DNSBL. It never changes DNS.

```go
func exchanges(ctx context.Context, domain string) ([]string, error) {
	hosts, err := maildns.Routes(ctx, net.DefaultResolver, domain)
	if err != nil {
		return nil, fmt.Errorf("route mail for %s: %w", domain, err)
	}
	return hosts, nil
}
```

[API reference](https://github.com/goloop/maildns/blob/v1.2.0/DOC.md)

## message

`github.com/goloop/message` reads an email message and walks its MIME parts within
fixed limits on size, depth and count. It keeps the original bytes, so signatures
can still be verified after parsing. Decoded HTML and file names are untrusted
input. The package also reads mbox archives.

```go
func attachments(r io.Reader) ([]string, error) {
	m, err := message.Read(r, message.Options{})
	if err != nil {
		return nil, err
	}
	var names []string
	err = m.Walk(func(p message.Part) error {
		if p.Filename != "" {
			names = append(names, p.Filename)
		}
		return nil
	})
	return names, err
}
```

[Receiving mail and checking its sender](goloop-handbook/chapters/17-mail-gateway.md)
· [API reference](https://github.com/goloop/message/blob/v1.0.1/DOC.md)

## middlewares

`middlewares` is a set of HTTP middleware for the standard `net/http`. Every
middleware has the ordinary `func(http.Handler) http.Handler` shape, so it works
with any router: the standard `http.ServeMux`, the `mux` router or hand-written
handlers.

It is not a framework. It closes the common cross-cutting needs the standard
library leaves out - request identifiers, real client IP, panic recovery,
request logging, timeouts, response compression, concurrency throttling, CORS
and security headers - and logs through the standard `log/slog`.

```go
package main

import (
	"net/http"

	"github.com/goloop/middlewares"
)

func main() {
	mux := http.NewServeMux()
	// ... register handlers on mux ...

	h := middlewares.Chain(
		middlewares.RequestID(),
		middlewares.RealIP(),
		middlewares.Recoverer(),
		middlewares.Logger(),
		middlewares.Compress(),
	)(mux)

	http.ListenAndServe(":8080", h)
}
```

**Learn more:** [github.com/goloop/middlewares](https://github.com/goloop/middlewares) · [reference](https://pkg.go.dev/github.com/goloop/middlewares)

## mmdb

`github.com/goloop/mmdb` reads IP geolocation databases in MMDB format.
Open the file once with `mmdb.Open`, share the reader across requests, and
close it at shutdown. It uses read-only memory mapping on supported platforms.
`Country` returns a two-letter code or an empty string when the country is
unknown. Use a field path to read other data, such as a city name in a
particular language.

```go
func cityName(db *mmdb.Reader, ip netip.Addr, lang string) (string, bool, error) {
	return db.LookupString(ip, "city", "names", lang)
}
```

[Looking up a visitor's country behind a reverse proxy](goloop-handbook/chapters/13-reverse-proxy.md#country-lookup)
· [API reference](https://github.com/goloop/mmdb/blob/v1.0.1/DOC.md)

## mux

`mux` is a small routing layer over the standard `net/http.ServeMux`. Since Go
1.22 the standard multiplexer already understands method patterns, wildcard
segments and precedence, so `mux` does not replace it: it adds the ergonomics
the standard library leaves out - method helpers, prefix groups, middleware
chains and an optional error-returning handler.

The patterns are plain `net/http.ServeMux` patterns, not a custom syntax, and a
`Router` is itself an `http.Handler`, so it composes with the rest of
`net/http`.

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/goloop/mux"
)

func main() {
	r := mux.New()

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(r *mux.Router) {
		r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
			fmt.Fprintf(w, "user %s", req.PathValue("id"))
		})
	})

	http.ListenAndServe(":8080", r)
}
```

**Learn more:** [github.com/goloop/mux](https://github.com/goloop/mux) · [reference](https://pkg.go.dev/github.com/goloop/mux)

## netguard

`github.com/goloop/netguard` checks a user-supplied URL before the request
and the resolved IP address before each connection. By default its HTTP client
allows public destinations on ports 80 and 443 and returns the first redirect
response. The client below follows up to two redirects and requires HTTPS on
every hop. Build it once and reuse it.

```go
func feedClient() (*http.Client, error) {
	guard, err := netguard.New(netguard.Options{HTTPSOnly: true, MaxRedirects: 2})
	if err != nil {
		return nil, err
	}
	return guard.Client(), nil
}
```

Call `guard.WithResolver` to resolve names through your own DNS server. For other
TCP protocols, use `guard.Dialer()` with the required destination
ports. [Fetching URLs from an HTTP handler](goloop-handbook/chapters/02-http-json-api.md#fetching-a-user-supplied-url)
· [API reference](https://github.com/goloop/netguard/blob/v1.1.0/DOC.md)

## norm

`norm` is the writing companion to `is`: where `is` reads (is this an email?),
`norm` cleans a value toward the canonical form of that type and then validates
it. Each function returns the normalized value and whether it is valid, so a
form handler can accept slightly messy input and store a clean result. It covers
email, URL, UUID, MAC, IBAN, bank card, phone, IP and more, and adds a Unicode
character toolkit for trimming and stripping invisible or control characters.

```go
package main

import (
	"fmt"

	"github.com/goloop/norm"
)

func main() {
	// Email lower-cases only the domain (the local part is case-sensitive);
	// EmailFold folds the whole address for a case-insensitive identity key.
	fmt.Println(norm.Email("  Example @ Gmail.com "))     // Example@gmail.com true
	fmt.Println(norm.EmailFold("  Example @ Gmail.com ")) // example@gmail.com true

	iban, ok := norm.IBAN("de89 3704 0044 0532 0130 00")
	fmt.Println(iban, ok) // DE89370400440532013000 true

	// Clean strips invisible/control characters and collapses whitespace.
	fmt.Printf("%q\n", norm.Clean("  ragged   name  ")) // "ragged name"
}
```

**Learn more:** [github.com/goloop/norm](https://github.com/goloop/norm) · [reference](https://pkg.go.dev/github.com/goloop/norm)

## opt

`opt` parses command-line arguments into a struct. It is for CLI programs that
want a typed configuration object instead of manual `os.Args` scanning and
`strconv` calls. Fields are configured with tags for short flags, long aliases,
defaults, help text, separators, required values and positional arguments.

The v2 parser follows normal Unix/POSIX expectations: boolean flags are
switches, `--no-name` disables a bool, `--flag=value` is accepted, `--`
terminates option parsing, and negative numbers can be values or positional
arguments where appropriate.

```go
package main

import (
	"log"

	"github.com/goloop/opt/v2"
)

type Args struct {
	Host    string `opt:"H" alt:"host" def:"127.0.0.1"`
	Port    int    `opt:"p" alt:"port" def:"8080"`
	Verbose bool   `opt:"v" alt:"verbose"`
	Files   []string `opt:"[]"`
}

func main() {
	var args Args
	if err := opt.Unmarshal(&args); err != nil {
		log.Fatal(err)
	}
}
```

**Learn more:** [github.com/goloop/opt](https://github.com/goloop/opt) · [reference](https://pkg.go.dev/github.com/goloop/opt/v2)

## pgc

`pgc` compiles annotated SQL queries into a type-safe Go package for
PostgreSQL. You write plain SQL next to your migrations; pgc asks your
development database what every parameter and column really is - the server
itself is the type oracle, statements are prepared and described but never
executed - and generates code that reads like a person wrote it: explicit
`Scan` calls, godoc on every symbol, no reflection at runtime. The generated
package imports only the standard library (`database/sql`, `context`,
`time`), and pgc itself has zero third-party dependencies: it speaks the
PostgreSQL wire protocol directly.

```sql
-- queries/users.sql

-- name: GetUser :one
-- Returns a single user by primary key.
SELECT id, email, name, created_at
FROM users
WHERE id = $1;
```

```go
q := db.New(sqlDB) // the generated package; *sql.DB or *sql.Tx

u, err := q.GetUser(ctx, 42)   // (User, error), typed from the live schema
users, err := q.ListUsers(ctx, 10, 0)
err = q.WithTx(tx).DeleteUser(ctx, u.ID)
```

The same tool applies the migrations, and it checks before it runs: a file that
commits on its own is refused, an applied file that was edited or deleted stops
the run, a no-transaction file that failed half way is never silently repeated,
and concurrent runs queue on a lock. `pgc migrate status` and `pgc check` fail
in CI when the migration history or the generated code drifted. pgc is stable
from v1: its commands, configuration, lock file, history table and generated
code do not change incompatibly within v1.

A service can also carry its migrations in the binary and apply them at startup
with the `github.com/goloop/pgc/migrate` package. It shares the checks, the lock
and the history table with the command:

```go
//go:embed migrations/*.sql
var files embed.FS

func applyMigrations(ctx context.Context, dsn string) error {
	dir, err := fs.Sub(files, "migrations")
	if err != nil {
		return err
	}
	_, err = migrate.Apply(ctx, dsn, dir, migrate.Options{})
	return err
}
```

**Learn more:** [github.com/goloop/pgc](https://github.com/goloop/pgc) · [reference](https://pkg.go.dev/github.com/goloop/pgc)

## pgerr

`github.com/goloop/pgerr` reads SQLSTATE from PostgreSQL errors at runtime,
including wrapped errors. Two unique constraints can both return `23505`.
Use the constraint name to recognize a duplicate email. The package reads the
code through the driver's `SQLState() string` method and the constraint name
from an exported `ConstraintName` string field on the error.

```go
func emailAlreadyUsed(err error) bool {
	return pgerr.IsUniqueViolation(err) && pgerr.Constraint(err) == "users_email_key"
}
```

[Handling errors from PostgreSQL queries](goloop-handbook/chapters/04-postgresql.md#constraint-errors-and-encrypted-fields)
· [API reference](https://github.com/goloop/pgerr/blob/v1.1.0/DOC.md)

## proxyproto

`github.com/goloop/proxyproto` recovers the client address when a TCP load
balancer sits in front of the service. It wraps a `net.Listener` and requires a
PROXY protocol v2 header on every connection. Only the listed upstream addresses
may connect, because the header itself is not authenticated.

```go
func behindBalancer(base net.Listener, balancer netip.Prefix) (net.Listener, error) {
	return proxyproto.NewListener(base, proxyproto.Config{
		Trusted: []netip.Prefix{balancer},
	})
}
```

[API reference](https://github.com/goloop/proxyproto/blob/v1.1.1/DOC.md)

## qp

`qp` reads URL query parameters into typed Go values. It replaces the repeated
pattern of `r.URL.Query().Get(...)`, `strconv.Atoi`, default handling and
range checks with one compact API.

Use `qp.New(r.URL)` when a handler reads several parameters from the same URL;
it parses the query once and then exposes typed readers. Top-level helpers are
available for one-off reads. Options cover defaults, ranges, allowed values,
slice splitting and per-element validation.

```go
package main

import (
	"net/http"

	"github.com/goloop/qp/v2"
)

func handler(w http.ResponseWriter, r *http.Request) {
	q := qp.New(r.URL)

	page := q.Int("page", qp.Default(1), qp.Min(1))
	limit := q.Int("limit", qp.Default(20), qp.Between(1, 100))
	tags := q.StringSlice("tag")

	_, _, _ = page, limit, tags
}
```

**Learn more:** [github.com/goloop/qp](https://github.com/goloop/qp) · [reference](https://pkg.go.dev/github.com/goloop/qp/v2)

## queue

`queue` keeps background jobs in PostgreSQL and runs them with typed Go
workers. A job can be added in the same transaction as the data it concerns:
commit saves both and rollback removes both. Failed jobs are retried, recurring
jobs run on a schedule, and unfinished work is recovered after a crash. A job
can then run more than once, so make external operations idempotent.

```go
type Welcome struct {
	UserID int64 `json:"user_id"`
}

func (Welcome) Kind() string { return "user.welcome" }

type WelcomeWorker struct {
	Send func(ctx context.Context, userID int64) error
}

func (w WelcomeWorker) Work(ctx context.Context, job *queue.Job[Welcome]) error {
	return w.Send(ctx, job.Args.UserID)
}
```

### Together with pgc

`queue` needs only `database/sql`, so it works with any PostgreSQL driver for
it. The `pg` package in [pgc](#pgc) is one, and its connector also wakes workers
as soon as a transaction commits. One pool serves the generated queries and the
jobs. Error checks are omitted here:

```go
connector, err := pg.NewConnector(cfg) // cfg from pg.ParseConfig
pool := sql.OpenDB(connector)

jobs, err := queue.NewClient(pool, queue.Config{
	Workers:  workers,
	Queues:   map[string]queue.QueueConfig{"default": {MaxWorkers: 4}},
	Notifier: connector, // wake workers on commit
})

// In a request: tx is a *sql.Tx from the same pool.
user, err := db.New(pool).WithTx(tx).CreateUser(ctx, email, name)
_, err = jobs.InsertTx(ctx, tx, Welcome{UserID: user.ID}, nil)
err = tx.Commit()
```

Run `pgc migrate` for the application tables and `queue.Migrate` for the queue
tables. Each keeps its own history. Take `pgc` alone when there is no background
work, or `queue` alone with the driver you already have. This pairing was
checked with pgc v1.4.1 and queue v1.3.0.

**Learn more:** [github.com/goloop/queue](https://github.com/goloop/queue) · [reference](https://pkg.go.dev/github.com/goloop/queue)

## redis

`redis` is a client for a standalone Redis server. It speaks RESP2 and RESP3
and uses only the standard library. One client is shared across goroutines and
keeps a bounded connection pool. It has typed commands, pipelines,
transactions, scripts and Pub/Sub, and `Do` covers everything else. When a
connection breaks during a write, the error tells whether the server may have
applied it.

```go
opts, err := redis.ParseURL("redis://localhost:6379/0")
c, err := redis.NewClient(opts)
defer c.Close()

err = c.Set(ctx, "greeting", "hello", time.Minute)
value, err := c.Get(ctx, "greeting") // redis.ErrNil when the key is missing
```

**Learn more:** [github.com/goloop/redis](https://github.com/goloop/redis) · [reference](https://pkg.go.dev/github.com/goloop/redis)

## resp

`resp` is a thin helper layer over `net/http` for writing common HTTP
responses. It covers JSON, JSONP, XML, HTML, strings, bytes, redirects,
downloads, cookies, status codes and headers without becoming a web framework.

The important v2 detail is safe-by-default encoding: JSON/JSONP/XML are
encoded into a pooled buffer first, so serialization errors are returned before
the HTTP status is committed. You can opt into direct streaming for large
payloads when that trade-off is better.

```go
package main

import (
	"net/http"

	"github.com/goloop/resp/v2"
)

func handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("id") == "" {
		_ = resp.Error(w, http.StatusBadRequest, "missing id")
		return
	}

	_ = resp.JSON(w, resp.R{"ok": true}, resp.SecurityHeaders())
}
```

**Learn more:** [github.com/goloop/resp](https://github.com/goloop/resp) · [reference](https://pkg.go.dev/github.com/goloop/resp/v2)

## scs

`scs` means String Case Style. It converts identifiers between `camelCase`,
`PascalCase`, `snake_case`, `kebab-case`, `SCREAMING_SNAKE_CASE`, `dot.case`,
`Title Case` and `Sentence case`.

All converters use one tokenizer, so you do not need to know the input style in
advance. The package can also detect a style when the answer is unambiguous,
split text into words, iterate words with `iter.Seq`, and use an immutable
`Caser` for opt-in acronyms such as `ID`, `URL` and `HTTP`.

```go
package main

import (
	"fmt"

	"github.com/goloop/scs/v2"
)

func main() {
	fmt.Println(scs.ToSnake("HTTPServerID")) // http_server_id
	fmt.Println(scs.ToCamel("user_id"))      // userId

	c := scs.New(scs.WithAcronyms("ID", "URL"))
	fmt.Println(c.ToPascal("user_id")) // UserID
}
```

**Learn more:** [github.com/goloop/scs](https://github.com/goloop/scs) · [reference](https://pkg.go.dev/github.com/goloop/scs/v2)

## seal

`github.com/goloop/seal` encrypts database fields with AES-256-GCM. Build a
key ring with `seal.Parse` and keep the keys outside the database. The first
key encrypts new values. During rotation, deploy the new key last on every
process before moving it to the front. Keep the old key until all values it
encrypted have been re-encrypted.

```go
func encryptNote(ring *seal.Ring, userID string, note []byte) (string, error) {
	return ring.Seal([]byte("users.note\x00"+userID), note)
}
```

Rebuild the context from the same field name and user ID when calling
`ring.Open`. This binds the ciphertext to that user's field.
[Storing sensitive fields in PostgreSQL](goloop-handbook/chapters/04-postgresql.md#constraint-errors-and-encrypted-fields)
· [API reference](https://github.com/goloop/seal/blob/v1.0.1/DOC.md)

## set

`set` is a generic set for comparable Go values. It is built directly on
`map[T]struct{}`, so identity is exactly Go's `==`: no reflection, no custom
hashing and no collision-based loss of elements.

Use it for deduplication, membership checks, set algebra and relation checks:
union, intersection, difference, symmetric difference, subset/superset and
disjointness. It also includes functional helpers, JSON support and iteration
through `iter.Seq`.

```go
package main

import (
	"fmt"

	"github.com/goloop/set/v2"
)

func main() {
	a := set.New(1, 2, 3)
	b := set.New(3, 4)

	fmt.Println(set.Sorted(a.Union(b)))        // [1 2 3 4]
	fmt.Println(a.Contains(2), a.Contains(9)) // true false
}
```

**Learn more:** [github.com/goloop/set](https://github.com/goloop/set) · [reference](https://pkg.go.dev/github.com/goloop/set/v2)

## slug

`slug` generates URL-friendly slugs from Unicode text. It uses `t13n` for
transliteration and then normalizes the result into words joined by a
separator. Punctuation becomes a boundary instead of silently merging words.

Use the package-level helpers for simple cases, or build an immutable `Slug`
with options for language rules, a custom separator, maximum length and a
fallback for empty results. It can also validate whether a string is already a
canonical slug and generate a unique slug against your storage predicate.

```go
package main

import (
	"fmt"

	"github.com/goloop/slug/v2"
	"github.com/goloop/slug/v2/lang"
)

func main() {
	s := slug.New(slug.WithLang(lang.UK), slug.WithMaxLength(32))

	fmt.Println(slug.Lower("Hello, World!")) // hello-world
	fmt.Println(s.Make("Привіт, світ!"))    // Pryvit-svit
}
```

**Learn more:** [github.com/goloop/slug](https://github.com/goloop/slug) · [reference](https://pkg.go.dev/github.com/goloop/slug/v2)

## smtp

`github.com/goloop/smtp` receives and delivers mail over SMTP. The server handles
the protocol, TLS and limits. Your callbacks decide which recipients exist and
where a message is stored, and returning nil from `Data` confirms that it is
saved. `Client.Deliver` sends one message to one recipient and reports when the
outcome is unknown. To compose and send application email, start with
[`mail`](#mail).

```go
func inbound(tlsConfig *tls.Config, local func(string) bool, store func(context.Context, smtp.Envelope, io.Reader) error) smtp.Server {
	return smtp.Server{
		Hostname:  "mx.example.com",
		TLSConfig: tlsConfig,
		Handler: smtp.Handler{
			Recipient: func(_ context.Context, _ smtp.Envelope, to string) error {
				if !local(to) {
					return smtp.Reject(550, "5.1.1", "No such mailbox")
				}
				return nil
			},
			Data: store,
		},
	}
}
```

[Receiving mail and checking its sender](goloop-handbook/chapters/17-mail-gateway.md)
· [API reference](https://github.com/goloop/smtp/blob/v1.1.2/DOC.md)

## t13n

`t13n` means transliteration. It converts Unicode text to ASCII, optionally
applying regional language rules. It is the lower-level text conversion engine
behind `slug`, but it is also useful on its own when you need ASCII-only search
keys, filenames, identifiers or logs.

The package exposes single-rune conversion, whole-string conversion,
language-specific conversion and custom rendering rules. The base table is
embedded compactly and decoded lazily, so applications pay for it when they
actually transliterate.

```go
package main

import (
	"fmt"

	"github.com/goloop/t13n/v2"
	"github.com/goloop/t13n/v2/lang"
)

func main() {
	fmt.Println(t13n.Make("世界"))                         // Shi Jie
	fmt.Println(t13n.Trans(lang.UK, "Доброго вечора")) // Dobroho vechora

	s, ok := t13n.Rune('界')
	fmt.Println(s, ok) // Jie  true
}
```

**Learn more:** [github.com/goloop/t13n](https://github.com/goloop/t13n) · [reference](https://pkg.go.dev/github.com/goloop/t13n/v2)

## trit

`trit` implements three-valued logic: `False`, `Unknown` and `True`. It is
useful when a value is not simply yes/no: nullable database booleans, partially
known configuration, feature flags with inherited defaults, policy decisions
or any domain where “unknown” must not be collapsed into `false`.

The zero value is `Unknown`, which makes uninitialized values meaningful.
The package provides truth-table operations, generic aggregate functions,
parsing, JSON/text/SQL integration and ordering (`False < Unknown < True`).

```go
package main

import (
	"fmt"

	"github.com/goloop/trit/v2"
)

func main() {
	enabled := trit.Unknown
	enabled.Default(trit.True)

	fmt.Println(enabled.And(trit.True))              // True
	fmt.Println(trit.Consensus(trit.True, enabled)) // True
}
```

**Learn more:** [github.com/goloop/trit](https://github.com/goloop/trit) · [reference](https://pkg.go.dev/github.com/goloop/trit/v2)

## websocket

`websocket` implements the WebSocket protocol (RFC 6455) on top of the standard
library. It provides a server-side upgrade, a client-side dial, the
permessage-deflate extension and subprotocol negotiation.

A connection is a `Conn`. The server upgrade accepts same-origin requests by
default, which guards against cross-site hijacking; configure the allowed
origins explicitly when you need cross-origin clients.

```go
package main

import (
	"net/http"

	"github.com/goloop/websocket"
)

func echo(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Upgrade(w, r)
	if err != nil {
		return
	}
	defer ws.Close()

	for {
		mt, data, err := ws.ReadMessage()
		if err != nil {
			break
		}
		if err := ws.WriteMessage(mt, data); err != nil {
			break
		}
	}
}
```

**Learn more:** [github.com/goloop/websocket](https://github.com/goloop/websocket) · [reference](https://pkg.go.dev/github.com/goloop/websocket)

## yaml

`yaml` reads and writes the de-facto YAML configuration format with the API of
`encoding/json`: `Marshal`, `Unmarshal`, struct tags, and the
`encoding.TextMarshaler` / `TextUnmarshaler` interfaces. It covers what
configuration files, manifests and fixtures are made of - block and flow
collections, every scalar style, block scalars, anchors, aliases and `<<` merge
keys - and refuses the rest by name instead of guessing.

Scalars resolve by the YAML 1.2 core schema, so `yes` and `no` are strings and
a leading zero such as `0644` is refused as ambiguous rather than silently read
as octal or decimal. `WithStrict` turns an unknown key into an error, which is
what a hand-edited file wants. Errors are typed and carry the line number, so
an editor can point at the mistake.

A `def` tag fills a key the file leaves out and `,required` refuses one it
should have set; `time.Duration`, `time.Time` and `url.URL` are read from the
text a person would write; and `WithExpand` substitutes `${NAME}` from the
environment without touching the shape of the document.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/goloop/yaml"
)

type Config struct {
	Name    string        `yaml:"name"`
	Port    int           `yaml:"port" def:"8080"`
	Timeout time.Duration `yaml:"timeout" def:"30s"`
	Sources []string      `yaml:"sources,omitempty"`
}

func main() {
	var c Config
	if err := yaml.Unmarshal([]byte("name: catalog\n"), &c,
		yaml.WithStrict()); err != nil {
		log.Fatal(err) // *yaml.SyntaxError or *yaml.TypeError, with a Line
	}

	out, err := yaml.Marshal(c)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(string(out))
}
```

**Learn more:** [github.com/goloop/yaml](https://github.com/goloop/yaml) · [reference](https://pkg.go.dev/github.com/goloop/yaml)

## app

`app` is a small lifecycle and composition kernel: it owns the start/stop
sequence of a service so your `main` does not repeat it. You register
components - anything with a `Name`, a non-blocking `Start` and a `Stop` - and
`app` starts them in order, waits for a signal, parent cancellation or a fatal
component error, then stops them in reverse order within a bounded timeout.

It is not a framework: no global state, no dependency-injection container, no
routing. Ready-made components cover the usual cases - `HTTPServer` wraps an
`*http.Server`, `Worker` wraps a blocking loop, `Closer` wraps a cleanup
function - and it exposes a read-only status snapshot that an observability
module can turn into a health check without either package importing the other.

```go
package main

import (
	"context"
	"net/http"
	"time"

	"github.com/goloop/app"
)

func main() {
	a := app.New("api", app.WithShutdownTimeout(10*time.Second))
	a.Use(app.HTTPServer("http", &http.Server{Addr: ":8080", Handler: mux}))
	a.Use(app.Closer("db", pool.Close))

	if err := a.Run(context.Background()); err != nil {
		panic(err)
	}
}
```

**Learn more:** [github.com/goloop/app](https://github.com/goloop/app) · [reference](https://pkg.go.dev/github.com/goloop/app)

## observe

`observe` provides health, readiness and build-info endpoints for a service,
standard library only. It owns the operational-status model so every service
exposes the same `/healthz`, `/readyz` and build-info shape without copy-pasted
handlers. Health is process-level liveness and always ok; readiness runs the
registered dependency checks in parallel and fails when any one is unusable.

Each check is bounded by a per-check timeout that holds even when a check
ignores its context, a panicking check is recovered rather than crashing the
process, and error details are redacted by default so a health endpoint never
leaks hostnames or credentials. It never imports a lifecycle kernel: bridge to
one with a check over a status snapshot.

```go
package main

import (
	"context"
	"net/http"

	"github.com/goloop/observe"
)

func main() {
	obs := observe.New(observe.WithService("api"))
	obs.Check("postgres", func(ctx context.Context) error { return pool.Ping(ctx) })

	http.Handle("/healthz", obs.HealthHandler()) // 200 while the process lives
	http.Handle("/readyz", obs.ReadyHandler())   // 503 if a dependency is down
	http.ListenAndServe(":8080", nil)
}
```

**Learn more:** [github.com/goloop/observe](https://github.com/goloop/observe) · [reference](https://pkg.go.dev/github.com/goloop/observe)

## jwt

`jwt` issues and verifies compact JSON Web Tokens, deliberately limited to
HS256, standard library only. It follows the JWS compact serialization of
RFC 7515 and the registered claims of RFC 7519, but supports exactly one
algorithm with strict defaults: there is no algorithm negotiation, no `none`
and no asymmetric keys - a smaller surface is a safer surface.

The key must be at least 32 bytes; verification requires `alg=HS256` and a
present expiry, compares the HMAC with a constant-time check before reading the
payload, and rejects `crit` headers, non-strict base64url and mistyped
registered claims. Key rotation is built in: sign with the primary key, verify
against any configured key.

```go
package main

import (
	"fmt"
	"time"

	"github.com/goloop/jwt"
)

func main() {
	key := []byte("a-32-byte-or-longer-secret-key!!")

	token, _ := jwt.Sign(jwt.Claims{
		Subject:   "user-123",
		Issuer:    "api",
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}, key)

	claims, err := jwt.Verify(token, key, jwt.WithIssuer("api"))
	fmt.Println(claims.Subject, err) // user-123 <nil>
}
```

**Learn more:** [github.com/goloop/jwt](https://github.com/goloop/jwt) · [reference](https://pkg.go.dev/github.com/goloop/jwt)

## auth

`auth` provides authentication primitives: password hashing, access tokens,
HTTP middleware and refresh-token rotation. It gives safe building blocks
without becoming an identity platform - there is no user repository, no RBAC
schema and no OAuth, so persistence and user management stay in your
application. It depends only on the standard library and its sibling `jwt`.

Passwords are hashed with a self-describing PBKDF2 encoding (the `PasswordHasher`
interface lets you swap the algorithm); access tokens are HS256 JWTs with
mandatory expiry and constant-time verification; the `Bearer` and `Cookie`
middleware authenticate a request, while `Require` and `RequireScope` enforce
presence and scope. Refresh tokens support rotation.

```go
package main

import (
	"net/http"

	"github.com/goloop/auth"
)

func main() {
	tm := auth.NewTokenManager(secret, auth.WithIssuer("api"))

	token, _ := tm.Issue(auth.Subject{ID: "user-1", Scopes: []string{"read"}})
	_ = token

	http.Handle("/me", tm.Bearer(auth.Require(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			sub, _ := auth.SubjectFrom(r.Context())
			w.Write([]byte(sub.ID))
		}))))
}
```

**Learn more:** [github.com/goloop/auth](https://github.com/goloop/auth) · [reference](https://pkg.go.dev/github.com/goloop/auth)

## argon2id

`argon2id` hashes and verifies passwords with Argon2id (RFC 9106), the
memory-hard function recommended for password storage. Memory-hard means each
hash costs a fixed amount of RAM, so a stolen hash is expensive to crack
offline. It implements Argon2id and its underlying BLAKE2b on the standard
library alone, with no dependencies, and is pinned to the official RFC test
vectors.

The encoded hash is a self-describing PHC string, and the `Hasher` method set
matches the `PasswordHasher` interface in `auth`, so it drops in there without
either package importing the other.

```go
package main

import "github.com/goloop/argon2id"

func main() {
	h := argon2id.New()

	encoded, _ := h.Hash([]byte("correct horse battery staple")) // store it
	_ = h.Verify(encoded, []byte("correct horse battery staple")) // nil on match
}
```

**Learn more:** [github.com/goloop/argon2id](https://github.com/goloop/argon2id) · [reference](https://pkg.go.dev/github.com/goloop/argon2id)

## session

`session` provides secure, signed cookie sessions for browser apps, standard
library only. The whole session lives in an HMAC-SHA256 signed cookie, so there
is no server-side store to run. It is a companion to token-based auth, not a
replacement: `session` owns cookie and browser state, while an auth package owns
subjects, passwords and tokens.

The cookie is HttpOnly, SameSite=Lax and signed; enable `Secure` in production.
The payload is versioned so the format can evolve without breaking old cookies,
and key rotation is built in. Read with `LoadOrNew` (or the middleware plus
`session.From`), then `Save` to persist.

```go
package main

import (
	"net/http"

	"github.com/goloop/session"
)

func main() {
	m := session.New(secret,
		session.WithName("sid"),
		session.WithSecure(true),
		session.WithTTL(24*time.Hour),
	)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s := m.LoadOrNew(r)
		s.Set("theme", "dark")
		_ = m.Save(w, s)
	})
}
```

**Learn more:** [github.com/goloop/session](https://github.com/goloop/session) · [reference](https://pkg.go.dev/github.com/goloop/session)

## mail

`mail` builds and sends outbound email, standard library only. It is a small
transport and message builder, not a marketing platform or a template engine:
it constructs an RFC 5322/MIME message and delivers it over SMTP, with drop-in
transports for development and tests. Text and/or HTML bodies, attachments,
validated addresses and RFC 2047-encoded display names are all handled.

A `Sender` delivers a message: `NewSMTP` sends over SMTP (STARTTLS by default),
`NewLogger` writes the built message to a writer for development, and
`NewCapture` records messages for tests - so the same code path runs in
production and under test.

```go
package main

import (
	"context"

	"github.com/goloop/mail"
)

func main() {
	sender := mail.NewSMTP(mail.SMTPConfig{
		Host: "smtp.example.com",
		From: mail.Address{Email: "no-reply@example.com"},
	})

	_ = sender.Send(context.Background(), mail.Message{
		To:      []mail.Address{{Email: "user@example.com"}},
		Subject: "Welcome",
		Text:    "Hello and welcome.",
		HTML:    "<p>Hello and welcome.</p>",
	})
}
```

`Message.Bytes` returns the complete MIME message for signing or for a delivery
queue. [Receiving mail and checking its sender](goloop-handbook/chapters/17-mail-gateway.md)
shows it with a DKIM signature.

**Learn more:** [github.com/goloop/mail](https://github.com/goloop/mail) · [reference](https://pkg.go.dev/github.com/goloop/mail)

## cli

`cli` is a command-line tool - not a library - that scaffolds and inspects
goloop-first Go projects. It is a small dispatcher over `os.Args` with no
third-party dependencies, and it never commits, pushes or deploys. Install it
with `go install github.com/goloop/cli@latest` (the command is `goloop`).

It scaffolds a minimal service (`goloop new`), reports which expected tools are
installed (`goloop doctor`), summarizes the module in the current directory
(`goloop status`), and scans a tree for substrings listed in a project rule file
(`goloop check`).

```text
goloop new <name> [--module path] [--dir path] [--force]
goloop check --deny-file rules.txt [dir]    scan a project tree
goloop doctor          check that expected tools are installed
goloop status          summarize the module in the current directory
goloop version         print the CLI version
```

**Learn more:** [github.com/goloop/cli](https://github.com/goloop/cli) · [reference](https://pkg.go.dev/github.com/goloop/cli)

## How to choose

Use `env` and `opt` at program startup, `yaml` for the manifests and
catalogs a service reads from disk, `mux`, `middlewares`, `qp` and `resp`
in HTTP handlers, `websocket` for realtime connections, `ai` to talk to LLM
providers behind one interface, `pgc` to compile your SQL into typed Go
against PostgreSQL, `is` for validation, `log` for operational output, `set`
and `g` inside business logic, `key` for public reversible IDs, `kind` when a
parser or decoder needs to introspect types, `scs`, `slug` and `t13n` for
string processing, and `trit` whenever unknown state is a first-class value.

Use `queue` for work that must survive a restart, such as sending mail or
rebuilding a report. With `pgc` it shares one pool and one transaction. Use
`redis` for caches, counters with a lifetime and messages between processes.

Use `pgerr` when a response depends on which database constraint failed, and
`seal` when a stored field needs to be encrypted and read back later. For a
URL a user wants your service to fetch, use `netguard`. For a country lookup
from a client IP, use `mmdb`.

To send email from an application, `mail` is enough. To run a mail service, receive
with `smtp`, check the sender with `mailauth` and parse with `message`. Use
`maildns` for customer domains, `imap` and `jmap` for mail clients, and
`proxyproto` when a TCP load balancer hides the client address.

For the shape of a whole service, reach for the application layer: `app` to own
the start/stop lifecycle and graceful shutdown, `observe` for health and
readiness endpoints, `auth`, `jwt` and `session` for tokens, route protection
and browser sessions, and `mail` for outbound email. The `cli` command
scaffolds a new goloop-first project so you start from a working skeleton. See
[Building a service](#building-a-service) for how these layers fit together.

Each module is intentionally small. You do not need to adopt the whole group:
install only the module that closes the specific problem in front of you.

## Module versions

The first releases of `pgerr`, `seal`, `netguard`, and `mmdb` were published on
9 December 2026. The first releases of `imap`, `jmap`, `mailauth`, `maildns`,
`message`, `proxyproto` and `smtp`, and version 1.1.0 of `mail`, `netguard` and
`pgc`, followed on 23 December 2026. The table lists the releases published by
31 December 2026.

| Module | Version | Changes |
|---|---|---|
| [ai](https://github.com/goloop/ai) | [v1.3.4](https://github.com/goloop/ai/tree/v1.3.4) | Decode a fenced JSON reply that has code fences inside its strings. |
| [anthropic](https://github.com/goloop/anthropic) | [v1.2.0](https://github.com/goloop/anthropic/tree/v1.2.0) | Keep a reply whose web search failed and report the search error. |
| [app](https://github.com/goloop/app) | [v1.0.4](https://github.com/goloop/app/tree/v1.0.4) | Count one shutdown signal once, so components have time to stop. |
| [argon2id](https://github.com/goloop/argon2id) | [v1.2.0](https://github.com/goloop/argon2id/tree/v1.2.0) | Fill the lanes of a hash in parallel. |
| [auth](https://github.com/goloop/auth) | [v1.0.3](https://github.com/goloop/auth/tree/v1.0.3) | Check that signing out everywhere catches sessions being rotated. |
| [cli](https://github.com/goloop/cli) | [v1.2.3](https://github.com/goloop/cli/tree/v1.2.3) | Use app v1.0.4 in new projects. |
| [cohere](https://github.com/goloop/cohere) | [v1.2.0](https://github.com/goloop/cohere/tree/v1.2.0) | Report errors and timeouts inside a stream and end it at the final event. |
| [creem](https://github.com/goloop/creem) | [v1.0.0](https://github.com/goloop/creem/tree/v1.0.0) | Publish the existing payment and webhook API as version 1.0.0. |
| [deepseek](https://github.com/goloop/deepseek) | [v1.1.9](https://github.com/goloop/deepseek/tree/v1.1.9) | Return the reasoning with tool calls and report errors inside a stream. |
| [env](https://github.com/goloop/env) | [v2.8.6](https://github.com/goloop/env/tree/v2.8.6) | Write values with a dollar sign so that they read back unchanged. |
| [g](https://github.com/goloop/g) | [v2.3.4](https://github.com/goloop/g/tree/v2.3.4) | Keep NaN from the second slice in the symmetric difference. |
| [gemini](https://github.com/goloop/gemini) | [v1.3.0](https://github.com/goloop/gemini/tree/v1.3.0) | Turn an error event in a stream into an API error. |
| [git](#git) | [v0.3.0](https://github.com/goloop/git/tree/v0.3.0) | Hide refs from clones and protect them from pushes. |
| [grok](https://github.com/goloop/grok) | [v1.2.6](https://github.com/goloop/grok/tree/v1.2.6) | Report errors inside a stream and send empty tool arguments as an object. |
| [imap](https://github.com/goloop/imap) | [v1.1.2](https://github.com/goloop/imap/tree/v1.1.2) | Keep the other fields when one message header is damaged. |
| [is](https://github.com/goloop/is) | [v2.4.3](https://github.com/goloop/is/tree/v2.4.3) | Check reserved words of R, Perl and Ruby in their real letter case. |
| [jwt](https://github.com/goloop/jwt) | [v1.1.2](https://github.com/goloop/jwt/tree/v1.1.2) | Reject tokens with a non-canonical segment encoding and verify faster. |
| [jmap](https://github.com/goloop/jmap) | [v1.0.3](https://github.com/goloop/jmap/tree/v1.0.3) | Accept result references that fit exactly within `MaxResultBytes`. |
| [key](https://github.com/goloop/key) | [v2.1.2](https://github.com/goloop/key/tree/v2.1.2) | Encode and decode ASCII alphabets as bytes. |
| [kind](https://github.com/goloop/kind) | [v1.0.1](https://github.com/goloop/kind/tree/v1.0.1) | Make HasField allocation free. |
| [ledger](https://github.com/goloop/ledger) | [v1.0.1](https://github.com/goloop/ledger/tree/v1.0.1) | Keep retries from changing wallets and settle holds after a full bonus replacement. |
| [log](https://github.com/goloop/log) | [v2.4.1](https://github.com/goloop/log/tree/v2.4.1) | Keep a private copy of the outputs passed to SetOutputs. |
| [mail](https://github.com/goloop/mail) | [v1.2.1](https://github.com/goloop/mail/tree/v1.2.1) | Reject an address with a space or an angle bracket and keep the context error from Send. |
| [mailauth](https://github.com/goloop/mailauth) | [v1.0.2](https://github.com/goloop/mailauth/tree/v1.0.2) | Ignore mechanisms after the first all when judging an SPF record unsafe. |
| [maildns](https://github.com/goloop/maildns) | [v1.2.0](https://github.com/goloop/maildns/tree/v1.2.0) | Run lookups together only for a resolver that allows it and reject MTA-STS fields without a value. |
| [message](https://github.com/goloop/message) | [v1.0.1](https://github.com/goloop/message/tree/v1.0.1) | Accept messages without a body and reject groups in single-address fields. |
| [middlewares](https://github.com/goloop/middlewares) | [v1.2.1](https://github.com/goloop/middlewares/tree/v1.2.1) | Drop the headers of an unfinished response before the recoverer sends a 500. |
| [mistral](https://github.com/goloop/mistral) | [v1.1.10](https://github.com/goloop/mistral/tree/v1.1.10) | Report errors inside a stream, including an error finish reason. |
| [mmdb](https://github.com/goloop/mmdb) | [v1.0.1](https://github.com/goloop/mmdb/tree/v1.0.1) | Walk the search tree without recording the path. |
| [mobilesam](https://github.com/goloop/mobilesam) | [v0.0.4](https://github.com/goloop/mobilesam/tree/v0.0.4) | Use segment v0.0.3 for mask contours. |
| [mux](https://github.com/goloop/mux) | [v1.4.3](https://github.com/goloop/mux/tree/v1.4.3) | Move to resp v2.4.1. |
| [netguard](https://github.com/goloop/netguard) | [v1.1.0](https://github.com/goloop/netguard/tree/v1.1.0) | Resolve names in guarded clients with a custom DNS resolver. |
| [norm](https://github.com/goloop/norm) | [v1.0.4](https://github.com/goloop/norm/tree/v1.0.4) | Treat any whitespace as grouping and lowercase a URL only after a leading scheme. |
| [observe](https://github.com/goloop/observe) | [v1.0.2](https://github.com/goloop/observe/tree/v1.0.2) | Keep a shared readiness check alive when the request that started it is cancelled. |
| [ollama](https://github.com/goloop/ollama) | [v1.2.0](https://github.com/goloop/ollama/tree/v1.2.0) | Give repeated calls of one function different IDs and refuse images given only by URL. |
| [openai](https://github.com/goloop/openai) | [v1.3.5](https://github.com/goloop/openai/tree/v1.3.5) | End a Responses stream at its final event. |
| [openrouter](https://github.com/goloop/openrouter) | [v1.1.10](https://github.com/goloop/openrouter/tree/v1.1.10) | Send empty arguments of a repeated tool call as an object. |
| [opt](https://github.com/goloop/opt) | [v2.4.2](https://github.com/goloop/opt/tree/v2.4.2) | Accept a lone dash as an option value and report a bad value once. |
| [paddle](https://github.com/goloop/paddle) | [v1.0.0](https://github.com/goloop/paddle/tree/v1.0.0) | Publish the existing payment and webhook API as version 1.0.0. |
| [pgc](https://github.com/goloop/pgc) | [v1.4.1](https://github.com/goloop/pgc/tree/v1.4.1) | Generate code that compiles when a query name matches a Go identifier. |
| [pgerr](https://github.com/goloop/pgerr) | [v1.1.0](https://github.com/goloop/pgerr/tree/v1.1.0) | Read the constraint from a field named Constraint too and follow plain wrappers directly. |
| [proxyproto](https://github.com/goloop/proxyproto) | [v1.1.1](https://github.com/goloop/proxyproto/tree/v1.1.1) | Refuse a LOCAL command that is not allowed before reading its block. |
| [qp](https://github.com/goloop/qp) | [v2.2.2](https://github.com/goloop/qp/tree/v2.2.2) | Tidy punctuation in comments and documentation. |
| [queue](https://github.com/goloop/queue) | [v1.3.0](https://github.com/goloop/queue/tree/v1.3.0) | Let a worker choose the lease for its kind of job. |
| [redis](https://github.com/goloop/redis) | [v1.1.0](https://github.com/goloop/redis/tree/v1.1.0) | Send a transaction in one round trip after the first. |
| [resp](https://github.com/goloop/resp) | [v2.4.2](https://github.com/goloop/resp/tree/v2.4.2) | Set headers only after the body is encoded and escape Location and Link values. |
| [scs](https://github.com/goloop/scs) | [v2.1.3](https://github.com/goloop/scs/tree/v2.1.3) | Convert styles in one allocation without a string per word. |
| [seal](https://github.com/goloop/seal) | [v1.0.1](https://github.com/goloop/seal/tree/v1.0.1) | Accept line breaks around key entries and check sealed values faster. |
| [segment](https://github.com/goloop/segment) | [v0.0.4](https://github.com/goloop/segment/tree/v0.0.4) | Explain the cost of sorting crossings and filling pixels, with benchmarks for different widths. |
| [self](https://github.com/goloop/self) | [v1.2.2](https://github.com/goloop/self/tree/v1.2.2) | Add `queue` and `redis` and update both release tables. |
| [session](https://github.com/goloop/session) | [v1.1.0](https://github.com/goloop/session/tree/v1.1.0) | Load the session from the first valid cookie and end the cookie at the absolute limit. |
| [set](https://github.com/goloop/set) | [v2.2.2](https://github.com/goloop/set/tree/v2.2.2) | Document JSON arrays for named byte types with custom marshaling methods. |
| [site](https://github.com/goloop/site) | [v0.0.1](https://github.com/goloop/site/tree/v0.0.1) | No implementation to release. |
| [slug](https://github.com/goloop/slug) | [v2.4.2](https://github.com/goloop/slug/tree/v2.4.2) | Stop splitting text once a length-limited slug is full. |
| [smtp](https://github.com/goloop/smtp) | [v1.1.2](https://github.com/goloop/smtp/tree/v1.1.2) | Decode MAIL AUTH before checking quoted mailboxes and IP literals. |
| [t13n](https://github.com/goloop/t13n) | [v2.2.3](https://github.com/goloop/t13n/tree/v2.2.3) | Make transliteration faster without changing its output. |
| [trit](https://github.com/goloop/trit) | [v2.2.2](https://github.com/goloop/trit/tree/v2.2.2) | Document how a trit round-trips through integer booleans. |
| [websocket](https://github.com/goloop/websocket) | [v1.0.1](https://github.com/goloop/websocket/tree/v1.0.1) | Clamp upgrade read limits and validate split UTF-8 without copying frames. |
| [yaml](https://github.com/goloop/yaml) | [v1.0.5](https://github.com/goloop/yaml/tree/v1.0.5) | Skip nil embedded pointers and read integers above the int64 range into uint64. |

Each runnable handbook recipe lists its minimum module versions in `go.mod`.

## creem

A payment client for checkout, subscriptions and webhook signature verification. Retries respect idempotency and response bodies are bounded.

`go get github.com/goloop/creem`

[README](https://github.com/goloop/creem/blob/v1/README.md), [API](https://github.com/goloop/creem/blob/v1/DOC.md).

## paddle

A client for transactions, subscriptions, refunds, customers and the customer portal. Webhook verification supports secret rotation and timestamp tolerance.

`go get github.com/goloop/paddle`

[README](https://github.com/goloop/paddle/blob/v1/README.md), [API](https://github.com/goloop/paddle/blob/v1/DOC.md).

## ledger

A credit ledger with deposits, holds, captures and refunds. MemoryStore provides local storage; persistent backends implement the Store contract. Older-page lookup avoids rescanning the full history.

`go get github.com/goloop/ledger`

[README](https://github.com/goloop/ledger/blob/v1/README.md), [API](https://github.com/goloop/ledger/blob/v1/DOC.md).
