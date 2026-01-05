package cmd

import (
	"log"
	"time"

	"github.com/spf13/cobra"
	"github.com/whelentyn/atad-pftracker/core"
	"github.com/whelentyn/atad-pftracker/data"
)

var (
	reportMonth    int
	reportYear     int
	categoryReport bool
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate financial reports",
	Long: `Generate various financial reports including:
- Monthly spending reports
- Category breakdown
- Income and expense summaries

Examples:
  pftracker report --month 12 --year 2024
  pftracker report --category
  pftracker report`,
	Run: func(cmd *cobra.Command, args []string) {
		data.InitDB()

		if categoryReport {
			generateCategoryReport()
		} else if reportMonth > 0 && reportYear > 0 {
			generateMonthlyReport(reportYear, time.Month(reportMonth))
		} else {
			now := time.Now()
			generateMonthlyReport(now.Year(), now.Month())
		}
	},
}

func generateMonthlyReport(year int, month time.Month) {
	transactions, err := data.GetTransactionsByMonth(year, month)
	if err != nil {
		log.Fatal("Error fetching transactions:", err)
	}

	txSlice := make([]core.Transaction, len(transactions))
	for i, t := range transactions {
		txSlice[i] = *t
	}

	report := core.GenerateMonthlyReport(txSlice, year, month)
	core.PrintMonthlyReport(report)
}

func generateCategoryReport() {
	transactions, err := data.GetAllTransactions()
	if err != nil {
		log.Fatal("Error fetching transactions:", err)
	}

	txSlice := make([]core.Transaction, len(transactions))
	for i, t := range transactions {
		txSlice[i] = *t
	}

	summaries := core.GenerateCategoryBreakdown(txSlice)
	core.PrintCategoryBreakdown(summaries)
}

func init() {
	rootCmd.AddCommand(reportCmd)

	reportCmd.Flags().IntVarP(&reportMonth, "month", "m", 0, "Month for the report (1-12)")
	reportCmd.Flags().IntVarP(&reportYear, "year", "y", 0, "Year for the report")

	reportCmd.Flags().BoolVarP(&categoryReport, "category", "c", false, "Generate category breakdown report")
}
