package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/whelentyn/atad-pftracker/core"
	"github.com/whelentyn/atad-pftracker/data"
	"github.com/whelentyn/atad-pftracker/parsers"
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import transactions from CSV file",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println("Please provide a CSV file path")
			return
		}
		filePath := args[0]

		transactions, err := parsers.ImportCSV(filePath)
		if err != nil {
			log.Fatal(err)
		}

		// Categorize and store transactions
		for _, t := range transactions {
			t.Category = core.CategorizeTransaction(&t)

			_, err := data.DB.Exec(
				"INSERT INTO transactions(date, description, amount, category) VALUES(?, ?, ?, ?)",
				t.Date.Format("2006-01-02"), t.Description, t.Amount, t.Category,
			)
			if err != nil {
				log.Fatal(err)
			}
		}

		fmt.Printf("Imported %d transactions successfully!\n", len(transactions))
	},
}

func init() {
	rootCmd.AddCommand(importCmd)
}
