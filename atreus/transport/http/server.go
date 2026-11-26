package http

import (
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/handlers"
)

type ServerOptions struct {
	Network     string
	Addr        string
	Timeout     time.Duration
	Middlewares []middleware.Middleware
}

func NewServer(opts ServerOptions) *http.Server {
	var httpOpts []http.ServerOption
	if opts.Network != "" {
		httpOpts = append(httpOpts, http.Network(opts.Network))
	}
	if opts.Addr != "" {
		httpOpts = append(httpOpts, http.Address(opts.Addr))
	}
	if opts.Timeout > 0 {
		httpOpts = append(httpOpts, http.Timeout(opts.Timeout))
	}
	if len(opts.Middlewares) > 0 {
		httpOpts = append(httpOpts, http.Middleware(opts.Middlewares...))
	}

	// standard CORS filter
	httpOpts = append(httpOpts, http.Filter(handlers.CORS(
		handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization", "X-Trace-Id"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "HEAD", "OPTIONS", "DELETE", "PATCH"}),
		handlers.AllowedOrigins([]string{"*"}),
	)))

	return http.NewServer(httpOpts...)
}
