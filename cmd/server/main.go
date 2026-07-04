package main

import (
	"log"
	"os"
	"real_estate_calculator/internal/database"
	"real_estate_calculator/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	apiKey := os.Getenv("RAPIDAPI_KEY")
	if apiKey == "" {
		log.Fatal("RAPIDAPI_KEY is missing")
	}

	database.InitDB()

	r := gin.Default()

	// Register the routes from our new internal/routes package
	routes.RegisterRoutes(r, apiKey)

	r.Run(":8080")
}
