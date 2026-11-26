package data

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/atreus-go/atreus/log"
)

// greetingPO is the Persistent Object (PO) owned exclusively by the data layer.
type greetingPO struct {
	Name      string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// newGreeting returns a defensive PO copy converted from a biz.Greeting DO.
func newGreeting(do *biz.Greeting, createdAt, updatedAt time.Time) *greetingPO {
	return &greetingPO{
		Name:      do.Name,
		Content:   do.Content,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

// toBiz converts a persisted greetingPO into an isolated biz.Greeting DO.
func toBiz(po *greetingPO) *biz.Greeting {
	if po == nil {
		return nil
	}
	return &biz.Greeting{
		Name:      po.Name,
		Content:   po.Content,
		CreatedAt: po.CreatedAt,
		UpdatedAt: po.UpdatedAt,
	}
}

type greeterRepo struct {
	data *Data
	log  *log.Helper
}

// NewGreeterRepo constructs a GreeterRepo returning the biz.GreeterRepo interface.
func NewGreeterRepo(data *Data, logger log.Logger) biz.GreeterRepo {
	return &greeterRepo{
		data: data,
		log:  log.NewHelper(log.With(logger, "module", "helloworld/data/greeter")),
	}
}

func (r *greeterRepo) Create(ctx context.Context, g *biz.Greeting) (*biz.Greeting, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()

	r.data.mu.Lock()
	defer r.data.mu.Unlock()

	if _, exists := r.data.store[g.Name]; exists {
		return nil, biz.ErrGreetingAlreadyExists
	}
	po := newGreeting(g, now, now)
	r.data.store[po.Name] = po
	return toBiz(po), nil
}

func (r *greeterRepo) Update(ctx context.Context, g *biz.Greeting) (*biz.Greeting, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()

	r.data.mu.Lock()
	defer r.data.mu.Unlock()

	existing, exists := r.data.store[g.Name]
	if !exists {
		return nil, biz.ErrGreetingNotFound
	}
	po := newGreeting(g, existing.CreatedAt, now)
	r.data.store[po.Name] = po
	return toBiz(po), nil
}

func (r *greeterRepo) Delete(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.data.mu.Lock()
	defer r.data.mu.Unlock()

	if _, exists := r.data.store[name]; !exists {
		return biz.ErrGreetingNotFound
	}
	delete(r.data.store, name)
	return nil
}

func (r *greeterRepo) FindByName(ctx context.Context, name string) (*biz.Greeting, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.data.mu.RLock()
	po, ok := r.data.store[name]
	r.data.mu.RUnlock()
	if !ok {
		return nil, biz.ErrGreetingNotFound
	}
	return toBiz(po), nil
}

func (r *greeterRepo) List(ctx context.Context, opts ...biz.ListOption) ([]*biz.Greeting, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	options, err := biz.ResolveListOptions(opts...)
	if err != nil {
		return nil, 0, err
	}

	r.data.mu.RLock()
	snapshot := make([]*greetingPO, 0, len(r.data.store))
	for _, po := range r.data.store {
		snapshot = append(snapshot, po)
	}
	r.data.mu.RUnlock()

	// Total ordering guarantees deterministic pagination across calls.
	slices.SortFunc(snapshot, func(a, b *greetingPO) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	total := len(snapshot)
	if options.Offset >= total {
		return []*biz.Greeting{}, total, nil
	}
	end := min(options.Offset+options.Limit, total)
	page := snapshot[options.Offset:end]

	items := make([]*biz.Greeting, 0, len(page))
	for _, po := range page {
		items = append(items, toBiz(po))
	}
	return items, total, nil
}
