package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "atad-pftracker",
	Short: "Personal finance tracker CLI",
	Long: `A CLI tool to track your personal finances.
You can import CSV or OFX transactions, manually add incomes and expenses, and view your transaction history.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(importCmd) // import CSV/OFX transactions
	rootCmd.AddCommand(addCmd)    // manually add income/expense

	rootCmd.PersistentFlags().String("db", "pftracker.db", "Path to SQLite database")
}
