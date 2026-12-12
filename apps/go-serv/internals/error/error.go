// Package error maps application error codes to HTTP statuses and user-facing messages.
package error

import "net/http"

type Code string

func (c Code) Error() string {
	return string(c)
}

const (
	ErrInternalServerError     Code = "ERR_INTERNAL_SERVER_ERROR"
	ErrInvalidPayload          Code = "ERR_INVALID_PAYLOAD"
	ErrUnauthorized            Code = "ERR_UNAUTHORIZED"
	ErrAuthInvalidOrExpiredOTP Code = "ERR_AUTH_INVALID_OR_EXPIRED_OTP"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// New maps known errors to responses and defaults to HTTP 500 for unknown errors.
func New(err error) *Error {
	switch err {
	case ErrAuthInvalidOrExpiredOTP:
		return &Error{http.StatusUnauthorized, "That code is incorrect or has expired. Try the latest code or request a new one."}
	case ErrUnauthorized:
		return &Error{http.StatusUnauthorized, "Please sign in to continue."}
	case ErrInvalidPayload:
		return &Error{http.StatusUnprocessableEntity, "Some information is missing or invalid. Please check your input payload and try again."}
	case ErrInternalServerError:
		return &Error{http.StatusInternalServerError, "Something went wrong. Please try again later."}
	default:
		return &Error{http.StatusInternalServerError, "Something went wrong. Please try again later."}
	}
}
