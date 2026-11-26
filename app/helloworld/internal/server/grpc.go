package server

import (
	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/app/helloworld/internal/service"
	"github.com/atreus-go/atreus/log"
	agrpc "github.com/atreus-go/atreus/transport/grpc"
	v1 "github.com/atreus-go/idl/helloworld/v1"
)

// NewGRPCServer constructs an Atreus gRPC server and registers Greeter gRPC services.
func NewGRPCServer(c *conf.Server, greeter *service.GreeterService, logger log.Logger) *agrpc.Server {
	opts := []agrpc.Option{
		agrpc.WithLogger(logger),
	}
	if c != nil && c.Grpc != nil {
		if c.Grpc.Network != "" {
			opts = append(opts, agrpc.WithNetwork(c.Grpc.Network))
		}
		if c.Grpc.Addr != "" {
			opts = append(opts, agrpc.WithAddress(c.Grpc.Addr))
		}
		if c.Grpc.Timeout != nil {
			opts = append(opts, agrpc.WithTimeout(c.Grpc.Timeout.AsDuration()))
		}
	}

	srv := agrpc.NewServer(opts...)
	v1.RegisterGreeterServer(srv, greeter)
	return srv
}
