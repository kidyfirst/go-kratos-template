// Package tracing wraps OpenTelemetry distributed tracing middlewares for Kratos transports.
package tracing

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	ktracing "github.com/go-kratos/kratos/v2/middleware/tracing"
)

// Option aliases kratos tracing.Option.
type Option = ktracing.Option

var (
	WithPropagator     = ktracing.WithPropagator
	WithTracerProvider = ktracing.WithTracerProvider
	WithTracerName     = ktracing.WithTracerName
)

// Server returns an inbound OpenTelemetry span middleware.
func Server(opts ...Option) middleware.Middleware {
	return ktracing.Server(opts...)
}

// Client returns an outbound OpenTelemetry span middleware.
func Client(opts ...Option) middleware.Middleware {
	return ktracing.Client(opts...)
}

// TraceID returns a log.Valuer that extracts the active trace ID from context.
func TraceID() log.Valuer {
	return ktracing.TraceID()
}

// SpanID returns a log.Valuer that extracts the active span ID from context.
func SpanID() log.Valuer {
	return ktracing.SpanID()
}
