package data

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "finance.db")
	if err != nil {
		log.Fatal(err)
	}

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
		log.Fatal(err)
	}

	createBudgets := `
	CREATE TABLE IF NOT EXISTS budgets (
		category TEXT PRIMARY KEY,
		limit REAL,
		spent REAL
	);
	`
	_, err = DB.Exec(createBudgets)
	if err != nil {
		log.Fatal(err)
	}
}
