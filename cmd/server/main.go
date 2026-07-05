package main

import (
    "log"
    "os"
    "real_estate_calculator/internal/database"
    "real_estate_calculator/internal/routes"
    "net/http"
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

    // 1. Initialize the Gin engine first
    r := gin.Default()

    // 2. Now you can safely tell Gin where templates are located
    r.LoadHTMLGlob("templates/*")
    r.GET("/", func(c *gin.Context) {
        c.HTML(http.StatusOK, "index.html", nil)
    })
    // Register the routes from our new internal/routes package
    routes.RegisterRoutes(r, apiKey)

    r.Run(":8080")
}
