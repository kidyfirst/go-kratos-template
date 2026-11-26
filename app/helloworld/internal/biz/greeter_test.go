package biz

import (
	"context"
	"os"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
)

type mockGreeterRepo struct {
	data map[string]*Greeter
}

func (m *mockGreeterRepo) Save(ctx context.Context, g *Greeter) (*Greeter, error) {
	m.data[g.Name] = g
	return g, nil
}

func (m *mockGreeterRepo) FindByName(ctx context.Context, name string) (*Greeter, error) {
	if g, ok := m.data[name]; ok {
		return g, nil
	}
	return nil, ErrUserNotFound
}

func TestGreeterUsecase(t *testing.T) {
	repo := &mockGreeterRepo{data: make(map[string]*Greeter)}
	logger := log.NewStdLogger(os.Stdout)
	uc := NewGreeterUsecase(repo, logger)

	ctx := context.Background()

	// Test create
	g, err := uc.CreateGreeter(ctx, &Greeter{Name: "Alice", Content: "Hello Alice"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Name != "Alice" {
		t.Errorf("expected Alice, got %s", g.Name)
	}

	// Test get
	found, err := uc.GetGreeter(ctx, "Alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found.Content != "Hello Alice" {
		t.Errorf("expected 'Hello Alice', got %s", found.Content)
	}

	// Test invalid name
	_, err = uc.CreateGreeter(ctx, &Greeter{Name: ""})
	if err == nil {
		t.Error("expected error for empty name, got nil")
	}
}
