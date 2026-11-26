package grpc

import (
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

type ServerOptions struct {
	Network     string
	Addr        string
	Timeout     time.Duration
	Middlewares []middleware.Middleware
}

func NewServer(opts ServerOptions) *grpc.Server {
	var grpcOpts []grpc.ServerOption
	if opts.Network != "" {
		grpcOpts = append(grpcOpts, grpc.Network(opts.Network))
	}
	if opts.Addr != "" {
		grpcOpts = append(grpcOpts, grpc.Address(opts.Addr))
	}
	if opts.Timeout > 0 {
		grpcOpts = append(grpcOpts, grpc.Timeout(opts.Timeout))
	}
	if len(opts.Middlewares) > 0 {
		grpcOpts = append(grpcOpts, grpc.Middleware(opts.Middlewares...))
	}

	return grpc.NewServer(grpcOpts...)
}
