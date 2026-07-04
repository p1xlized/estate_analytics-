package routes

import (
	"fmt"
	"net/http"
	"real_estate_calculator/internal/database"
	"real_estate_calculator/internal/tax"
	"strings"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, rapidApiKey string) {
	r.GET("/api/evaluate", func(c *gin.Context) {
		handleEvaluate(c, rapidApiKey)
	})
	r.GET("/api/history", handleHistory)
}

func handleEvaluate(c *gin.Context, rapidApiKey string) {
	address := c.Query("address")
	if address == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Address is required"})
		return
	}

	cached, _ := database.GetPropertyByAddress(address)
	if cached != nil {
		c.JSON(http.StatusOK, gin.H{"source": "local_sqlite_cache", "property": cached})
		return
	}

	analytics, err := tax.FetchTaxAnalytics(extractState(address), "100000", rapidApiKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	gs := analytics.GrossSalary
	if gs == 0 { gs = 100000 }

	newProp := database.SavedProperty{
		UserID:               database.DefaultUserID,
		Address:              address,
		State:                analytics.State,
		AnnualTakeHome:       analytics.AnnualTakeHome,
		TotalTaxRate:         fmt.Sprintf("%.2f%%", analytics.EffectiveTaxRate),
		SuggestedMaxMortgage: gs * 3.5,
		EstimatedValue5Yr:    (gs * 3.5) * 1.216,
	}

	database.SaveProperty(newProp)
	c.JSON(http.StatusOK, gin.H{"source": "live_rapidapi_query", "property": newProp})
}

func handleHistory(c *gin.Context) {
	list, err := database.GetAllSavedProperties()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func extractState(address string) string {
	tokens := strings.Fields(strings.ReplaceAll(address, ",", " "))
	for i := len(tokens) - 1; i >= 0; i-- {
		t := strings.ToUpper(tokens[i])
		if len(t) == 2 { return t }
	}
	return "TX"
}
