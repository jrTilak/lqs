package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type userKey struct{}

// RequireAuth loads the user for an unexpired bearer session.
func RequireAuth(api huma.API, db *gorm.DB) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		scheme, token, _ := strings.Cut(ctx.Header("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			huma.WriteErr(api, ctx, http.StatusUnauthorized, "")
			return
		}

		var session UserSession
		err := db.WithContext(ctx.Context()).InnerJoins("User").
			Where("token = ? AND expires_at > ?", token, time.Now()).
			First(&session).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			huma.WriteErr(api, ctx, http.StatusUnauthorized, "")
			return
		}
		if err != nil {
			huma.WriteErr(api, ctx, http.StatusInternalServerError, "")
			return
		}

		next(huma.WithValue(ctx, userKey{}, session.User))
	}
}
