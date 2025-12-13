package cmd

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/whelentyn/atad-pftracker/core"
	"github.com/whelentyn/atad-pftracker/data"
	"github.com/whelentyn/atad-pftracker/parsers"
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import transactions from CSV or OFX file",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println("Please provide a file path")
			return
		}

		filePath := args[0]
		ext := strings.ToLower(filepath.Ext(filePath))

		var transactions []core.Transaction
		var err error

		switch ext {
		case ".csv":
			transactions, err = parsers.ImportCSV(filePath)
			if err != nil {
				log.Fatalf("Failed to import CSV: %v", err)
			}
		case ".ofx":
			transactions, err = parsers.ImportOFX(filePath)
			if err != nil {
				log.Fatalf("Failed to import OFX: %v", err)
			}
		default:
			fmt.Printf("Unsupported file type: %s\n", ext)
			return
		}

		for _, t := range transactions {
			t.Category = core.CategorizeTransaction(&t)

			_, err := data.DB.Exec(
				"INSERT OR IGNORE INTO transactions(date, description, amount, category) VALUES(?, ?, ?, ?)",
				t.Date.Format("2006-01-02"), t.Description, t.Amount, t.Category,
			)
			if err != nil {
				log.Fatalf("Failed to insert transaction: %v", err)
			}
		}

		fmt.Printf("Imported %d transactions successfully!\n", len(transactions))
		for _, t := range transactions {
			t.Category = core.CategorizeTransaction(&t)

			fmt.Printf("ID: %s | Date: %s | Amount: %.2f | Desc: %s | Category: %s\n",
				t.ID, t.Date.Format("2006-01-02"), t.Amount, t.Description, t.Category)
		}

	},
}

func init() {
	rootCmd.AddCommand(importCmd)
}
