// Package metadata propagates x-md-* cross-service metadata headers across RPC boundaries.
package metadata

import (
	"context"

	kmd "github.com/go-kratos/kratos/v2/metadata"
	"github.com/go-kratos/kratos/v2/middleware"
	kmetadata "github.com/go-kratos/kratos/v2/middleware/metadata"
)

type (
	Metadata = kmd.Metadata
	Option   = kmetadata.Option
)

var (
	WithConstants        = kmetadata.WithConstants
	WithPropagatedPrefix = kmetadata.WithPropagatedPrefix
	New                  = kmd.New
)

// Pairs constructs a Metadata map from alternating key-value strings.
func Pairs(kv ...string) Metadata {
	md := kmd.New()
	for i := 0; i+1 < len(kv); i += 2 {
		md.Add(kv[i], kv[i+1])
	}
	return md
}

// Server extracts propagated request headers into the server metadata context.
func Server(opts ...Option) middleware.Middleware {
	return kmetadata.Server(opts...)
}

// Client forwards global and client metadata onto outbound transport headers.
func Client(opts ...Option) middleware.Middleware {
	return kmetadata.Client(opts...)
}

// FromServerContext reads inbound metadata attached by the Server middleware.
func FromServerContext(ctx context.Context) (Metadata, bool) {
	return kmd.FromServerContext(ctx)
}

// AppendToClientContext attaches key-value pairs to an outbound RPC context.
func AppendToClientContext(ctx context.Context, kv ...string) context.Context {
	return kmd.AppendToClientContext(ctx, kv...)
}
