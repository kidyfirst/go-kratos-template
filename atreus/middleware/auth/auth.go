// Package auth provides Bearer token extraction, optional verification, and
// strongly-typed Principal context propagation.
package auth

import (
	"context"
	"maps"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

const (
	ReasonMissingToken = "MISSING_BEARER_TOKEN"
	ReasonInvalidToken = "INVALID_BEARER_TOKEN"
)

type (
	tokenContextKey     struct{}
	principalContextKey struct{}
)

// Principal represents an authenticated caller identity.
type Principal struct {
	Subject string
	Token   string
	Claims  map[string]string
}

// Verifier validates a raw Bearer token and returns the authenticated Principal.
type Verifier func(ctx context.Context, token string) (*Principal, error)

// Option configures the auth Server middleware.
type Option func(*options)

type options struct {
	skipOps  map[string]struct{}
	required bool
	verifier Verifier
}

// WithSkipOperations exempts specific RPC operation paths (e.g. "/helloworld.v1.Greeter/SayHello")
// from authentication checks.
func WithSkipOperations(ops ...string) Option {
	return func(o *options) {
		for _, op := range ops {
			o.skipOps[op] = struct{}{}
		}
	}
}

// WithRequired enforces that a valid Bearer token MUST be present on non-skipped operations.
// When false (the default), tokens are parsed opportunistically if supplied.
func WithRequired(required bool) Option {
	return func(o *options) { o.required = required }
}

// WithVerifier sets a custom token verification callback (e.g. JWT / OIDC / Introspection).
func WithVerifier(v Verifier) Option {
	return func(o *options) { o.verifier = v }
}

// Server returns an inbound authentication middleware.
func Server(opts ...Option) middleware.Middleware {
	o := &options{
		skipOps: make(map[string]struct{}),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}
			if _, skipped := o.skipOps[tr.Operation()]; skipped {
				return handler(ctx, req)
			}

			rawHeader := strings.TrimSpace(tr.RequestHeader().Get("Authorization"))
			if rawHeader == "" {
				if o.required {
					return nil, errors.Unauthorized(ReasonMissingToken, "authorization header is required")
				}
				return handler(ctx, req)
			}

			token, ok := extractBearerToken(rawHeader)
			if !ok {
				return nil, errors.Unauthorized(ReasonInvalidToken, "authorization header must use Bearer scheme")
			}

			ctx = context.WithValue(ctx, tokenContextKey{}, token)
			if o.verifier != nil {
				principal, err := o.verifier(ctx, token)
				if err != nil {
					if se := errors.FromError(err); se != nil && se.Code == 401 {
						return nil, err
					}
					return nil, errors.Unauthorized(ReasonInvalidToken, err.Error())
				}
				if principal != nil {
					cloned := &Principal{
						Subject: principal.Subject,
						Token:   token,
						Claims:  maps.Clone(principal.Claims),
					}
					ctx = WithPrincipal(ctx, cloned)
				}
			} else {
				ctx = WithPrincipal(ctx, &Principal{Token: token})
			}

			return handler(ctx, req)
		}
	}
}

func extractBearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

// WithPrincipal injects a Principal into ctx (useful in unit tests).
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, p)
}

// FromContext retrieves the authenticated Principal from ctx, if present.
func FromContext(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(principalContextKey{}).(*Principal)
	return p, ok && p != nil
}

// TokenFromContext retrieves the raw Bearer token string from ctx, if present.
func TokenFromContext(ctx context.Context) string {
	if token, ok := ctx.Value(tokenContextKey{}).(string); ok {
		return token
	}
	if p, ok := FromContext(ctx); ok {
		return p.Token
	}
	return ""
}
