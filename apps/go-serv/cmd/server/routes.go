package main

import (
	"github.com/gin-gonic/gin"
	"github.com/jrtilak/lqs/internals/auth"
	"gorm.io/gorm"
)

func registerRoutes(r *gin.Engine, db *gorm.DB) {
	rv1 := r.Group("/api/v1")
	auth.RegisterAuthRoutes(rv1.Group("/auth"), db)
}
