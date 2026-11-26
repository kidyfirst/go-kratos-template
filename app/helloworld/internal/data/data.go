// Package data owns Persistent Objects (PO), storage clients, and repository
// implementations. It converts DO <-> PO at its boundary and never imports DTOs or service.
package data

import (
	"sync"

	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/atreus-go/atreus/log"
	"github.com/google/wire"
)

// ProviderSet wires data-layer constructors.
var ProviderSet = wire.NewSet(NewData, NewGreeterRepo)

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
