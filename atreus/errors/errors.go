// Package errors wraps Kratos structured RPC/HTTP errors with status codes and reasons.
package errors

import (
	"fmt"

	kerrors "github.com/go-kratos/kratos/v2/errors"
)

// Error aliases Kratos's structured status error type.
type Error = kerrors.Error

// New constructs a structured Error with an HTTP-compatible code, machine reason, and message.
func New(code int, reason, message string) *Error {
	return kerrors.New(code, reason, message)
}

// Errorf constructs a formatted structured Error.
func Errorf(code int, reason, format string, a ...any) *Error {
	return kerrors.New(code, reason, fmt.Sprintf(format, a...))
}

func BadRequest(reason, message string) *Error         { return kerrors.BadRequest(reason, message) }
func Unauthorized(reason, message string) *Error       { return kerrors.Unauthorized(reason, message) }
func Forbidden(reason, message string) *Error          { return kerrors.Forbidden(reason, message) }
func NotFound(reason, message string) *Error           { return kerrors.NotFound(reason, message) }
func Conflict(reason, message string) *Error           { return kerrors.Conflict(reason, message) }
func InternalServer(reason, message string) *Error     { return kerrors.InternalServer(reason, message) }
func ServiceUnavailable(reason, message string) *Error { return kerrors.ServiceUnavailable(reason, message) }
func GatewayTimeout(reason, message string) *Error     { return kerrors.GatewayTimeout(reason, message) }

// Code extracts the status code of err (returns 200 if nil, 500 if unknown).
func Code(err error) int { return int(kerrors.Code(err)) }

// Reason extracts the machine-readable error reason string.
func Reason(err error) string { return kerrors.Reason(err) }

// Is reports whether any error in err's tree matches target.
func Is(err, target error) bool { return kerrors.Is(err, target) }

// As finds the first error in err's tree that matches target.
func As(err error, target any) bool { return kerrors.As(err, target) }

// FromError converts any Go/gRPC error into a structured *Error.
func FromError(err error) *Error { return kerrors.FromError(err) }
