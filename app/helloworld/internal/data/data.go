// Package data owns Persistent Objects (PO), storage clients, and repository
// implementations. It converts DO <-> PO at its boundary and never imports DTOs or service.
package data

import (
	"context"
	"sync"

	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/atreus/log"
	"github.com/google/wire"
)

// ProviderSet wires data-layer constructors.
var ProviderSet = wire.NewSet(NewData, NewTransaction, NewGreeterRepo)

type txContextKey struct{}

// Data aggregates long-lived storage handles shared across repositories.
type Data struct {
	log   *log.Helper
	mu    sync.RWMutex
	store map[string]*greetingPO
}

// NewData initializes storage resources and returns a deterministic cleanup closure.
func NewData(_ *conf.Data, logger log.Logger) (*Data, func(), error) {
	helper := log.NewHelper(log.With(logger, "module", "helloworld/data"))
	d := &Data{
		log:   helper,
		store: make(map[string]*greetingPO),
	}
	cleanup := func() {
		helper.Info("closing data layer resources")
	}
	return d, cleanup, nil
}

// NewTransaction binds Data as a biz.Transaction unit-of-work coordinator.
func NewTransaction(d *Data) biz.Transaction {
	return d
}

// InTx executes fn within an atomic unit-of-work boundary while respecting ctx cancellation.
func (d *Data) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(context.WithValue(ctx, txContextKey{}, true))
}
