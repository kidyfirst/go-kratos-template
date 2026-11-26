package data

import (
	"context"
	"os"
	"testing"

	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

func TestGreeterRepo(t *testing.T) {
	logger := log.NewStdLogger(os.Stdout)
	d, cleanup, err := NewData(nil, logger)
	if err != nil {
		t.Fatalf("unexpected error creating data: %v", err)
	}
	defer cleanup()

	repo := NewGreeterRepo(d, logger)
	ctx := context.Background()

	saved, err := repo.Save(ctx, &biz.Greeter{Name: "Bob", Content: "Hello Bob", Timestamp: 123456})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Name != "Bob" {
		t.Errorf("expected Bob, got %s", saved.Name)
	}

	got, err := repo.FindByName(ctx, "Bob")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Content != "Hello Bob" {
		t.Errorf("expected 'Hello Bob', got %s", got.Content)
	}
}
