// root.go
package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "atad-pftracker",
	Short: "Personal finance tracker CLI",
	Long: `A CLI tool to track your personal finances.
You can import CSV or OFX transactions, manually add incomes and expenses, categorize transactions, set budgets, generate reports, and search/filter your transactions.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().String("db", "pftracker.db", "Path to SQLite database")

	addCmd.Flags().String("type", "", "Transaction type: income or expense")
	addCmd.Flags().String("date", "", "Transaction date YYYY-MM-DD")
	addCmd.Flags().Float64("amount", 0, "Transaction amount")
	addCmd.Flags().String("description", "", "Transaction description")
	addCmd.MarkFlagRequired("type")
	addCmd.MarkFlagRequired("date")
	addCmd.MarkFlagRequired("amount")
	addCmd.MarkFlagRequired("description")

	rootCmd.AddCommand(importCmd)     // import CSV/OFX transactions
	rootCmd.AddCommand(addCmd)        // manually add income/expense
	rootCmd.AddCommand(reportCmd)     // generate reports
	rootCmd.AddCommand(budgetCmd)     // set budgets / alerts
	rootCmd.AddCommand(searchCmd)     // search/filter transactions
	rootCmd.AddCommand(categorizeCmd) // categorize transactions
}
