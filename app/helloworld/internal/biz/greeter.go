package biz

import (
	"context"
	"time"

	v1 "github.com/atreus-go/idl/helloworld/v1"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrUserNotFound = errors.NotFound(v1.ErrorReason_USER_NOT_FOUND.String(), "user not found")
	ErrInvalidName  = errors.BadRequest(v1.ErrorReason_INVALID_NAME.String(), "invalid name")
)

// Greeter is a Greeter Domain Object (DO).
type Greeter struct {
	Name      string
	Content   string
	Timestamp int64
}

// GreeterRepo is a Greeter repo interface (declared in biz, implemented in data).
type GreeterRepo interface {
	Save(context.Context, *Greeter) (*Greeter, error)
	FindByName(context.Context, string) (*Greeter, error)
}

// GreeterUsecase is a Greeter usecase.
type GreeterUsecase struct {
	repo GreeterRepo
	log  *log.Helper
}

// NewGreeterUsecase new a Greeter usecase.
func NewGreeterUsecase(repo GreeterRepo, logger log.Logger) *GreeterUsecase {
	return &GreeterUsecase{repo: repo, log: log.NewHelper(log.With(logger, "module", "usecase/greeter"))}
}

// CreateGreeter creates a Greeter, and returns the new Greeter.
func (uc *GreeterUsecase) CreateGreeter(ctx context.Context, g *Greeter) (*Greeter, error) {
	if g.Name == "" {
		return nil, ErrInvalidName
	}
	g.Timestamp = time.Now().Unix()
	uc.log.WithContext(ctx).Infof("CreateGreeter: %v", g.Name)
	return uc.repo.Save(ctx, g)
}

// GetGreeter gets a Greeter by name.
func (uc *GreeterUsecase) GetGreeter(ctx context.Context, name string) (*Greeter, error) {
	if name == "" {
		return nil, ErrInvalidName
	}
	uc.log.WithContext(ctx).Infof("GetGreeter: %v", name)
	return uc.repo.FindByName(ctx, name)
}
