package cmd

import (
	"fmt"
	"log"
	_ "strconv"
	"time"

	"github.com/spf13/cobra"
	"github.com/whelentyn/atad-pftracker/core"
	"github.com/whelentyn/atad-pftracker/data"
)

var budgetCmd = &cobra.Command{
	Use:   "budget",
	Short: "Manage budgets and get alerts",
	Long: `Set budgets for categories, view budget status, and receive alerts when spending exceeds thresholds.
	
Examples:
  atad-pftracker budget set --category Groceries --limit 500 --threshold 80
  atad-pftracker budget list
  atad-pftracker budget check
  atad-pftracker budget delete --category Groceries
  atad-pftracker budget update --category Groceries --limit 600`,
}

var budgetSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a budget for a category",
	Long: `Create or update a budget for a specific category with a spending limit and alert threshold.
	
Example:
  atad-pftracker budget set --category Groceries --limit 500 --threshold 80 --start 2025-01-01 --end 2025-01-31`,
	Run: func(cmd *cobra.Command, args []string) {
		category, _ := cmd.Flags().GetString("category")
		limit, _ := cmd.Flags().GetFloat64("limit")
		threshold, _ := cmd.Flags().GetFloat64("threshold")
		startStr, _ := cmd.Flags().GetString("start")
		endStr, _ := cmd.Flags().GetString("end")

		if category == "" || limit <= 0 {
			log.Fatal("Category and limit (greater than 0) are required")
		}

		if threshold == 0 {
			threshold = 80.0
		}

		var periodStart, periodEnd time.Time
		if startStr != "" && endStr != "" {
			var err error
			periodStart, err = time.Parse("2006-01-02", startStr)
			if err != nil {
				log.Fatal("Invalid start date format. Use YYYY-MM-DD")
			}
			periodEnd, err = time.Parse("2006-01-02", endStr)
			if err != nil {
				log.Fatal("Invalid end date format. Use YYYY-MM-DD")
			}
		} else {
			periodStart, periodEnd = core.GetCurrentMonthPeriod()
		}

		transactions, err := data.GetAllTransactions()
		if err != nil {
			log.Fatal("Failed to get transactions:", err)
		}

		spent := core.CalculateBudgetSpent(transactions, category, periodStart, periodEnd)

		budget := &core.Budget{
			Category:       category,
			Limit:          limit,
			Spent:          spent,
			PeriodStart:    periodStart,
			PeriodEnd:      periodEnd,
			AlertThreshold: threshold,
		}

		err = data.SaveBudget(budget)
		if err != nil {
			log.Fatal("Failed to save budget:", err)
		}

		fmt.Printf("✓ Budget set for %s: $%.2f\n", category, limit)
		fmt.Printf("  Period: %s to %s\n", periodStart.Format("2006-01-02"), periodEnd.Format("2006-01-02"))
		fmt.Printf("  Alert threshold: %.0f%%\n", threshold)
		fmt.Printf("  Current spending: $%.2f (%.1f%%)\n", spent, (spent/limit)*100)

		// Check for immediate alerts
		if alert := core.CheckBudgetAlert(budget); alert != nil {
			fmt.Printf("\n%s %s\n", getAlertIcon(alert.AlertLevel), alert.Message)
		}
	},
}

// budgetListCmd lists all budgets
var budgetListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all budgets",
	Long:  `Display all configured budgets with their current status.`,
	Run: func(cmd *cobra.Command, args []string) {
		budgets, err := data.GetAllBudgets()
		if err != nil {
			log.Fatal("Failed to get budgets:", err)
		}

		if len(budgets) == 0 {
			fmt.Println("No budgets configured yet. Use 'budget set' to create one.")
			return
		}

		fmt.Println("=== Budget Overview ===\n")

		for _, budget := range budgets {
			fmt.Println(core.GetBudgetStatus(budget))
		}
	},
}

// budgetCheckCmd checks all budgets for alerts
var budgetCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Check all budgets for alerts",
	Long:  `Scan all budgets and display any warnings or exceeded alerts.`,
	Run: func(cmd *cobra.Command, args []string) {
		budgets, err := data.GetAllBudgets()
		if err != nil {
			log.Fatal("Failed to get budgets:", err)
		}

		if len(budgets) == 0 {
			fmt.Println("No budgets configured yet. Use 'budget set' to create one.")
			return
		}

		// Recalculate spending for all budgets
		transactions, err := data.GetAllTransactions()
		if err != nil {
			log.Fatal("Failed to get transactions:", err)
		}

		hasAlerts := false

		fmt.Println("=== Budget Alert Check ===\n")

		for _, budget := range budgets {
			// Recalculate spent amount
			spent := core.CalculateBudgetSpent(transactions, budget.Category, budget.PeriodStart, budget.PeriodEnd)
			budget.Spent = spent

			// Update in database
			data.UpdateBudgetSpent(budget.Category, spent)

			// Check for alerts
			if alert := core.CheckBudgetAlert(budget); alert != nil {
				fmt.Printf("%s %s\n\n", getAlertIcon(alert.AlertLevel), alert.Message)
				hasAlerts = true
			}
		}

		if !hasAlerts {
			fmt.Println("✓ All budgets are on track. No alerts.")
		}
	},
}

