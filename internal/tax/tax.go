package tax

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const RapidApiHost = "us-real-estate-finance-analytics-api.p.rapidapi.com"

// TaxAnalyticsResponse captures the raw data flat payload from the platform endpoint
type TaxAnalyticsResponse struct {
	GrossSalary      float64 `json:"gross_salary"`
	State            string  `json:"state"`
	FilingStatus     string  `json:"filing_status"`
	FederalTax       float64 `json:"federal_tax"`
	StateTax         float64 `json:"state_tax"`
	TotalDeductions  float64 `json:"total_deductions"`
	AnnualTakeHome   float64 `json:"annual_take_home"`
	MonthlyTakeHome  float64 `json:"monthly_take_home"`
	EffectiveTaxRate float64 `json:"effective_tax_rate"`
}

// FetchTaxAnalytics connects to the US Real Estate Finance Analytics API targeting /api/v1/take-home
func FetchTaxAnalytics(state string, income string, rapidApiKey string) (*TaxAnalyticsResponse, error) {
	apiURL := fmt.Sprintf("https://%s/api/v1/take-home?state=%s&filing_status=single&pay_frequency=annual&salary=%s",
		RapidApiHost, state, income)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-rapidapi-host", RapidApiHost)
	req.Header.Set("x-rapidapi-key", rapidApiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad response from RapidAPI server: %s", resp.Status)
	}

	var result TaxAnalyticsResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, err
	}

	if result.State == "" {
		result.State = state
	}

	return &result, nil
}
