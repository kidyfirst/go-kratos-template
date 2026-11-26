// Package http provides Atreus HTTP server and client builders pre-wired with
// standard middleware chains, CORS, and a /healthz liveness endpoint.
package http

import (
	"context"
	"net/http"
	"time"

	"github.com/atreus-go/atreus/log"
	amiddleware "github.com/atreus-go/atreus/middleware"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/handlers"
)

// Server aliases Kratos's HTTP Server.
type Server = khttp.Server

// Client aliases Kratos's HTTP Client.
type Client = khttp.Client

// Option configures an Atreus HTTP Server.
type Option func(*serverConfig)

type serverConfig struct {
	network        string
	addr           string
	timeout        time.Duration
	logger         log.Logger
	middlewares    []amiddleware.Middleware
	allowedOrigins []string
	enableCORS     bool
	enableHealthz  bool
	rawOpts        []khttp.ServerOption
}

func WithNetwork(network string) Option {
	return func(c *serverConfig) { c.network = network }
}

func WithAddress(addr string) Option {
	return func(c *serverConfig) { c.addr = addr }
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *serverConfig) { c.timeout = timeout }
}

func WithLogger(logger log.Logger) Option {
	return func(c *serverConfig) { c.logger = logger }
}

// WithMiddleware appends custom middlewares after the canonical DefaultServer chain.
func WithMiddleware(mws ...amiddleware.Middleware) Option {
	return func(c *serverConfig) { c.middlewares = append(c.middlewares, mws...) }
}

// WithCORS configures CORS origin policies (enabled by default with "*").
func WithCORS(enabled bool, allowedOrigins ...string) Option {
	return func(c *serverConfig) {
		c.enableCORS = enabled
		if len(allowedOrigins) > 0 {
			c.allowedOrigins = append([]string(nil), allowedOrigins...)
		}
	}
}

// WithHealthz enables or disables the built-in GET /healthz probe (enabled by default).
func WithHealthz(enabled bool) Option {
	return func(c *serverConfig) { c.enableHealthz = enabled }
}

// WithKratosOptions forwards low-level kratos http.ServerOption customizations.
func WithKratosOptions(opts ...khttp.ServerOption) Option {
	return func(c *serverConfig) { c.rawOpts = append(c.rawOpts, opts...) }
}

// NewServer constructs a Kratos HTTP Server pre-configured with recovery, tracing,
// metadata, structured access logging, validation, CORS, and /healthz.
func NewServer(opts ...Option) *Server {
	cfg := &serverConfig{
		timeout:        5 * time.Second,
		logger:         log.DefaultLogger(),
		allowedOrigins: []string{"*"},
		enableCORS:     true,
		enableHealthz:  true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	var kopts []khttp.ServerOption
	if cfg.network != "" {
		kopts = append(kopts, khttp.Network(cfg.network))
	}
	if cfg.addr != "" {
		kopts = append(kopts, khttp.Address(cfg.addr))
	}
	if cfg.timeout > 0 {
		kopts = append(kopts, khttp.Timeout(cfg.timeout))
	}

	kopts = append(kopts, khttp.Middleware(amiddleware.DefaultServer(cfg.logger, cfg.middlewares...)...))

	if cfg.enableCORS {
		kopts = append(kopts, khttp.Filter(handlers.CORS(
			handlers.AllowedHeaders([]string{
				"X-Requested-With", "Content-Type", "Authorization", "X-Trace-Id", "X-Md-Global-Trace",
			}),
			handlers.AllowedMethods([]string{
				http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
				http.MethodDelete, http.MethodHead, http.MethodOptions,
			}),
			handlers.AllowedOrigins(cfg.allowedOrigins),
		)))
	}
	kopts = append(kopts, cfg.rawOpts...)

	srv := khttp.NewServer(kopts...)
	if cfg.enableHealthz {
		srv.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"SERVING"}`))
		})
	}
	return srv
}

// ClientOption configures an Atreus HTTP Client.
type ClientOption func(*clientConfig)

type clientConfig struct {
	timeout     time.Duration
	logger      log.Logger
	middlewares []amiddleware.Middleware
	rawOpts     []khttp.ClientOption
}

func WithClientTimeout(d time.Duration) ClientOption {
	return func(c *clientConfig) { c.timeout = d }
}

func WithClientLogger(l log.Logger) ClientOption {
	return func(c *clientConfig) { c.logger = l }
}

func WithClientMiddleware(mws ...amiddleware.Middleware) ClientOption {
	return func(c *clientConfig) { c.middlewares = append(c.middlewares, mws...) }
}

func WithClientKratosOptions(opts ...khttp.ClientOption) ClientOption {
	return func(c *clientConfig) { c.rawOpts = append(c.rawOpts, opts...) }
}

// NewClient constructs an outbound HTTP RPC Client with DefaultClient middlewares.
func NewClient(ctx context.Context, endpoint string, opts ...ClientOption) (*Client, error) {
	cfg := &clientConfig{
		timeout: 5 * time.Second,
		logger:  log.DefaultLogger(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	kopts := []khttp.ClientOption{
		khttp.WithEndpoint(endpoint),
		khttp.WithTimeout(cfg.timeout),
		khttp.WithMiddleware(amiddleware.DefaultClient(cfg.logger, cfg.middlewares...)...),
	}
	kopts = append(kopts, cfg.rawOpts...)
	return khttp.NewClient(ctx, kopts...)
}
