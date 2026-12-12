package auth

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	apperr "github.com/jrtilak/lqs/internals/error"
	"github.com/jrtilak/lqs/internals/response"
	"gorm.io/gorm"
)

// RequireAuth loads the user for an unexpired bearer session.
func RequireAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			c.Abort()
			response.Error(c, apperr.ErrUnauthorized)
			return
		}

		var session UserSession
		err := db.WithContext(c.Request.Context()).InnerJoins("User").
			Where("token = ? AND expires_at > ?", token, time.Now()).
			First(&session).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.Abort()
			response.Error(c, apperr.ErrUnauthorized)
			return
		}
		if err != nil {
			c.Abort()
			response.Error(c, apperr.ErrInternalServerError)
			return
		}

		c.Set("user", session.User)
		c.Next()
	}
}
