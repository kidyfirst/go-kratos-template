package auth

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

type contextKey string

const (
	tokenContextKey contextKey = "x-user-token"
)

func Server(skipPaths ...string) middleware.Middleware {
	skipMap := make(map[string]bool)
	for _, p := range skipPaths {
		skipMap[p] = true
	}

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if tr, ok := transport.FromServerContext(ctx); ok {
				if skipMap[tr.Operation()] {
					return handler(ctx, req)
				}
				authHeader := tr.RequestHeader().Get("Authorization")
				if authHeader != "" {
					parts := strings.SplitN(authHeader, " ", 2)
					if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
						ctx = context.WithValue(ctx, tokenContextKey, parts[1])
					}
				}
			}
			return handler(ctx, req)
		}
	}
}

func TokenFromContext(ctx context.Context) string {
	if val, ok := ctx.Value(tokenContextKey).(string); ok {
		return val
	}
	return ""
}
