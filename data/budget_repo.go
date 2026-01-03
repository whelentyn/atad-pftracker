package data

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/whelentyn/atad-pftracker/core"
)

func SaveBudget(budget *core.Budget) error {
	query := `INSERT INTO budgets (category, amount_limit, spent, period_start, period_end, alert_threshold)
	          VALUES (?, ?, ?, ?, ?, ?)
	          ON CONFLICT(category) DO UPDATE SET
	          amount_limit = excluded.amount_limit,
	          alert_threshold = excluded.alert_threshold`

	_, err := DB.Exec(query, budget.Category, budget.Limit, budget.Spent,
		budget.PeriodStart.Format("2006-01-02"),
		budget.PeriodEnd.Format("2006-01-02"),
		budget.AlertThreshold)
	return err
}

func GetBudget(category string) (*core.Budget, error) {
	query := `SELECT category, amount_limit, spent, period_start, period_end, alert_threshold 
	          FROM budgets WHERE category = ?`

	budget := &core.Budget{}
	var periodStart, periodEnd string

	err := DB.QueryRow(query, category).Scan(
		&budget.Category,
		&budget.Limit,
		&budget.Spent,
		&periodStart,
		&periodEnd,
		&budget.AlertThreshold,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("budget not found for category: %s", category)
	}
	if err != nil {
		return nil, err
	}

	budget.PeriodStart, _ = time.Parse("2006-01-02", periodStart)
	budget.PeriodEnd, _ = time.Parse("2006-01-02", periodEnd)

	return budget, nil
}

func GetAllBudgets() ([]*core.Budget, error) {
	query := `SELECT category, amount_limit, spent, period_start, period_end, alert_threshold FROM budgets`

	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var budgets []*core.Budget
	for rows.Next() {
		budget := &core.Budget{}
		var periodStart, periodEnd string

		err := rows.Scan(
			&budget.Category,
			&budget.Limit,
			&budget.Spent,
			&periodStart,
			&periodEnd,
			&budget.AlertThreshold,
		)
		if err != nil {
			return nil, err
		}

		budget.PeriodStart, _ = time.Parse("2006-01-02", periodStart)
		budget.PeriodEnd, _ = time.Parse("2006-01-02", periodEnd)

		budgets = append(budgets, budget)
	}

	return budgets, nil
}

func UpdateBudgetSpent(category string, spent float64) error {
	query := `UPDATE budgets SET spent = ? WHERE category = ?`
	_, err := DB.Exec(query, spent, category)
	return err
}

func DeleteBudget(category string) error {
	query := `DELETE FROM budgets WHERE category = ?`
	result, err := DB.Exec(query, category)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("budget not found for category: %s", category)
	}

	return nil
}

func ResetBudgetPeriod(category string, newStart, newEnd time.Time) error {
	query := `UPDATE budgets SET spent = 0, period_start = ?, period_end = ? WHERE category = ?`
	_, err := DB.Exec(query, newStart.Format("2006-01-02"), newEnd.Format("2006-01-02"), category)
	return err
}
