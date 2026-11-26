package errors

import (
	"fmt"

	"github.com/go-kratos/kratos/v2/errors"
)

func BadRequest(reason, message string) *errors.Error {
	return errors.BadRequest(reason, message)
}

func NotFound(reason, message string) *errors.Error {
	return errors.NotFound(reason, message)
}

func Unauthorized(reason, message string) *errors.Error {
	return errors.Unauthorized(reason, message)
}

func Forbidden(reason, message string) *errors.Error {
	return errors.Forbidden(reason, message)
}

func InternalServer(reason, message string) *errors.Error {
	return errors.InternalServer(reason, message)
}

func New(code int, reason, message string) *errors.Error {
	return errors.New(code, reason, message)
}

func Errorf(code int, reason, format string, a ...interface{}) *errors.Error {
	return errors.New(code, reason, fmt.Sprintf(format, a...))
}

func Is(err, target error) bool {
	return errors.Is(err, target)
}

func FromError(err error) *errors.Error {
	return errors.FromError(err)
}
