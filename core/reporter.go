package core

import (
	"fmt"
	"sort"
	"time"
)

type CategorySummary struct {
	Category string
	Total    float64
	Count    int
}

type MonthlyReport struct {
	Month             string
	TotalIncome       float64
	TotalExpenses     float64
	NetSavings        float64
	CategoryBreakdown []CategorySummary
	TransactionCount  int
}

func PrintTransactions(transactions []Transaction) {
	fmt.Println("Date       | Description       | Amount | Category")
	fmt.Println("--------------------------------------------------")
	for _, t := range transactions {
		fmt.Printf("%s | %-16s | %7.2f | %s\n", t.Date.Format("2006-01-02"), t.Description, t.Amount, t.Category)
	}
}

func GenerateMonthlyReport(transactions []Transaction, year int, month time.Month) MonthlyReport {
	report := MonthlyReport{
		Month:             fmt.Sprintf("%s %d", month.String(), year),
		CategoryBreakdown: make([]CategorySummary, 0),
	}

	categoryTotals := make(map[string]*CategorySummary)

	for _, t := range transactions {
		if t.Date.Year() != year || t.Date.Month() != month {
			continue
		}

		report.TransactionCount++

		if t.Amount > 0 {
			report.TotalIncome += t.Amount
		} else {
			report.TotalExpenses += -t.Amount
		}

		if summary, exists := categoryTotals[t.Category]; exists {
			summary.Total += t.Amount
			summary.Count++
		} else {
			categoryTotals[t.Category] = &CategorySummary{
				Category: t.Category,
				Total:    t.Amount,
				Count:    1,
			}
		}
	}

	report.NetSavings = report.TotalIncome - report.TotalExpenses

	for _, summary := range categoryTotals {
		report.CategoryBreakdown = append(report.CategoryBreakdown, *summary)
	}
	sort.Slice(report.CategoryBreakdown, func(i, j int) bool {
		return report.CategoryBreakdown[i].Total < report.CategoryBreakdown[j].Total
	})

	return report
}

func PrintMonthlyReport(report MonthlyReport) {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Printf("║ Monthly Report: %-40s ║\n", report.Month)
	fmt.Println("╠════════════════════════════════════════════════════════════╣")
	fmt.Printf("║ Total Income:        %10.2f                          ║\n", report.TotalIncome)
	fmt.Printf("║ Total Expenses:      %10.2f                          ║\n", report.TotalExpenses)
	fmt.Printf("║ Net Savings:         %10.2f                          ║\n", report.NetSavings)
	fmt.Printf("║ Transaction Count:   %10d                          ║\n", report.TransactionCount)
	fmt.Println("╠════════════════════════════════════════════════════════════╣")
	fmt.Println("║ Category Breakdown:                                        ║")
	fmt.Println("╠════════════════════════════════════════════════════════════╣")

	if len(report.CategoryBreakdown) == 0 {
		fmt.Println("║ No transactions found for this period                     ║")
	} else {
		fmt.Println("║ Category              │ Amount      │ Count │ Percentage ║")
		fmt.Println("╟───────────────────────┼─────────────┼───────┼────────────╢")

		for _, cat := range report.CategoryBreakdown {
			var percentage float64
			if cat.Total < 0 {
				percentage = (-cat.Total / report.TotalExpenses) * 100
			} else {
				percentage = (cat.Total / report.TotalIncome) * 100
			}

			fmt.Printf("║ %-21s │ %11.2f │ %5d │ %9.1f%% ║\n",
				cat.Category, cat.Total, cat.Count, percentage)
		}
	}

	fmt.Println("╚════════════════════════════════════════════════════════════╝")
}

func GenerateCategoryBreakdown(transactions []Transaction) []CategorySummary {
	categoryTotals := make(map[string]*CategorySummary)

	for _, t := range transactions {
		if summary, exists := categoryTotals[t.Category]; exists {
			summary.Total += t.Amount
			summary.Count++
		} else {
			categoryTotals[t.Category] = &CategorySummary{
				Category: t.Category,
				Total:    t.Amount,
				Count:    1,
			}
		}
	}

	summaries := make([]CategorySummary, 0, len(categoryTotals))
	for _, summary := range categoryTotals {
		summaries = append(summaries, *summary)
	}
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Total < summaries[j].Total
	})

	return summaries
}

func PrintCategoryBreakdown(summaries []CategorySummary) {
	fmt.Println("╔══════════════════════════════════════════════════════╗")
	fmt.Println("║ Category Breakdown                                   ║")
	fmt.Println("╠══════════════════════════════════════════════════════╣")
	fmt.Println("║ Category              │ Amount      │ Count          ║")
	fmt.Println("╟───────────────────────┼─────────────┼────────────────╢")

	totalExpenses := 0.0
	totalIncome := 0.0

	for _, sum := range summaries {
		if sum.Total < 0 {
			totalExpenses += -sum.Total
		} else {
			totalIncome += sum.Total
		}
	}

	for _, sum := range summaries {
		var percentage float64
		if sum.Total < 0 {
			percentage = (-sum.Total / totalExpenses) * 100
		} else {
			percentage = (sum.Total / totalIncome) * 100
		}

		fmt.Printf("║ %-21s │ %11.2f │ %5d (%5.1f%%) ║\n",
			sum.Category, sum.Total, sum.Count, percentage)
	}

	fmt.Println("╠══════════════════════════════════════════════════════╣")
	fmt.Printf("║ Total Income:         │ %11.2f │                ║\n", totalIncome)
	fmt.Printf("║ Total Expenses:       │ %11.2f │                ║\n", totalExpenses)
	fmt.Printf("║ Net Savings:          │ %11.2f │                ║\n", totalIncome-totalExpenses)
	fmt.Println("╚══════════════════════════════════════════════════════╝")
}
