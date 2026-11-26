package biz

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/atreus-go/atreus/log"
	v1 "github.com/atreus-go/idl/helloworld/v1"
)

type fakeGreeterRepo struct {
	items map[string]*Greeting
}

func newFakeRepo() *fakeGreeterRepo {
	return &fakeGreeterRepo{items: make(map[string]*Greeting)}
}

func (f *fakeGreeterRepo) Create(_ context.Context, g *Greeting) (*Greeting, error) {
	if _, ok := f.items[g.Name]; ok {
		return nil, ErrGreetingAlreadyExists
	}
	now := time.Now().UTC()
	saved := &Greeting{Name: g.Name, Content: g.Content, CreatedAt: now, UpdatedAt: now}
	f.items[g.Name] = saved
	return saved, nil
}

func (f *fakeGreeterRepo) Update(_ context.Context, g *Greeting) (*Greeting, error) {
	cur, ok := f.items[g.Name]
	if !ok {
		return nil, ErrGreetingNotFound
	}
	updated := &Greeting{Name: g.Name, Content: g.Content, CreatedAt: cur.CreatedAt, UpdatedAt: time.Now().UTC()}
	f.items[g.Name] = updated
	return updated, nil
}

func (f *fakeGreeterRepo) Delete(_ context.Context, name string) error {
	if _, ok := f.items[name]; !ok {
		return ErrGreetingNotFound
	}
	delete(f.items, name)
	return nil
}

func (f *fakeGreeterRepo) FindByName(_ context.Context, name string) (*Greeting, error) {
	g, ok := f.items[name]
	if !ok {
		return nil, ErrGreetingNotFound
	}
	return g, nil
}

func (f *fakeGreeterRepo) List(_ context.Context, opts ...ListOption) ([]*Greeting, int, error) {
	if _, err := ResolveListOptions(opts...); err != nil {
		return nil, 0, err
	}
	out := make([]*Greeting, 0, len(f.items))
	for _, item := range f.items {
		out = append(out, item)
	}
	return out, len(out), nil
}

func TestGreeterUsecase(t *testing.T) {
	logger := log.New(log.WithOutput(io.Discard))
	uc := NewGreeterUsecase(newFakeRepo(), logger)
	ctx := context.Background()

	// 1. Default greeting synthesis when name is not customized in repo.
	def, err := uc.SayHello(ctx, "  Antigravity ")
	if err != nil {
		t.Fatalf("SayHello failed: %v", err)
	}
	if def.Name != "Antigravity" || def.Content == "" {
		t.Fatalf("unexpected default greeting: %+v", def)
	}

	// 2. Create custom greeting and verify SayHello returns persisted version.
	created, err := uc.CreateGreeting(ctx, &Greeting{Name: "Alice", Content: "Custom hi Alice"})
	if err != nil {
		t.Fatalf("CreateGreeting failed: %v", err)
	}
	if created.Content != "Custom hi Alice" {
		t.Errorf("unexpected content: %s", created.Content)
	}

	got, err := uc.SayHello(ctx, "Alice")
	if err != nil || got.Content != "Custom hi Alice" {
		t.Fatalf("expected custom greeting on SayHello, got %+v (err=%v)", got, err)
	}

	// 3. Duplicate create returns 409 GREETING_ALREADY_EXISTS.
	if _, err := uc.CreateGreeting(ctx, &Greeting{Name: "Alice", Content: "Dup"}); !v1.IsGreetingAlreadyExists(err) {
		t.Fatalf("expected GreetingAlreadyExists error, got %v", err)
	}

	// 4. Update & Delete lifecycle.
	updated, err := uc.UpdateGreeting(ctx, &Greeting{Name: "Alice", Content: "Updated hi"})
	if err != nil || updated.Content != "Updated hi" {
		t.Fatalf("UpdateGreeting failed: %+v (err=%v)", updated, err)
	}
	if err := uc.DeleteGreeting(ctx, "Alice"); err != nil {
		t.Fatalf("DeleteGreeting failed: %v", err)
	}
	if _, err := uc.GetGreeting(ctx, "Alice"); !v1.IsGreetingNotFound(err) {
		t.Fatalf("expected GreetingNotFound after delete, got %v", err)
	}

	// 5. Validation errors.
	if _, err := uc.CreateGreeting(ctx, &Greeting{Name: "  ", Content: "x"}); !v1.IsInvalidArgument(err) {
		t.Fatalf("expected InvalidArgument for blank name, got %v", err)
	}
}
