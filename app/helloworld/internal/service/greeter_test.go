package service

import (
	"context"
	"os"
	"testing"

	"github.com/atreus-go/app/helloworld/internal/biz"
	v1 "github.com/atreus-go/idl/helloworld/v1"
	"github.com/go-kratos/kratos/v2/log"
)

type mockRepo struct{}

func (m *mockRepo) Save(ctx context.Context, g *biz.Greeter) (*biz.Greeter, error) {
	return g, nil
}

func (m *mockRepo) FindByName(ctx context.Context, name string) (*biz.Greeter, error) {
	return &biz.Greeter{Name: name, Content: "Hello " + name}, nil
}

func TestGreeterService(t *testing.T) {
	logger := log.NewStdLogger(os.Stdout)
	uc := biz.NewGreeterUsecase(&mockRepo{}, logger)
	srv := NewGreeterService(uc, logger)

	ctx := context.Background()
	reply, err := srv.SayHello(ctx, &v1.HelloRequest{Name: "Charlie"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reply.Message != "Hello Charlie" {
		t.Errorf("expected 'Hello Charlie', got %s", reply.Message)
	}
}
