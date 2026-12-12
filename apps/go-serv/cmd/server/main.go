package main

import (
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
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
