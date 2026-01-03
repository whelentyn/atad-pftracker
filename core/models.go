package core

import "time"

// transaction = a single income or expense entry
type Transaction struct {
	ID          string
	Date        time.Time
	Description string
	Amount      float64
	Category    string
}

// budget = a budget for a category
type Budget struct {
	Category       string
	Limit          float64
	Spent          float64
	PeriodStart    time.Time
	PeriodEnd      time.Time
	AlertThreshold float64 // Percentage (0-100) at which to alert
}

// BudgetAlert = a budget warning
type BudgetAlert struct {
	Category       string
	Limit          float64
	Spent          float64
	PercentageUsed float64
	AlertLevel     string // "warning" or "exceeded"
	Message        string
}
