package service

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/atreus-go/atreus/log"
	v1 "github.com/atreus-go/idl/helloworld/v1"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type stubGreeterRepo struct {
	store map[string]*biz.Greeting
}

func newStubRepo() *stubGreeterRepo {
	return &stubGreeterRepo{store: make(map[string]*biz.Greeting)}
}

func (s *stubGreeterRepo) Create(_ context.Context, g *biz.Greeting) (*biz.Greeting, error) {
	if _, exists := s.store[g.Name]; exists {
		return nil, biz.ErrGreetingAlreadyExists
	}
	now := time.Now().UTC()
	out := &biz.Greeting{Name: g.Name, Content: g.Content, CreatedAt: now, UpdatedAt: now}
	s.store[g.Name] = out
	return out, nil
}

func (s *stubGreeterRepo) Update(_ context.Context, g *biz.Greeting) (*biz.Greeting, error) {
	cur, exists := s.store[g.Name]
	if !exists {
		return nil, biz.ErrGreetingNotFound
	}
	out := &biz.Greeting{Name: g.Name, Content: g.Content, CreatedAt: cur.CreatedAt, UpdatedAt: time.Now().UTC()}
	s.store[g.Name] = out
	return out, nil
}

func (s *stubGreeterRepo) Delete(_ context.Context, name string) error {
	if _, exists := s.store[name]; !exists {
		return biz.ErrGreetingNotFound
	}
	delete(s.store, name)
	return nil
}

func (s *stubGreeterRepo) FindByName(_ context.Context, name string) (*biz.Greeting, error) {
	g, exists := s.store[name]
	if !exists {
		return nil, biz.ErrGreetingNotFound
	}
	return g, nil
}

func (s *stubGreeterRepo) List(_ context.Context, _ ...biz.ListOption) ([]*biz.Greeting, int, error) {
	items := make([]*biz.Greeting, 0, len(s.store))
	for _, g := range s.store {
		items = append(items, g)
	}
	return items, len(items), nil
}

func TestGreeterServiceDTOConversionAndFieldMask(t *testing.T) {
	logger := log.New(log.WithOutput(io.Discard))
	uc := biz.NewGreeterUsecase(newStubRepo(), logger)
	svc := NewGreeterService(uc)

	ctx := context.Background()

	// 1. SayHello before customization.
	hello, err := svc.SayHello(ctx, &v1.HelloRequest{Name: "Charlie"})
	if err != nil {
		t.Fatalf("SayHello failed: %v", err)
	}
	if hello.GetMessage() == "" || hello.GetRepliedAt() == nil {
		t.Fatalf("unexpected HelloReply: %+v", hello)
	}

	// 2. Full DTO <-> DO CRUD round-trip with FieldMask partial update.
	created, err := svc.CreateGreeting(ctx, &v1.CreateGreetingRequest{
		Greeting: &v1.Greeting{Name: "Charlie", Content: "Bonjour Charlie!"},
	})
	if err != nil {
		t.Fatalf("CreateGreeting failed: %v", err)
	}
	if created.GetContent() != "Bonjour Charlie!" || created.GetCreatedAt() == nil {
		t.Fatalf("unexpected created DTO: %+v", created)
	}

	listed, err := svc.ListGreetings(ctx, &v1.ListGreetingsRequest{PageSize: 10, PageOffset: 0})
	if err != nil || listed.GetTotal() != 1 {
		t.Fatalf("ListGreetings failed: %+v (err=%v)", listed, err)
	}

	// Valid FieldMask update on "content".
	updated, err := svc.UpdateGreeting(ctx, &v1.UpdateGreetingRequest{
		Greeting:   &v1.Greeting{Name: "Charlie", Content: "Hola Charlie!"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"content"}},
	})
	if err != nil || updated.GetContent() != "Hola Charlie!" {
		t.Fatalf("UpdateGreeting with FieldMask failed: %+v (err=%v)", updated, err)
	}

	// Invalid FieldMask path (immutable field) must return InvalidArgument.
	_, err = svc.UpdateGreeting(ctx, &v1.UpdateGreetingRequest{
		Greeting:   &v1.Greeting{Name: "Charlie", Content: "Ignored"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"created_at"}},
	})
	if !v1.IsInvalidArgument(err) {
		t.Fatalf("expected InvalidArgument for unsupported FieldMask path, got %v", err)
	}

	if _, err := svc.DeleteGreeting(ctx, &v1.DeleteGreetingRequest{Name: "Charlie"}); err != nil {
		t.Fatalf("DeleteGreeting failed: %v", err)
	}
	if _, err := svc.GetGreeting(ctx, &v1.GetGreetingRequest{Name: "Charlie"}); !v1.IsGreetingNotFound(err) {
		t.Fatalf("expected 404 after DeleteGreeting, got %v", err)
	}
}
