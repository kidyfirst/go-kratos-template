package log

import (
	"context"
	"os"

	"github.com/go-kratos/kratos/v2/log"
	"go.opentelemetry.io/otel/trace"
)

var globalLogger log.Logger = log.With(
	log.NewStdLogger(os.Stdout),
	"ts", log.DefaultTimestamp,
	"caller", log.DefaultCaller,
)

func DefaultLogger() log.Logger {
	return globalLogger
}

func SetLogger(l log.Logger) {
	globalLogger = l
}

func NewHelper(logger log.Logger) *log.Helper {
	return log.NewHelper(logger)
}

func ContextLogger(ctx context.Context, logger log.Logger) *log.Helper {
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		logger = log.With(logger,
			"trace_id", spanCtx.TraceID().String(),
			"span_id", spanCtx.SpanID().String(),
		)
	}
	return log.NewHelper(logger)
}
