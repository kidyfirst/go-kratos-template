package service

import (
	"context"

	"github.com/atreus-go/app/helloworld/internal/biz"
	v1 "github.com/atreus-go/idl/helloworld/v1"
	"github.com/go-kratos/kratos/v2/log"
)

// GreeterService is a greeter service implementing v1.GreeterServer.
type GreeterService struct {
	v1.UnimplementedGreeterServer

	uc  *biz.GreeterUsecase
	log *log.Helper
}

// NewGreeterService new a greeter service.
func NewGreeterService(uc *biz.GreeterUsecase, logger log.Logger) *GreeterService {
	return &GreeterService{
		uc:  uc,
		log: log.NewHelper(log.With(logger, "module", "service/greeter")),
	}
}

// SayHello implements v1.GreeterServer.
func (s *GreeterService) SayHello(ctx context.Context, in *v1.HelloRequest) (*v1.HelloReply, error) {
	g, err := s.uc.GetGreeter(ctx, in.GetName())
	if err != nil {
		return nil, err
	}
	return &v1.HelloReply{
		Message:   g.Content,
		Timestamp: g.Timestamp,
	}, nil
}

// CreateHello implements v1.GreeterServer.
func (s *GreeterService) CreateHello(ctx context.Context, in *v1.CreateHelloRequest) (*v1.HelloReply, error) {
	g, err := s.uc.CreateGreeter(ctx, &biz.Greeter{
		Name:    in.GetName(),
		Content: in.GetContent(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.HelloReply{
		Message:   "Created: " + g.Content,
		Timestamp: g.Timestamp,
	}, nil
}

// GetHello implements v1.GreeterServer.
func (s *GreeterService) GetHello(ctx context.Context, in *v1.GetHelloRequest) (*v1.HelloReply, error) {
	g, err := s.uc.GetGreeter(ctx, "World")
	if err != nil {
		return nil, err
	}
	return &v1.HelloReply{
		Message:   g.Content,
		Timestamp: g.Timestamp,
	}, nil
}
