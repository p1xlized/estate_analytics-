package database

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB
var DefaultUserID int64

type SavedProperty struct {
	ID                   int     `json:"id"`
	UserID               int64   `json:"user_id"`
	Address              string  `json:"address"`
	State                string  `json:"state"`
	AnnualTakeHome       float64 `json:"annual_take_home"`
	TotalTaxRate         string  `json:"total_effective_tax_rate"`
	SuggestedMaxMortgage float64 `json:"suggested_max_mortgage"`
	EstimatedValue5Yr    float64 `json:"predicted_asset_value_5yr"`
}

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "./local_analytics.db")
	if err != nil {
		log.Fatalf("Fatal error initializing SQLite: %v", err)
	}

	// Compile external schema maps imported from schema.go
	_, err = DB.Exec(TableSchema)
	if err != nil {
		log.Fatalf("Fatal error running SQLite schema migration: %v", err)
	}

	// Seed or fetch the global system owner workspace row
	DefaultUserID, err = ensureDefaultUser("alex")
	if err != nil {
		log.Fatalf("Fatal error provisioning default application profile: %v", err)
	}
}

// ensureDefaultUser checks if a profile exists or seeds it, returning its primary key ID
func ensureDefaultUser(username string) (int64, error) {
	var id int64
	err := DB.QueryRow("SELECT id FROM users WHERE username = ?", username).Scan(&id)
	if err == sql.ErrNoRows {
		result, err := DB.Exec("INSERT INTO users (username) VALUES (?)", username)
		if err != nil {
			return 0, err
		}
		return result.LastInsertId()
	}
	return id, err
}

func SaveProperty(p SavedProperty) error {
	query := `
	INSERT INTO properties (user_id, address, state, annual_take_home, total_tax_rate, suggested_max_mortgage, estimated_value_5yr)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(address) DO UPDATE SET
		state=excluded.state,
		annual_take_home=excluded.annual_take_home,
		total_tax_rate=excluded.total_tax_rate,
		suggested_max_mortgage=excluded.suggested_max_mortgage,
		estimated_value_5yr=excluded.estimated_value_5yr;`

	_, err := DB.Exec(query, p.UserID, p.Address, p.State, p.AnnualTakeHome, p.TotalTaxRate, p.SuggestedMaxMortgage, p.EstimatedValue5Yr)
	return err
}

func GetPropertyByAddress(address string) (*SavedProperty, error) {
	query := `SELECT id, user_id, address, state, annual_take_home, total_tax_rate, suggested_max_mortgage, estimated_value_5yr FROM properties WHERE address = ?`
	row := DB.QueryRow(query, address)

	var p SavedProperty
	err := row.Scan(&p.ID, &p.UserID, &p.Address, &p.State, &p.AnnualTakeHome, &p.TotalTaxRate, &p.SuggestedMaxMortgage, &p.EstimatedValue5Yr)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &p, err
}

func GetAllSavedProperties() ([]SavedProperty, error) {
	query := `SELECT id, user_id, address, state, annual_take_home, total_tax_rate, suggested_max_mortgage, estimated_value_5yr FROM properties`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []SavedProperty
	for rows.Next() {
		var p SavedProperty
		if err := rows.Scan(&p.ID, &p.UserID, &p.Address, &p.State, &p.AnnualTakeHome, &p.TotalTaxRate, &p.SuggestedMaxMortgage, &p.EstimatedValue5Yr); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}
