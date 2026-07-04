package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"real_estate_calculator/internal/database"
	"real_estate_calculator/internal/tax"
)

var rapidApiKey string

func init() {
	err := godotenv.Load()
	if err != nil {
		err = godotenv.Load("../../.env")
	}

	rapidApiKey = os.Getenv("RAPIDAPI_KEY")
	if rapidApiKey == "" {
		log.Fatal("CRITICAL: Missing required RAPIDAPI_KEY in environment variables.")
	}

	// Spin up SQLite system context
	database.InitDB()
}

func main() {
	r := gin.Default()

	// Route 1: Evaluate a house property and cache the records
	r.GET("/api/evaluate", func(c *gin.Context) {
		address := c.Query("address")
		if address == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Address query parameter is required"})
			return
		}

		// Look up if this record was already captured locally
		cachedProperty, err := database.GetPropertyByAddress(address)
		if err != nil {
			log.Printf("DB Lookup error: %v", err)
		}

		// If found in cache, serve it immediately to protect rate limits!
		if cachedProperty != nil {
			c.JSON(http.StatusOK, gin.H{
				"source":   "local_sqlite_cache",
				"property": cachedProperty,
			})
			return
		}

		// Cache Miss -> Request new analytics live from RapidAPI
		stateCode := extractState(address)
		incomeBaseline := "100000"

		analytics, err := tax.FetchTaxAnalytics(stateCode, incomeBaseline, rapidApiKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to query tax analytics: %v", err)})
			return
		}

		grossSalary := analytics.GrossSalary
		if grossSalary == 0 {
			grossSalary = 100000.0
		}

		suggestedValue := grossSalary * 3.5
		futureValue5Yr := suggestedValue * 1.216
		taxRateStr := fmt.Sprintf("%.2f%%", analytics.EffectiveTaxRate)

		// Model payload structure into DB format
		// Inside your cmd/server/main.go route handler:
newProp := database.SavedProperty{
			UserID:               database.DefaultUserID, // Link property record to user 'alex'
			Address:              address,
			State:                analytics.State,
			AnnualTakeHome:      analytics.AnnualTakeHome,
			TotalTaxRate:        taxRateStr,
			SuggestedMaxMortgage: suggestedValue,
			EstimatedValue5Yr:    futureValue5Yr,
}

		// Save background data into our local SQLite instance async-ready
		if err := database.SaveProperty(newProp); err != nil {
			log.Printf("Failed to cache evaluated data in SQLite table: %v", err)
		}

		c.JSON(http.StatusOK, gin.H{
			"source":   "live_rapidapi_query",
			"property": newProp,
		})
	})

	// Route 2: Get a list of all historical house evaluations saved
	r.GET("/api/history", func(c *gin.Context) {
		historyList, err := database.GetAllSavedProperties()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to load historical data logs: %v", err)})
			return
		}
		c.JSON(http.StatusOK, historyList)
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to launch server: %v", err)
	}
}

func extractState(address string) string {
	cleaned := strings.ReplaceAll(address, ",", " ")
	tokens := strings.Fields(cleaned)

	for i := len(tokens) - 1; i >= 0; i-- {
		token := strings.ToUpper(tokens[i])
		if len(token) == 2 {
			return token
		}
	}
	return "TX"
}
