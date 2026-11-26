package logging

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

func Server(logger log.Logger) middleware.Middleware {
	logHelper := log.NewHelper(log.With(logger, "module", "middleware/logging"))
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			var (
				kind      string
				operation string
			)
			if info, ok := transport.FromServerContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			startTime := time.Now()
			reply, err = handler(ctx, req)
			duration := time.Since(startTime)
			if err != nil {
				logHelper.WithContext(ctx).Errorf("kind: %s, operation: %s, duration: %v, error: %v", kind, operation, duration, err)
			} else {
				logHelper.WithContext(ctx).Infof("kind: %s, operation: %s, duration: %v", kind, operation, duration)
			}
			return
		}
	}
}
