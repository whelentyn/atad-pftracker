package data

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// InitDB initializes the SQLite database and tables
func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "atad-pftracker.db")
	if err != nil {
		log.Fatal(err)
	}

	// Create transactions table
	createTransactions := `
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT,
		description TEXT,
		amount REAL,
		category TEXT
	);
	`
	_, err = DB.Exec(createTransactions)
	if err != nil {
		log.Fatal("Failed to create transactions table:", err)
	}

	// Create budgets table
	createBudgets := `
	CREATE TABLE IF NOT EXISTS budgets (
		category TEXT PRIMARY KEY,
		amount_limit REAL,
		spent REAL DEFAULT 0,
		period_start TEXT,
		period_end TEXT,
		alert_threshold REAL DEFAULT 80.0
	);
	`
	_, err = DB.Exec(createBudgets)
	if err != nil {
		log.Fatal("Failed to create budgets table:", err)
	}

	log.Println("Database initialized successfully")
}
