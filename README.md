# ngrok-gin

Serve a Gin router through an ngrok endpoint with one call:

```go
package main

import (
	"context"

	"github.com/gin-gonic/gin"
	ngrokgin "github.com/ngrok-samples/ngrok-gin"
)

func main() {
	router := gin.Default()
	router.GET("/", func(c *gin.Context) { c.String(200, "hello") })
	ngrokgin.Serve(context.Background(), router, ngrokgin.Config{})
}
```

## What it is

A thin Gin-native ngrok helper. ngrok-go's `ngrok.EndpointListener` is a real `net.Listener`,
and Gin's `router.RunListener` already accepts one directly — so `Serve`/`ServeMany` don't need
a separate upstream port or a manual connection-serving loop the way the Axum and FastAPI
siblings do. Confirmed live: `router.RunListener(ln)` round-trips a real HTTP request through
the public ngrok URL.

## Setup

1. Sign up at [ngrok.com](https://ngrok.com) and grab an authtoken from
   [the dashboard](https://dashboard.ngrok.com/authtokens).
2. Set it as an env var:
   ```
   NGROK_AUTHTOKEN=your_token_here
   ```
3. `go get github.com/ngrok-samples/ngrok-gin` and call `Serve` — see
   [`examples/basic/main.go`](examples/basic/main.go).

You'll get a public URL bound to your ngrok account's default dev domain if you don't specify
one.

## Config

```go
config := ngrokgin.Config{
	URL:     "your-reserved-domain.ngrok.app", // "" = account's default dev domain
	Pooling: false,
	TrafficPolicy: `
on_http_request:
  - actions:
      - type: basic-auth
        config:
          credentials:
            - "user:password123"
`,
	Binding: "", // ngrokgin.BindingInternal, etc.
}

ngrokgin.Serve(context.Background(), router, config)
```

See [`examples/with_config/main.go`](examples/with_config/main.go) for a working example.

| Field | Type | Description |
|---|---|---|
| `URL` | `string` | Reserved domain for this endpoint. `""` falls back to the account's default dev domain. |
| `Pooling` | `bool` | Opt in to ngrok endpoint pooling — required if another endpoint on the same session would otherwise collide on the same domain. See [Collisions](#collisions) below. |
| `TrafficPolicy` | `string` | A raw [ngrok Traffic Policy](https://ngrok.com/docs/traffic-policy/) document (YAML or JSON) — the mechanism for auth, IP restrictions, header manipulation, webhook verification, and more. |
| `Binding` | `Binding` | `BindingPublic` / `BindingInternal` / `BindingKubernetes` ingress configuration. Not part of Traffic Policy (checked ngrok's actions reference directly — no equivalent exists), so it stays a standalone field. `BindingInternal` requires `URL` to end in `.internal`, enforced by ngrok itself (`ERR_NGROK_9029` if it doesn't). |

## Multiple endpoints

`ServeMany` opens one endpoint per [`Endpoint`], each with its own `*gin.Engine` and `Config`,
all on a single agent, served concurrently:

```go
ngrokgin.ServeMany(context.Background(), []ngrokgin.Endpoint{
	{Router: appA, Config: ngrokgin.Config{URL: "app.mycompany.ngrok.app"}},
	{Router: appB, Config: ngrokgin.Config{URL: "api.mycompany.ngrok.app"}},
})
```

`Serve(ctx, router, config)` is just `ServeMany(ctx, []Endpoint{{router, config}})` — the
one-endpoint case of the same function. See [`examples/multi/main.go`](examples/multi/main.go)
(two distinct domains, two distinct apps) and
[`examples/pooling/main.go`](examples/pooling/main.go) (one domain, `Pooling: true`, two apps
sharing it with load-balanced routing).

## Collisions

Two distinct failure modes to know about:

- **Same-session, no domain / same domain, no pooling**: the raw SDK does **not** error on
  this — confirmed live against the real SDK, isolated from this package, that two listeners
  opened this way both succeed with the identical URL, no error either time, only the most
  recently opened one actually receiving traffic. `ServeMany` guards against it itself: pass
  two endpoints that would collide without `Pooling: true` on both, and it returns a clear
  error immediately, before opening any listener. See
  [`examples/collision/main.go`](examples/collision/main.go) for the failing case and
  [`examples/pooling/main.go`](examples/pooling/main.go) for the working one, both live-tested.
- **Cross-session claim** (another running agent, or a dashboard-configured Cloud Endpoint,
  already bound to that domain): this **does** error, loudly — `ERR_NGROK_334: "already
  online... stop your existing endpoint first, or start both endpoints with
  --pooling-enabled"`. If you hit this and nothing on your machine looks like it's using that
  domain, check the [ngrok dashboard](https://dashboard.ngrok.com/endpoints) for a persistent
  Cloud Endpoint configured on it.

## Development

```
go build ./...
go test ./...
go run ./examples/basic
```

## License

MIT
