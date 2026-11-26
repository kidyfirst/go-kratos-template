package server

import (
	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/app/helloworld/internal/service"
	"github.com/atreus-go/atreus/log"
	ahttp "github.com/atreus-go/atreus/transport/http"
	v1 "github.com/atreus-go/idl/helloworld/v1"
)

// NewHTTPServer constructs an Atreus HTTP server and registers Greeter HTTP routes.
func NewHTTPServer(c *conf.Server, greeter *service.GreeterService, logger log.Logger) *ahttp.Server {
	opts := []ahttp.Option{
		ahttp.WithLogger(logger),
	}
	if c != nil && c.Http != nil {
		if c.Http.Network != "" {
			opts = append(opts, ahttp.WithNetwork(c.Http.Network))
		}
		if c.Http.Addr != "" {
			opts = append(opts, ahttp.WithAddress(c.Http.Addr))
		}
		if c.Http.Timeout != nil {
			opts = append(opts, ahttp.WithTimeout(c.Http.Timeout.AsDuration()))
		}
	}

	srv := ahttp.NewServer(opts...)
	v1.RegisterGreeterHTTPServer(srv, greeter)
	return srv
}
