// Package grpc provides Atreus gRPC server and client builders pre-wired with
// standard middleware chains (Kratos automatically registers grpc.health.v1 and reflection).
package grpc

import (
	"context"
	"time"

	"github.com/atreus-go/atreus/log"
	amiddleware "github.com/atreus-go/atreus/middleware"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	stdgrpc "google.golang.org/grpc"
)

// Server aliases Kratos's gRPC Server (includes built-in health & reflection services).
type Server = kgrpc.Server

// Option configures an Atreus gRPC Server.
type Option func(*serverConfig)

type serverConfig struct {
	network     string
	addr        string
	timeout     time.Duration
	logger      log.Logger
	middlewares []amiddleware.Middleware
	rawOpts     []kgrpc.ServerOption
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

// WithKratosOptions forwards low-level kratos grpc.ServerOption customizations.
func WithKratosOptions(opts ...kgrpc.ServerOption) Option {
	return func(c *serverConfig) { c.rawOpts = append(c.rawOpts, opts...) }
}

// NewServer constructs a Kratos gRPC Server pre-configured with recovery, tracing,
// metadata, structured access logging, and validation.
func NewServer(opts ...Option) *Server {
	cfg := &serverConfig{
		timeout: 5 * time.Second,
		logger:  log.DefaultLogger(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	var kopts []kgrpc.ServerOption
	if cfg.network != "" {
		kopts = append(kopts, kgrpc.Network(cfg.network))
	}
	if cfg.addr != "" {
		kopts = append(kopts, kgrpc.Address(cfg.addr))
	}
	if cfg.timeout > 0 {
		kopts = append(kopts, kgrpc.Timeout(cfg.timeout))
	}

	kopts = append(kopts, kgrpc.Middleware(amiddleware.DefaultServer(cfg.logger, cfg.middlewares...)...))
	kopts = append(kopts, cfg.rawOpts...)

	return kgrpc.NewServer(kopts...)
}

// ClientOption configures an outbound Atreus gRPC Client connection.
type ClientOption func(*clientConfig)

type clientConfig struct {
	timeout     time.Duration
	insecure    bool
	logger      log.Logger
	middlewares []amiddleware.Middleware
	rawOpts     []kgrpc.ClientOption
}

func WithClientTimeout(d time.Duration) ClientOption {
	return func(c *clientConfig) { c.timeout = d }
}

func WithClientInsecure(insecure bool) ClientOption {
	return func(c *clientConfig) { c.insecure = insecure }
}

func WithClientLogger(l log.Logger) ClientOption {
	return func(c *clientConfig) { c.logger = l }
}

func WithClientMiddleware(mws ...amiddleware.Middleware) ClientOption {
	return func(c *clientConfig) { c.middlewares = append(c.middlewares, mws...) }
}

func WithClientKratosOptions(opts ...kgrpc.ClientOption) ClientOption {
	return func(c *clientConfig) { c.rawOpts = append(c.rawOpts, opts...) }
}

// NewClient dials an outbound gRPC connection pre-wired with DefaultClient middlewares.
func NewClient(ctx context.Context, endpoint string, opts ...ClientOption) (*stdgrpc.ClientConn, error) {
	cfg := &clientConfig{
		timeout:  5 * time.Second,
		insecure: true,
		logger:   log.DefaultLogger(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	kopts := []kgrpc.ClientOption{
		kgrpc.WithEndpoint(endpoint),
		kgrpc.WithTimeout(cfg.timeout),
		kgrpc.WithMiddleware(amiddleware.DefaultClient(cfg.logger, cfg.middlewares...)...),
	}
	kopts = append(kopts, cfg.rawOpts...)
	if cfg.insecure {
		return kgrpc.DialInsecure(ctx, kopts...)
	}
	return kgrpc.Dial(ctx, kopts...)
}
