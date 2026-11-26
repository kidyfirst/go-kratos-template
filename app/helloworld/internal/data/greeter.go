package data

import (
	"context"
	"time"

	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

// greeterPO is Persistent Object (PO) owned by data layer.
type greeterPO struct {
	Name      string
	Content   string
	Timestamp int64
}

// newGreeter converts DO -> PO
func newGreeter(do *biz.Greeter) *greeterPO {
	return &greeterPO{
		Name:      do.Name,
		Content:   do.Content,
		Timestamp: do.Timestamp,
	}
}

// toBiz converts PO -> DO
func toBiz(po *greeterPO) *biz.Greeter {
	return &biz.Greeter{
		Name:      po.Name,
		Content:   po.Content,
		Timestamp: po.Timestamp,
	}
}

type greeterRepo struct {
	data *Data
	log  *log.Helper
}

// NewGreeterRepo returns biz.GreeterRepo interface implementation.
func NewGreeterRepo(data *Data, logger log.Logger) biz.GreeterRepo {
	return &greeterRepo{
		data: data,
		log:  log.NewHelper(log.With(logger, "module", "data/greeter")),
	}
}

func (r *greeterRepo) Save(ctx context.Context, g *biz.Greeter) (*biz.Greeter, error) {
	po := newGreeter(g)
	r.data.mu.Lock()
	r.data.store[po.Name] = po
	r.data.mu.Unlock()
	return toBiz(po), nil
}

func (r *greeterRepo) FindByName(ctx context.Context, name string) (*biz.Greeter, error) {
	r.data.mu.RLock()
	po, ok := r.data.store[name]
	r.data.mu.RUnlock()
	if !ok {
		return &biz.Greeter{
			Name:      name,
			Content:   "Hello, " + name + "! Welcome to Kratos Atreus microservice.",
			Timestamp: time.Now().Unix(),
		}, nil
	}
	return toBiz(po), nil
}
