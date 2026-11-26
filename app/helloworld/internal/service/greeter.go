// Package service adapts transport DTOs (api/idl) to domain objects (biz).
// It contains no business rules and never imports the data package.
package service

import (
	"context"

	"github.com/atreus-go/app/helloworld/internal/biz"
	v1 "github.com/atreus-go/idl/helloworld/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GreeterService implements v1.GreeterServer and v1.GreeterHTTPServer.
type GreeterService struct {
	v1.UnimplementedGreeterServer

	uc *biz.GreeterUsecase
}

// NewGreeterService constructs a GreeterService transport adapter.
func NewGreeterService(uc *biz.GreeterUsecase) *GreeterService {
	return &GreeterService{uc: uc}
}

// SayHello handles GET /helloworld/{name} and Greeter.SayHello RPC.
func (s *GreeterService) SayHello(ctx context.Context, req *v1.HelloRequest) (*v1.HelloReply, error) {
	g, err := s.uc.SayHello(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return &v1.HelloReply{
		Message:   g.Content,
		RepliedAt: timestamppb.New(g.UpdatedAt),
	}, nil
}

// CreateGreeting handles POST /v1/greetings (and POST /helloworld).
func (s *GreeterService) CreateGreeting(ctx context.Context, req *v1.CreateGreetingRequest) (*v1.Greeting, error) {
	created, err := s.uc.CreateGreeting(ctx, convertGreeting(req.GetGreeting()))
	if err != nil {
		return nil, err
	}
	return convertGreetingReply(created), nil
}

// GetGreeting handles GET /v1/greetings/{name}.
func (s *GreeterService) GetGreeting(ctx context.Context, req *v1.GetGreetingRequest) (*v1.Greeting, error) {
	found, err := s.uc.GetGreeting(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return convertGreetingReply(found), nil
}

// ListGreetings handles GET /v1/greetings.
func (s *GreeterService) ListGreetings(ctx context.Context, req *v1.ListGreetingsRequest) (*v1.ListGreetingsReply, error) {
	items, total, err := s.uc.ListGreetings(ctx,
		biz.ListOffset(int(req.GetPageOffset())),
		biz.ListLimit(int(req.GetPageSize())),
	)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Greeting, 0, len(items))
	for _, item := range items {
		out = append(out, convertGreetingReply(item))
	}
	return &v1.ListGreetingsReply{
		Greetings: out,
		Total:     int32(total),
	}, nil
}

// UpdateGreeting handles PATCH /v1/greetings/{greeting.name} with optional FieldMask partial updates.
func (s *GreeterService) UpdateGreeting(ctx context.Context, req *v1.UpdateGreetingRequest) (*v1.Greeting, error) {
	in := req.GetGreeting()
	if in == nil {
		return nil, biz.ErrInvalidArgument
	}

	do := convertGreeting(in)
	if mask := req.GetUpdateMask(); mask != nil && len(mask.GetPaths()) > 0 {
		current, err := s.uc.GetGreeting(ctx, in.GetName())
		if err != nil {
			return nil, err
		}
		merged := &biz.Greeting{
			Name:    current.Name,
			Content: current.Content,
		}
		for _, path := range mask.GetPaths() {
			switch path {
			case "content", "greeting.content":
				merged.Content = in.GetContent()
			default:
				return nil, biz.ErrInvalidArgument
			}
		}
		do = merged
	}

	updated, err := s.uc.UpdateGreeting(ctx, do)
	if err != nil {
		return nil, err
	}
	return convertGreetingReply(updated), nil
}

// DeleteGreeting handles DELETE /v1/greetings/{name}.
func (s *GreeterService) DeleteGreeting(ctx context.Context, req *v1.DeleteGreetingRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteGreeting(ctx, req.GetName()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// convertGreeting maps an incoming protobuf DTO into a pure biz.Greeting DO.
// Server-assigned timestamps are intentionally omitted on write paths.
func convertGreeting(in *v1.Greeting) *biz.Greeting {
	if in == nil {
		return nil
	}
	return &biz.Greeting{
		Name:    in.GetName(),
		Content: in.GetContent(),
	}
}

// convertGreetingReply maps a biz.Greeting DO into its outbound protobuf DTO.
func convertGreetingReply(in *biz.Greeting) *v1.Greeting {
	if in == nil {
		return nil
	}
	return &v1.Greeting{
		Name:      in.Name,
		Content:   in.Content,
		CreatedAt: timestamppb.New(in.CreatedAt),
		UpdatedAt: timestamppb.New(in.UpdatedAt),
	}
}
