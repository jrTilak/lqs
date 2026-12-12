package main

import (
	"os"

	"github.com/jrtilak/lqs/internals/auth"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func connectDB() (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")))
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&auth.User{}, &auth.LoginRequest{}, &auth.UserSession{}); err != nil {
		return nil, err
	}
	return db, nil
}
