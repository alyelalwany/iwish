package main

import (
	"iwish/backend/internal/db"
	"iwish/backend/internal/handlers"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
		return
	}
	db.Connect()
	r := gin.Default()
	r.Use(func(c *gin.Context) { c.Header("Access-Control-Allow-Origin", "*") }) // CORS for Vue
	api := r.Group("/api")
	handlers.RegisterItemRoutes(api.Group("/items"))
	err = r.Run(":8080")
	if err != nil {
		log.Fatal("Error starting the server", err)
		return
	}
}
