// Package ngrokgin serves a Gin router through an ngrok endpoint with one call.
//
// ngrok-go's [ngrok.EndpointListener] is a real net.Listener, and Gin's
// [gin.Engine.RunListener] already accepts one directly — so unlike the
// Axum and FastAPI siblings, there's no separate upstream port or manual
// connection-serving loop to write. Confirmed live: WithPoolingEnabled,
// WithBindings, WithTrafficPolicy, and WithURL all exist on ngrok-go v2 with
// parity to the other SDKs, and router.RunListener(ln) round-trips a real
// request through the public ngrok URL.
//
//	package main
//
//	import (
//		"context"
//
//		"github.com/gin-gonic/gin"
//		ngrokgin "github.com/ngrok-samples/ngrok-gin"
//	)
//
//	func main() {
//		router := gin.Default()
//		router.GET("/", func(c *gin.Context) { c.String(200, "hello") })
//		ngrokgin.Serve(context.Background(), router, ngrokgin.Config{})
//	}
package ngrokgin

import (
	"context"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"golang.ngrok.com/ngrok/v2"
)

// Version is this package's own version, reported to ngrok as client info so
// framework-tagged sessions show up as "ngrok-gin" rather than indistinguishable
// from a raw golang.ngrok.com/ngrok/v2 user.
const Version = "0.2.1"

// Binding is the endpoint's ingress binding. Not part of ngrok's Traffic
// Policy — confirmed by checking the Traffic Policy actions reference
// directly, so this stays a standalone field rather than folded into
// TrafficPolicy.
type Binding string

const (
	BindingPublic Binding = "public"
	// BindingInternal requires URL to end in .internal — enforced by ngrok
	// itself (ERR_NGROK_9029 if it doesn't), not something this package
	// validates.
	BindingInternal   Binding = "internal"
	BindingKubernetes Binding = "kubernetes"
)

// Config configures a single ngrok endpoint.
//
// Deliberately minimal, same reasoning as the ngrok-axum and ngrok-fastapi
// siblings: the many granular per-module options ngrok's SDKs used to offer
// (basic auth, oauth, header manipulation, CIDR restrictions, etc.) mirror
// ngrok's old "Edge Modules" system, superseded by Traffic Policy — use
// TrafficPolicy for all of that instead.
type Config struct {
	// URL is the reserved domain for this endpoint. Empty falls back to the
	// account's default dev domain.
	URL string
	// Pooling opts in to ngrok endpoint pooling — required if another
	// endpoint on the same session would otherwise land on the same domain.
	// ngrok does not reject or warn on that collision by default: confirmed
	// live against the real SDK that two listeners opened with no domain and
	// no pooling both succeed silently, returning the identical URL, with
	// only the most recently opened one actually receiving traffic.
	Pooling bool
	// TrafficPolicy is a raw ngrok Traffic Policy document (YAML or JSON),
	// passed straight through. See https://ngrok.com/docs/traffic-policy/.
	TrafficPolicy string
	Binding       Binding
}

// Endpoint is one router bound to one endpoint, for [ServeMany]. The same
// *gin.Engine can be reused across multiple Endpoints to pool one app behind
// several listeners.
type Endpoint struct {
	Router *gin.Engine
	Config Config
}

// Serve opens a single ngrok endpoint per config and serves router on it.
// Shorthand for the one-endpoint case of [ServeMany]. Blocks until the
// listener closes or a connection-level error occurs.
func Serve(ctx context.Context, router *gin.Engine, config Config) error {
	return ServeMany(ctx, []Endpoint{{Router: router, Config: config}})
}