// budgetDeleteCmd deletes a budget
var budgetDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a budget",
	Long:  `Remove a budget for a specific category.`,
	Run: func(cmd *cobra.Command, args []string) {
		category, _ := cmd.Flags().GetString("category")

		if category == "" {
			log.Fatal("Category is required")
		}

		err := data.DeleteBudget(category)
		if err != nil {
			log.Fatal("Failed to delete budget:", err)
		}

		fmt.Printf("✓ Budget deleted for category: %s\n", category)
	},
}

// budgetUpdateCmd updates an existing budget
var budgetUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing budget",
	Long: `Update the limit or alert threshold for an existing budget.
	
Example:
  atad-pftracker budget update --category Groceries --limit 600 --threshold 85`,
	Run: func(cmd *cobra.Command, args []string) {
		category, _ := cmd.Flags().GetString("category")
		limit, _ := cmd.Flags().GetFloat64("limit")
		threshold, _ := cmd.Flags().GetFloat64("threshold")

		if category == "" {
			log.Fatal("Category is required")
		}

		// Get existing budget
		budget, err := data.GetBudget(category)
		if err != nil {
			log.Fatal("Budget not found:", err)
		}

		// Update fields if provided
		if limit > 0 {
			budget.Limit = limit
		}
		if threshold > 0 {
			budget.AlertThreshold = threshold
		}

		err = data.SaveBudget(budget)
		if err != nil {
			log.Fatal("Failed to update budget:", err)
		}

		fmt.Printf("✓ Budget updated for %s\n", category)
		fmt.Println(core.GetBudgetStatus(budget))

		// Check for alerts
		if alert := core.CheckBudgetAlert(budget); alert != nil {
			fmt.Printf("\n%s %s\n", getAlertIcon(alert.AlertLevel), alert.Message)
		}
	},
}

// budgetResetCmd resets a budget period
var budgetResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset budget period",
	Long:  `Reset the spending for a budget and optionally set a new period.`,
	Run: func(cmd *cobra.Command, args []string) {
		category, _ := cmd.Flags().GetString("category")

		if category == "" {
			log.Fatal("Category is required")
		}

		budget, err := data.GetBudget(category)
		if err != nil {
			log.Fatal("Budget not found:", err)
		}

		// Calculate next period
		newStart, newEnd := core.GetNextPeriod(budget.PeriodStart, budget.PeriodEnd)

		err = data.ResetBudgetPeriod(category, newStart, newEnd)
		if err != nil {
			log.Fatal("Failed to reset budget:", err)
		}

		fmt.Printf("✓ Budget reset for %s\n", category)
		fmt.Printf("  New period: %s to %s\n", newStart.Format("2006-01-02"), newEnd.Format("2006-01-02"))
		fmt.Printf("  Spending reset to $0.00\n")
	},
}

func getAlertIcon(level string) string {
	if level == "exceeded" {
		return "🚨"
	}
	return "⚠️"
}

func init() {
	rootCmd.AddCommand(budgetCmd)

	// Add subcommands
	budgetCmd.AddCommand(budgetSetCmd)
	budgetCmd.AddCommand(budgetListCmd)
	budgetCmd.AddCommand(budgetCheckCmd)
	budgetCmd.AddCommand(budgetDeleteCmd)
	budgetCmd.AddCommand(budgetUpdateCmd)
	budgetCmd.AddCommand(budgetResetCmd)

	// Flags for set command
	budgetSetCmd.Flags().String("category", "", "Category name (required)")
	budgetSetCmd.Flags().Float64("limit", 0, "Budget limit amount (required)")
	budgetSetCmd.Flags().Float64("threshold", 80.0, "Alert threshold percentage (default: 80)")
	budgetSetCmd.Flags().String("start", "", "Period start date YYYY-MM-DD (default: current month)")
	budgetSetCmd.Flags().String("end", "", "Period end date YYYY-MM-DD (default: current month)")
	budgetSetCmd.MarkFlagRequired("category")
	budgetSetCmd.MarkFlagRequired("limit")

	// Flags for delete command
	budgetDeleteCmd.Flags().String("category", "", "Category name (required)")
	budgetDeleteCmd.MarkFlagRequired("category")

	// Flags for update command
	budgetUpdateCmd.Flags().String("category", "", "Category name (required)")
	budgetUpdateCmd.Flags().Float64("limit", 0, "New budget limit amount")
	budgetUpdateCmd.Flags().Float64("threshold", 0, "New alert threshold percentage")
	budgetUpdateCmd.MarkFlagRequired("category")

	// Flags for reset command
	budgetResetCmd.Flags().String("category", "", "Category name (required)")
	budgetResetCmd.MarkFlagRequired("category")
}
