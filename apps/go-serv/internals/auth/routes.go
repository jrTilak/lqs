package auth

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterAuthRoutes(r *gin.RouterGroup, db *gorm.DB) {
	r.POST("/login/otp", func(c *gin.Context) {
		requestLoginOTPHandler(c, db)
	})

	r.POST("/login", func(c *gin.Context) {
		loginHandler(c, db)
	})

	r.GET("/me", RequireAuth(db), getMeHandler)
}
