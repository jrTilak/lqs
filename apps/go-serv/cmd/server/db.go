package main

import (
	"github.com/jrtilak/lqs/internals/auth"
	"github.com/jrtilak/lqs/internals/env"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func connectDB() (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(env.Config.DatabaseURL))
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&auth.User{}, &auth.LoginRequest{}, &auth.UserSession{}); err != nil {
		return nil, err
	}
	return db, nil
}
