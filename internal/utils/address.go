package utils

import (
	"net/url"
	"strings"
)

// AddressComponents holds parsed elements of a cleaned address string
type AddressComponents struct {
	CleanedAddress    string // e.g., "5500 Grand ave, Des Moines, IA" (Good for DB storage)
	UrlEncodedAddress string // e.g., "5500+Grand+ave%2C+Des+Moines%2C+IA" (Good for web requests)
	StateCode         string // e.g., "IA"
}

// PrepareAddress formats the text, generates a URL-safe string variant, and extracts the state code
func PrepareAddress(address string) AddressComponents {
	// 1. Clean extra spaces and trim basic wrapping inputs
	trimmed := strings.TrimSpace(address)

	// 2. Extract the state code (looking for the last 2-letter token)
	cleanedTokens := strings.ReplaceAll(trimmed, ",", " ")
	tokens := strings.Fields(cleanedTokens)
	state := "TX" // Default fallback

	for i := len(tokens) - 1; i >= 0; i-- {
		token := strings.ToUpper(tokens[i])
		if len(token) == 2 {
			state = token
			break
		}
	}

	// 3. Programmatically generate the web URL-safe variation query string
	// This safely handles spaces turning into '+' and special punctuation encoding
	encodedAddress := url.QueryEscape(trimmed)

	return AddressComponents{
		CleanedAddress:    trimmed,
		UrlEncodedAddress: encodedAddress,
		StateCode:         state,
	}
}
 