// Package response writes consistent JSON responses for Gin handlers.
package response

import (
	"github.com/gin-gonic/gin"
	apperr "github.com/jrtilak/lqs/internals/error"
)

type envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Success sends a successful response. Pass nil to omit data.
func Success(c *gin.Context, status int, message string, data any) {
	c.JSON(status, envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error sends the default message for an error or an optional user-facing message.
func Error(c *gin.Context, cause error, message ...string) {
	err := apperr.New(cause)
	if len(message) > 0 && message[0] != "" {
		err.Message = message[0]
	}
	c.JSON(err.Status, envelope{
		Success: false,
		Message: err.Message,
	})
}
