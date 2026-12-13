/*
Package apperror defines the single error type used across every layer of the API.

Repositories, services and controllers return *apperror.Error values so that the
transport layer can translate them into the right gRPC/Connect code or HTTP status
without leaking internal details to clients.
*/
package apperror

import (
	"errors"
	"fmt"
	"net/http"

	"connectrpc.com/connect"

	commonv1 "github.com/go-grpc-next-monorepo/packages/proto/gen/go/common/v1"
)

type Code string

const (
	CodeInvalidArgument    Code = "INVALID_ARGUMENT"
	CodeNotFound           Code = "NOT_FOUND"
	CodeAlreadyExists      Code = "ALREADY_EXISTS"
	CodeUnauthenticated    Code = "UNAUTHENTICATED"
	CodePermissionDenied   Code = "PERMISSION_DENIED"
	CodeFailedPrecondition Code = "FAILED_PRECONDITION"
	CodeResourceExhausted  Code = "RESOURCE_EXHAUSTED"
	CodeUnavailable        Code = "UNAVAILABLE"
	CodeDeadlineExceeded   Code = "DEADLINE_EXCEEDED"
	CodeInternal           Code = "INTERNAL"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Error struct {
	Code    Code         `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
	cause   error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.cause
}

func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

func Wrap(err error, code Code, message string) *Error {
	return &Error{Code: code, Message: message, cause: err}
}

func InvalidArgument(message string, fields ...FieldError) *Error {
	return &Error{Code: CodeInvalidArgument, Message: message, Fields: fields}
}

func NotFound(resource string) *Error {
	return &Error{Code: CodeNotFound, Message: resource + " not found"}
}

func AlreadyExists(resource string) *Error {
	return &Error{Code: CodeAlreadyExists, Message: resource + " already exists"}
}

func Unauthenticated(message string) *Error {
	return &Error{Code: CodeUnauthenticated, Message: message}
}

func PermissionDenied(message string) *Error {
	return &Error{Code: CodePermissionDenied, Message: message}
}

func Unavailable(err error, message string) *Error {
	return &Error{Code: CodeUnavailable, Message: message, cause: err}
}

func Internal(err error) *Error {
	return &Error{Code: CodeInternal, Message: "internal server error", cause: err}
}

func From(err error) *Error {
	if err == nil {
		return nil
	}
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return &Error{Code: fromConnectCode(connectErr.Code()), Message: connectErr.Message(), cause: err}
	}
	return Internal(err)
}

func (e *Error) ConnectCode() connect.Code {
	switch e.Code {
	case CodeInvalidArgument:
		return connect.CodeInvalidArgument
	case CodeNotFound:
		return connect.CodeNotFound
	case CodeAlreadyExists:
		return connect.CodeAlreadyExists
	case CodeUnauthenticated:
		return connect.CodeUnauthenticated
	case CodePermissionDenied:
		return connect.CodePermissionDenied
	case CodeFailedPrecondition:
		return connect.CodeFailedPrecondition
	case CodeResourceExhausted:
		return connect.CodeResourceExhausted
	case CodeUnavailable:
		return connect.CodeUnavailable
	case CodeDeadlineExceeded:
		return connect.CodeDeadlineExceeded
	default:
		return connect.CodeInternal
	}
}

func (e *Error) HTTPStatus() int {
	switch e.Code {
	case CodeInvalidArgument:
		return http.StatusBadRequest
	case CodeNotFound:
		return http.StatusNotFound
	case CodeAlreadyExists:
		return http.StatusConflict
	case CodeUnauthenticated:
		return http.StatusUnauthorized
	case CodePermissionDenied:
		return http.StatusForbidden
	case CodeFailedPrecondition:
		return http.StatusPreconditionFailed
	case CodeResourceExhausted:
		return http.StatusTooManyRequests
	case CodeUnavailable:
		return http.StatusServiceUnavailable
	case CodeDeadlineExceeded:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

func (e *Error) ToConnect() *connect.Error {
	connectErr := connect.NewError(e.ConnectCode(), errors.New(e.Message))
	if len(e.Fields) == 0 {
		return connectErr
	}
	violations := make([]*commonv1.FieldViolation, 0, len(e.Fields))
	for _, field := range e.Fields {
		violations = append(violations, &commonv1.FieldViolation{
			Field:       field.Field,
			Description: field.Message,
		})
	}
	if detail, err := connect.NewErrorDetail(&commonv1.ValidationErrorDetail{Violations: violations}); err == nil {
		connectErr.AddDetail(detail)
	}
	return connectErr
}

func fromConnectCode(code connect.Code) Code {
	switch code {
	case connect.CodeInvalidArgument:
		return CodeInvalidArgument
	case connect.CodeNotFound:
		return CodeNotFound
	case connect.CodeAlreadyExists:
		return CodeAlreadyExists
	case connect.CodeUnauthenticated:
		return CodeUnauthenticated
	case connect.CodePermissionDenied:
		return CodePermissionDenied
	case connect.CodeFailedPrecondition:
		return CodeFailedPrecondition
	case connect.CodeResourceExhausted:
		return CodeResourceExhausted
	case connect.CodeUnavailable:
		return CodeUnavailable
	case connect.CodeDeadlineExceeded:
		return CodeDeadlineExceeded
	default:
		return CodeInternal
	}
}
