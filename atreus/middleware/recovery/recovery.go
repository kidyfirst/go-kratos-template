package recovery

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	krecovery "github.com/go-kratos/kratos/v2/middleware/recovery"
)

func Recovery(logger log.Logger) middleware.Middleware {
	logHelper := log.NewHelper(log.With(logger, "module", "middleware/recovery"))
	return krecovery.Recovery(
		krecovery.WithHandler(func(ctx context.Context, req, panicReason interface{}) error {
			logHelper.WithContext(ctx).Errorf("panic recovered: %v, req: %v", panicReason, req)
			return errors.InternalServer("INTERNAL_PANIC", "internal server panic recovered")
		}),
	)
}
