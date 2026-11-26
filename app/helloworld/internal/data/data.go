package data

import (
	"sync"

	"github.com/atreus-go/app/helloworld/internal/conf"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewGreeterRepo)

// Data .
type Data struct {
	log   *log.Helper
	mu    sync.RWMutex
	store map[string]*greeterPO
}

// NewData .
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
	}
	d := &Data{
		log:   log.NewHelper(log.With(logger, "module", "data")),
		store: make(map[string]*greeterPO),
	}
	return d, cleanup, nil
}
