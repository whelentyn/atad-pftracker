package data

import (
	_ "fmt"
	_ "strings"
	"time"

	"github.com/whelentyn/atad-pftracker/core"
)

func SaveTransaction(t *core.Transaction) error {
	if t.Category == "" || t.Category == "Other" {
		t.Category = core.CategorizeTransaction(t)
	}

	query := `INSERT INTO transactions (date, description, amount, category) VALUES (?, ?, ?, ?)`
	_, err := DB.Exec(query, t.Date.Format("2006-01-02"), t.Description, t.Amount, t.Category)

	if err != nil {
		return err
	}

	if t.Amount < 0 {
		budget, err := GetBudget(t.Category)
		if err == nil {
			if (t.Date.Equal(budget.PeriodStart) || t.Date.After(budget.PeriodStart)) &&
				(t.Date.Equal(budget.PeriodEnd) || t.Date.Before(budget.PeriodEnd)) {
				budget.Spent += -t.Amount
				UpdateBudgetSpent(t.Category, budget.Spent)
			}
		}
	}

	return nil
}

func GetAllTransactions() ([]*core.Transaction, error) {
	query := `SELECT id, date, description, amount, category FROM transactions`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*core.Transaction
	for rows.Next() {
		t := &core.Transaction{}
		var dateStr string
		err := rows.Scan(&t.ID, &dateStr, &t.Description, &t.Amount, &t.Category)
		if err != nil {
			return nil, err
		}
		parsedDate, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			t.Date = parsedDate
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func GetUncategorizedTransactions() ([]*core.Transaction, error) {
	query := `SELECT id, date, description, amount, category FROM transactions WHERE category = 'Other' OR category = ''`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*core.Transaction
	for rows.Next() {
		t := &core.Transaction{}
		var dateStr string
		err := rows.Scan(&t.ID, &dateStr, &t.Description, &t.Amount, &t.Category)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func UpdateTransactionCategory(id, category string) error {
	query := `UPDATE transactions SET category = ? WHERE id = ?`
	_, err := DB.Exec(query, category, id)
	return err
}

func AutoCategorizeTransactions() (int, error) {
	transactions, err := GetUncategorizedTransactions()
	if err != nil {
		return 0, err
	}

	categorized := 0
	for _, tx := range transactions {
		newCategory := core.CategorizeTransaction(tx)
		if newCategory != "Other" {
			err := UpdateTransactionCategory(tx.ID, newCategory)
			if err == nil {
				categorized++
			}
		}
	}

	return categorized, nil
}

func SearchTransactionsByDescription(keyword string) ([]*core.Transaction, error) {
	query := `SELECT id, date, description, amount, category FROM transactions WHERE LOWER(description) LIKE LOWER(?)`
	rows, err := DB.Query(query, "%"+keyword+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTransactions(rows)
}

func FilterTransactionsByCategory(category string) ([]*core.Transaction, error) {
	query := `SELECT id, date, description, amount, category FROM transactions WHERE category = ?`
	rows, err := DB.Query(query, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTransactions(rows)
}

func FilterTransactionsByDateRange(startDate, endDate time.Time) ([]*core.Transaction, error) {
	query := `SELECT id, date, description, amount, category FROM transactions WHERE date >= ? AND date <= ?`
	rows, err := DB.Query(query, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTransactions(rows)
}

func FilterTransactionsByAmountRange(minAmount, maxAmount float64) ([]*core.Transaction, error) {
	query := `SELECT id, date, description, amount, category FROM transactions WHERE amount >= ? AND amount <= ?`
	rows, err := DB.Query(query, minAmount, maxAmount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTransactions(rows)
}

func GetTransactionsByMonth(year int, month time.Month) ([]*core.Transaction, error) {
	startDate := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, -1)
	return FilterTransactionsByDateRange(startDate, endDate)
}

type SearchCriteria struct {
	Description string
	Category    string
	MinAmount   *float64
	MaxAmount   *float64
	StartDate   *time.Time
	EndDate     *time.Time
}

func AdvancedSearch(criteria SearchCriteria) ([]*core.Transaction, error) {
	query := `SELECT id, date, description, amount, category FROM transactions WHERE 1=1`
	args := make([]interface{}, 0)

	if criteria.Description != "" {
		query += ` AND LOWER(description) LIKE LOWER(?)`
		args = append(args, "%"+criteria.Description+"%")
	}

	if criteria.Category != "" {
		query += ` AND category = ?`
		args = append(args, criteria.Category)
	}

	if criteria.MinAmount != nil {
		query += ` AND amount >= ?`
		args = append(args, *criteria.MinAmount)
	}

	if criteria.MaxAmount != nil {
		query += ` AND amount <= ?`
		args = append(args, *criteria.MaxAmount)
	}

	if criteria.StartDate != nil {
		query += ` AND date >= ?`
		args = append(args, criteria.StartDate.Format("2006-01-02"))
	}

	if criteria.EndDate != nil {
		query += ` AND date <= ?`
		args = append(args, criteria.EndDate.Format("2006-01-02"))
	}

	query += ` ORDER BY date DESC`

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTransactions(rows)
}

func scanTransactions(rows interface {
	Next() bool
	Scan(dest ...interface{}) error
}) ([]*core.Transaction, error) {
	var transactions []*core.Transaction
	for rows.Next() {
		t := &core.Transaction{}
		var dateStr string
		err := rows.Scan(&t.ID, &dateStr, &t.Description, &t.Amount, &t.Category)
		if err != nil {
			return nil, err
		}
		parsedDate, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			t.Date = parsedDate
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

func GetAllCategories() ([]string, error) {
	query := `SELECT DISTINCT category FROM transactions ORDER BY category`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}
