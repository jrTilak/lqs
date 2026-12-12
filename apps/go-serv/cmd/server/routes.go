package main

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/jrtilak/lqs/internals/auth"
	"github.com/jrtilak/lqs/internals/response"
	"gorm.io/gorm"
)

func registerRoutes(r *gin.Engine, db *gorm.DB) {
	config := huma.DefaultConfig("LQS API", "1.0.0")
	config.CreateHooks = nil // Keep Huma's $schema field out of response bodies.
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"sessionToken": {Type: "http", Scheme: "bearer", Description: "Use the session token returned by login."},
	}
	huma.NewError = response.HumaError

	api := humagin.New(r, config)
	auth.RegisterAuthRoutes(huma.NewGroup(api, "/api/v1/auth"), db)
}
