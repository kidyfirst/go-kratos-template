// Package biz owns pure domain models (DO), repository interfaces, domain errors,
// and business usecases. It never imports service or data.
package biz

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/atreus-go/atreus/log"
	v1 "github.com/atreus-go/idl/helloworld/v1"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

var (
	// ErrGreetingNotFound is returned when a requested greeting resource does not exist.
	ErrGreetingNotFound = v1.ErrorGreetingNotFound("greeting not found")
	// ErrInvalidArgument is returned when domain invariants are violated.
	ErrInvalidArgument = v1.ErrorInvalidArgument("invalid greeting argument")
	// ErrGreetingAlreadyExists is returned when creating a duplicate greeting name.
	ErrGreetingAlreadyExists = v1.ErrorGreetingAlreadyExists("greeting already exists")
)

// Greeting is the pure Domain Object (DO). No protobuf or storage tags are allowed here.
type Greeting struct {
	Name      string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ListOptions holds pagination parameters for repository queries.
type ListOptions struct {
	Offset int
	Limit  int
}

// ListOption configures ListOptions without leaking storage primitives.
type ListOption func(*ListOptions)

// ListOffset sets the zero-based query offset.
func ListOffset(offset int) ListOption {
	return func(o *ListOptions) { o.Offset = offset }
}

// ListLimit sets the maximum number of items to return.
func ListLimit(limit int) ListOption {
	return func(o *ListOptions) { o.Limit = limit }
}

// ResolveListOptions applies defaults and bounds to a slice of ListOption.
func ResolveListOptions(opts ...ListOption) (ListOptions, error) {
	resolved := ListOptions{Limit: defaultListLimit}
	for _, opt := range opts {
		if opt != nil {
			opt(&resolved)
		}
	}
	if resolved.Offset < 0 || resolved.Limit < 0 {
		return ListOptions{}, ErrInvalidArgument
	}
	if resolved.Limit == 0 {
		resolved.Limit = defaultListLimit
	}
	if resolved.Limit > maxListLimit {
		resolved.Limit = maxListLimit
	}
	return resolved, nil
}

// GreeterRepo declares the storage inversion boundary implemented by the data layer.
type GreeterRepo interface {
	Create(ctx context.Context, g *Greeting) (*Greeting, error)
	Update(ctx context.Context, g *Greeting) (*Greeting, error)
	Delete(ctx context.Context, name string) error
	FindByName(ctx context.Context, name string) (*Greeting, error)
	List(ctx context.Context, opts ...ListOption) (items []*Greeting, total int, err error)
}

// GreeterUsecase orchestrates domain rules for greetings.
type GreeterUsecase struct {
	repo GreeterRepo
	log  *log.Helper
}

// NewGreeterUsecase constructs a GreeterUsecase.
func NewGreeterUsecase(repo GreeterRepo, logger log.Logger) *GreeterUsecase {
	return &GreeterUsecase{
		repo: repo,
		log:  log.NewHelper(log.With(logger, "module", "helloworld/biz/greeter")),
	}
}

// SayHello returns a persisted custom greeting for name if one exists, or synthesizes
// the canonical default domain greeting when none has been customized yet.
func (uc *GreeterUsecase) SayHello(ctx context.Context, name string) (*Greeting, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidArgument
	}

	g, err := uc.repo.FindByName(ctx, name)
	if err == nil {
		return g, nil
	}
	if !v1.IsGreetingNotFound(err) {
		return nil, err
	}

	now := time.Now().UTC()
	return &Greeting{
		Name:      name,
		Content:   fmt.Sprintf("Hello, %s! Welcome to Kratos Atreus microservice.", name),
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// CreateGreeting validates domain invariants and persists a new Greeting.
func (uc *GreeterUsecase) CreateGreeting(ctx context.Context, g *Greeting) (*Greeting, error) {
	normalized, err := normalizeGreeting(g)
	if err != nil {
		return nil, err
	}
	uc.log.WithContext(ctx).Infow("msg", "creating greeting", "name", normalized.Name)
	return uc.repo.Create(ctx, normalized)
}

// GetGreeting retrieves a persisted Greeting by name.
func (uc *GreeterUsecase) GetGreeting(ctx context.Context, name string) (*Greeting, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidArgument
	}
	return uc.repo.FindByName(ctx, name)
}

// ListGreetings lists persisted Greetings using functional pagination options.
func (uc *GreeterUsecase) ListGreetings(ctx context.Context, opts ...ListOption) ([]*Greeting, int, error) {
	return uc.repo.List(ctx, opts...)
}

// UpdateGreeting validates and updates an existing Greeting.
func (uc *GreeterUsecase) UpdateGreeting(ctx context.Context, g *Greeting) (*Greeting, error) {
	normalized, err := normalizeGreeting(g)
	if err != nil {
		return nil, err
	}
	uc.log.WithContext(ctx).Infow("msg", "updating greeting", "name", normalized.Name)
	return uc.repo.Update(ctx, normalized)
}

// DeleteGreeting deletes a persisted Greeting by name.
func (uc *GreeterUsecase) DeleteGreeting(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrInvalidArgument
	}
	uc.log.WithContext(ctx).Infow("msg", "deleting greeting", "name", name)
	return uc.repo.Delete(ctx, name)
}

func normalizeGreeting(g *Greeting) (*Greeting, error) {
	if g == nil {
		return nil, ErrInvalidArgument
	}
	name := strings.TrimSpace(g.Name)
	content := strings.TrimSpace(g.Content)
	if name == "" || content == "" {
		return nil, ErrInvalidArgument
	}
	return &Greeting{
		Name:    name,
		Content: content,
	}, nil
}
