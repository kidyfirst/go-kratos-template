// Package logging provides structured server and client RPC access log middlewares.
package logging

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

const maxArgLength = 512

// Redactor allows sensitive request DTOs to mask secrets before logging.
type Redactor interface {
	Redact() string
}

// Server logs inbound HTTP and gRPC requests with structured latency, status code, and error details.
func Server(logger log.Logger) middleware.Middleware {
	helper := log.NewHelper(log.With(logger, "module", "atreus/middleware/logging"))
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			var (
				component string
				operation string
			)
			if info, ok := transport.FromServerContext(ctx); ok {
				component = info.Kind().String()
				operation = info.Operation()
			}

			start := time.Now()
			reply, err := handler(ctx, req)
			latencyMs := float64(time.Since(start).Microseconds()) / 1000.0

			code := int32(200)
			reason := ""
			level := log.LevelInfo
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
				if code >= 500 {
					level = log.LevelError
				} else {
					level = log.LevelWarn
				}
			}

			kvs := []any{
				"kind", "server",
				"component", component,
				"operation", operation,
				"args", extractArgs(req),
				"code", code,
				"reason", reason,
				"latency_ms", latencyMs,
			}
			if err != nil {
				kvs = append(kvs, "error", err.Error())
			}
			helper.WithContext(ctx).Log(level, kvs...)
			return reply, err
		}
	}
}

// Client logs outbound HTTP and gRPC client invocations.
func Client(logger log.Logger) middleware.Middleware {
	helper := log.NewHelper(log.With(logger, "module", "atreus/middleware/logging"))
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			var (
				component string
				operation string
			)
			if info, ok := transport.FromClientContext(ctx); ok {
				component = info.Kind().String()
				operation = info.Operation()
			}

			start := time.Now()
			reply, err := handler(ctx, req)
			latencyMs := float64(time.Since(start).Microseconds()) / 1000.0

			code := int32(200)
			reason := ""
			level := log.LevelInfo
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
				level = log.LevelError
			}

			kvs := []any{
				"kind", "client",
				"component", component,
				"operation", operation,
				"args", extractArgs(req),
				"code", code,
				"reason", reason,
				"latency_ms", latencyMs,
			}
			if err != nil {
				kvs = append(kvs, "error", err.Error())
			}
			helper.WithContext(ctx).Log(level, kvs...)
			return reply, err
		}
	}
}

func extractArgs(req any) string {
	if req == nil {
		return ""
	}
	var s string
	switch v := req.(type) {
	case Redactor:
		s = v.Redact()
	case fmt.Stringer:
		s = v.String()
	default:
		s = fmt.Sprintf("%+v", req)
	}
	if len(s) > maxArgLength {
		return s[:maxArgLength] + "...(truncated)"
	}
	return s
}
