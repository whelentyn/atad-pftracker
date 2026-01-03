package core

import (
	"fmt"
	"time"
)

func CalculateBudgetSpent(transactions []*Transaction, category string, startDate, endDate time.Time) float64 {
	var total float64

	for _, tx := range transactions {
		if tx.Category == category && tx.Amount < 0 {
			if (tx.Date.Equal(startDate) || tx.Date.After(startDate)) &&
				(tx.Date.Equal(endDate) || tx.Date.Before(endDate)) {
				total += -tx.Amount // Convert to positive for budget tracking
			}
		}
	}

	return total
}

func CheckBudgetAlert(budget *Budget) *BudgetAlert {
	if budget.Limit == 0 {
		return nil
	}

	percentageUsed := (budget.Spent / budget.Limit) * 100

	if budget.Spent > budget.Limit {
		return &BudgetAlert{
			Category:       budget.Category,
			Limit:          budget.Limit,
			Spent:          budget.Spent,
			PercentageUsed: percentageUsed,
			AlertLevel:     "exceeded",
			Message: fmt.Sprintf("Budget EXCEEDED for %s: spent $%.2f of $%.2f (%.1f%%)",
				budget.Category, budget.Spent, budget.Limit, percentageUsed),
		}
	}

	// Check if threshold is reached
	if percentageUsed >= budget.AlertThreshold {
		return &BudgetAlert{
			Category:       budget.Category,
			Limit:          budget.Limit,
			Spent:          budget.Spent,
			PercentageUsed: percentageUsed,
			AlertLevel:     "warning",
			Message: fmt.Sprintf("Budget WARNING for %s: spent $%.2f of $%.2f (%.1f%%)",
				budget.Category, budget.Spent, budget.Limit, percentageUsed),
		}
	}

	return nil
}

func GetBudgetStatus(budget *Budget) string {
	remaining := budget.Limit - budget.Spent
	percentageUsed := (budget.Spent / budget.Limit) * 100

	status := fmt.Sprintf("Category: %s\n", budget.Category)
	status += fmt.Sprintf("  Budget:    $%.2f\n", budget.Limit)
	status += fmt.Sprintf("  Spent:     $%.2f (%.1f%%)\n", budget.Spent, percentageUsed)
	status += fmt.Sprintf("  Remaining: $%.2f\n", remaining)
	status += fmt.Sprintf("  Period:    %s to %s\n",
		budget.PeriodStart.Format("2006-01-02"),
		budget.PeriodEnd.Format("2006-01-02"))
	status += fmt.Sprintf("  Alert at:  %.0f%%\n", budget.AlertThreshold)

	if budget.Spent > budget.Limit {
		status += "  Status:    🚨 EXCEEDED\n"
	} else if percentageUsed >= budget.AlertThreshold {
		status += "  Status:    ⚠️  WARNING\n"
	} else {
		status += "  Status:    ✓ On Track\n"
	}

	return status
}

func GetNextPeriod(currentStart, currentEnd time.Time) (time.Time, time.Time) {
	duration := currentEnd.Sub(currentStart)
	nextStart := currentEnd.AddDate(0, 0, 1)
	nextEnd := nextStart.Add(duration)
	return nextStart, nextEnd
}

func GetCurrentMonthPeriod() (time.Time, time.Time) {
	now := time.Now()
	currentYear, currentMonth, _ := now.Date()
	currentLocation := now.Location()

	firstOfMonth := time.Date(currentYear, currentMonth, 1, 0, 0, 0, 0, currentLocation)
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)

	return firstOfMonth, lastOfMonth
}
