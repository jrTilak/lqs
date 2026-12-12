// Package response provides the JSON response format for LQS endpoints.
package response

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	apperr "github.com/jrtilak/lqs/internals/error"
)

// MessageOutput is a success response without a data field.
type MessageOutput struct {
	Body struct {
		Success bool   `json:"success" example:"true"`
		Message string `json:"message" example:"We’ve sent a sign-in code to your email."`
	}
}

// Output describes the response body so Huma can document each endpoint's data.
type Output[T any] struct {
	Body struct {
		Success bool   `json:"success" example:"true"`
		Message string `json:"message"`
		Data    T      `json:"data"`
	}
}

func Success[T any](message string, data T) *Output[T] {
	out := &Output[T]{}
	out.Body.Success = true
	out.Body.Message = message
	out.Body.Data = data
	return out
}

type Failure struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (f *Failure) Error() string  { return f.Message }
func (f *Failure) GetStatus() int { return f.Status }

// Error returns a user-facing failure without exposing internal errors.
func Error(cause error, message ...string) *Failure {
	err := apperr.New(cause)
	if len(message) > 0 && message[0] != "" {
		err.Message = message[0]
	}
	return &Failure{Status: err.Status, Message: err.Message}
}

// HumaError maps framework errors to the same JSON format as service errors.
func HumaError(status int, _ string, _ ...error) huma.StatusError {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return Error(apperr.ErrInvalidPayload)
	case http.StatusUnauthorized:
		return Error(apperr.ErrUnauthorized)
	case http.StatusInternalServerError:
		return Error(apperr.ErrInternalServerError)
	default:
		return &Failure{Status: status, Message: http.StatusText(status)}
	}
}
