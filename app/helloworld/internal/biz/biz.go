package biz

import (
	"context"

	"github.com/google/wire"
)

// ProviderSet wires domain usecase constructors.
var ProviderSet = wire.NewSet(NewGreeterUsecase)

// Transaction declares the storage-agnostic atomic unit-of-work seam implemented by data.
type Transaction interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}
