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

A thin Gin-native ngrok helper meant to make the DX of Gin developers more seamless and effective.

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
| `Binding` | `Binding` | `BindingPublic` / `BindingInternal` / `BindingKubernetes` ingress configuration. Denotes where the endpoint is accessible from. |

## Multiple endpoints

`ServeMany` opens one endpoint per [`Endpoint`], each with its own `*gin.Engine` and `Config`,
all on one agent session created for that call, served concurrently. Separate `Serve`/`ServeMany`
calls each get their own session.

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


## Development

```
go build ./...
go test ./...
go run ./examples/basic
```

## License

MIT
