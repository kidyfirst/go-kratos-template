// Package middleware composes standard Atreus server and client middleware chains.
package middleware

import (
	"github.com/atreus-go/atreus/log"
	"github.com/atreus-go/atreus/middleware/logging"
	"github.com/atreus-go/atreus/middleware/metadata"
	"github.com/atreus-go/atreus/middleware/recovery"
	"github.com/atreus-go/atreus/middleware/tracing"
	"github.com/atreus-go/atreus/middleware/validate"
	kmiddleware "github.com/go-kratos/kratos/v2/middleware"
)

// Middleware aliases Kratos's Middleware function type.
type Middleware = kmiddleware.Middleware

// Chain composes multiple middlewares into one.
var Chain = kmiddleware.Chain

// DefaultServer builds the canonical inbound middleware pipeline in strict order:
//  1. recovery (outermost: catches panics in all inner layers)
//  2. tracing  (starts OpenTelemetry server span so trace.id is populated for logs)
//  3. metadata (extracts x-md-* cross-service headers)
//  4. logging  (structured access log with trace.id, status code, and latency)
//  5. validate (validates incoming DTO constraints before reaching business code)
//  6. extra    (service-specific middlewares such as auth or rate limiting)
func DefaultServer(logger log.Logger, extra ...Middleware) []Middleware {
	if logger == nil {
		logger = log.DefaultLogger()
	}
	chain := make([]Middleware, 0, 5+len(extra))
	chain = append(chain,
		recovery.Recovery(logger),
		tracing.Server(),
		metadata.Server(),
		logging.Server(logger),
		validate.Validator(),
	)
	for _, mw := range extra {
		if mw != nil {
			chain = append(chain, mw)
		}
	}
	return chain
}

// DefaultClient builds the canonical outbound RPC client middleware pipeline:
//  1. recovery
//  2. tracing  (propagates OpenTelemetry context downstream)
//  3. metadata (forwards x-md-global-* and client metadata headers)
//  4. logging  (logs outbound RPC latency and status)
//  5. extra
func DefaultClient(logger log.Logger, extra ...Middleware) []Middleware {
	if logger == nil {
		logger = log.DefaultLogger()
	}
	chain := make([]Middleware, 0, 4+len(extra))
	chain = append(chain,
		recovery.Recovery(logger),
		tracing.Client(),
		metadata.Client(),
		logging.Client(logger),
	)
	for _, mw := range extra {
		if mw != nil {
			chain = append(chain, mw)
		}
	}
	return chain
}
