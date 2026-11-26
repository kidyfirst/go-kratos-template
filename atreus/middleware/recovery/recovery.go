// Package recovery provides panic recovery middleware with full goroutine stack logging.
package recovery

import (
	"context"
	"runtime"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	krecovery "github.com/go-kratos/kratos/v2/middleware/recovery"
)

const stackBufferSize = 64 << 10 // 64 KiB

// Recovery intercepts panics in downstream handlers, logs the panic value and
// goroutine stack trace, and converts the failure into an HTTP 500 / gRPC INTERNAL error.
func Recovery(logger log.Logger) middleware.Middleware {
	helper := log.NewHelper(log.With(logger, "module", "atreus/middleware/recovery"))
	return krecovery.Recovery(
		krecovery.WithHandler(func(ctx context.Context, req, panicReason any) error {
			buf := make([]byte, stackBufferSize)
			n := runtime.Stack(buf, false)
			helper.WithContext(ctx).Log(log.LevelError,
				"msg", "panic recovered",
				"panic", panicReason,
				"req", req,
				"stack", string(buf[:n]),
			)
			return errors.InternalServer("INTERNAL_PANIC", "internal server error")
		}),
	)
}