// ServeMany opens one ngrok endpoint per entry in endpoints, all on a single
// agent session created for this call, and serves each endpoint's router
// concurrently. Blocks until every listener closes or a connection-level error
// occurs, returning the first such error. The session is disconnected on
// return, which closes any listeners still open.
//
// Each call gets its own session, so separate Serve/ServeMany calls never
// share one. That keeps validateConfigs' coverage exact: it checks every
// endpoint that can share this session, and a same-URL claim from another
// call is a cross-session conflict ngrok rejects loudly (ERR_NGROK_334).
func ServeMany(ctx context.Context, endpoints []Endpoint) error {
	if err := validateConfigs(endpoints); err != nil {
		return err
	}

	// Read the authtoken at call time, not package init, so a token loaded
	// into the environment inside main() (e.g. from a .env file) is seen.
	agent, err := ngrok.NewAgent(
		ngrok.WithAuthtoken(os.Getenv("NGROK_AUTHTOKEN")),
		ngrok.WithClientInfo("ngrok-gin", Version),
	)
	if err != nil {
		return err
	}
	defer agent.Disconnect()

	errCh := make(chan error, len(endpoints))
	for _, ep := range endpoints {
		ln, err := agent.Listen(ctx, endpointOptions(ep.Config)...)
		if err != nil {
			return err
		}
		fmt.Println("Ingress established at:", ln.URL())

		go func(router *gin.Engine, ln ngrok.EndpointListener) {
			errCh <- router.RunListener(ln)
		}(ep.Router, ln)
	}

	for range endpoints {
		if err := <-errCh; err != nil {
			return err
		}
	}
	return nil
}

func endpointOptions(config Config) []ngrok.EndpointOption {
	var opts []ngrok.EndpointOption
	if config.URL != "" {
		opts = append(opts, ngrok.WithURL(config.URL))
	}
	if config.Pooling {
		opts = append(opts, ngrok.WithPoolingEnabled(true))
	}
	if config.TrafficPolicy != "" {
		opts = append(opts, ngrok.WithTrafficPolicy(config.TrafficPolicy))
	}
	if config.Binding != "" {
		opts = append(opts, ngrok.WithBindings(string(config.Binding)))
	}
	return opts
}

// CollisionError is returned by [Serve] or [ServeMany], before any ngrok
// session is opened, when two or more configs would silently collide on the
// same URL without pooling enabled.
//
// ngrok does not reject or warn when two listeners in the same session end
// up on the same public url — it silently lets the most recently opened
// listener win, and the other becomes unreachable with zero indication of
// why. Confirmed live against the real SDK, isolated from this package's own
// code (a standalone program opening two listeners with no domain, no
// pooling, saw both succeed with the identical URL, no error either time).
// A config with no explicit URL falls back to the account's default dev
// domain, so two URL-less configs collide there just as surely as two
// hardcoding the same string.
//
// Note this is a different failure mode than a cross-session claim on a
// domain (another running agent, or a dashboard-configured Cloud Endpoint)
// — ngrok rejects that loudly on its own (ERR_NGROK_334), confirmed live;
// this guard only covers the silent same-session case ngrok doesn't catch.
type CollisionError struct {
	Indices []int
	URL     string
}

func (e *CollisionError) Error() string {
	label := fmt.Sprintf("%q", e.URL)
	if e.URL == "" {
		label = "the account's default dev domain"
	}
	return fmt.Sprintf(
		"endpoints at indices %v would all share %s. Without endpoint pooling, only the most "+
			"recently opened listener actually receives traffic — the rest go silently "+
			"unreachable. Set Pooling: true on each of these endpoints to share it intentionally, "+
			"or give each its own URL.",
		e.Indices, label,
	)
}

func validateConfigs(endpoints []Endpoint) error {
	groups := make(map[string][]int)
	for i, ep := range endpoints {
		groups[ep.Config.URL] = append(groups[ep.Config.URL], i)
	}

	for url, indices := range groups {
		if len(indices) <= 1 {
			continue
		}

		allPooled := true
		for _, i := range indices {
			if !endpoints[i].Config.Pooling {
				allPooled = false
				break
			}
		}
		if allPooled {
			continue
		}

		return &CollisionError{Indices: indices, URL: url}
	}

	return nil
}
