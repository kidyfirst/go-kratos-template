package server

import (
	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/app/helloworld/internal/service"
	"github.com/atreus-go/atreus/middleware/logging"
	"github.com/atreus-go/atreus/middleware/recovery"
	"github.com/atreus-go/atreus/middleware/validate"
	agrpc "github.com/atreus-go/atreus/transport/grpc"
	v1 "github.com/atreus-go/idl/helloworld/v1"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server, greeter *service.GreeterService, logger log.Logger) *grpc.Server {
	var mws []middleware.Middleware
	mws = append(mws,
		recovery.Recovery(logger),
		logging.Server(logger),
		validate.Validator(),
	)

	opts := agrpc.ServerOptions{
		Middlewares: mws,
	}
	if c.Grpc != nil {
		opts.Network = c.Grpc.Network
		opts.Addr = c.Grpc.Addr
		if c.Grpc.Timeout != nil {
			opts.Timeout = c.Grpc.Timeout.AsDuration()
		}
	}
	srv := agrpc.NewServer(opts)
	v1.RegisterGreeterServer(srv, greeter)
	return srv
}
