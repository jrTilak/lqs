package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jrtilak/lqs/internals/env"
)

func main() {
	if err := env.Load(); err != nil {
		log.Fatal(err)
	}

	db, err := connectDB()
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()

	registerRoutes(router, db)

	if err := router.Run(); err != nil {
		log.Fatal(err)
	}
}
