package data

import (
	"github.com/whelentyn/atad-pftracker/core"
)

func SaveTransaction(t *core.Transaction) error {
	if t.Category == "" || t.Category == "Other" {
		t.Category = core.CategorizeTransaction(t)
	}

	query := `INSERT INTO transactions (date, description, amount, category) VALUES (?, ?, ?, ?)`
	_, err := DB.Exec(query, t.Date.Format("2006-01-02"), t.Description, t.Amount, t.Category)
	return err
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
