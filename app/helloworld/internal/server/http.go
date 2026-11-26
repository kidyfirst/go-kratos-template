package server

import (
	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/app/helloworld/internal/service"
	"github.com/atreus-go/atreus/middleware/logging"
	"github.com/atreus-go/atreus/middleware/recovery"
	"github.com/atreus-go/atreus/middleware/validate"
	ahttp "github.com/atreus-go/atreus/transport/http"
	v1 "github.com/atreus-go/idl/helloworld/v1"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, greeter *service.GreeterService, logger log.Logger) *http.Server {
	var mws []middleware.Middleware
	mws = append(mws,
		recovery.Recovery(logger),
		logging.Server(logger),
		validate.Validator(),
	)

	opts := ahttp.ServerOptions{
		Middlewares: mws,
	}
	if c.Http != nil {
		opts.Network = c.Http.Network
		opts.Addr = c.Http.Addr
		if c.Http.Timeout != nil {
			opts.Timeout = c.Http.Timeout.AsDuration()
		}
	}
	srv := ahttp.NewServer(opts)
	v1.RegisterGreeterHTTPServer(srv, greeter)
	return srv
}
