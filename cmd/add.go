// add.go
package cmd

import (
	"fmt"
	"log"
	"time"

	"github.com/spf13/cobra"
	"github.com/whelentyn/atad-pftracker/core"
	"github.com/whelentyn/atad-pftracker/data"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a manual income or expense",
	Run: func(cmd *cobra.Command, args []string) {
		typ, _ := cmd.Flags().GetString("type")
		dateStr, _ := cmd.Flags().GetString("date")
		amount, _ := cmd.Flags().GetFloat64("amount")
		desc, _ := cmd.Flags().GetString("description")

		if typ != "income" && typ != "expense" {
			fmt.Println("Type must be 'income' or 'expense'")
			return
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			fmt.Println("Invalid date format")
			return
		}

		if typ == "expense" && amount > 0 {
			amount = -amount
		}

		t := core.Transaction{
			Date:        date,
			Amount:      amount,
			Description: desc,
		}

		t.Category = core.CategorizeTransaction(&t)

		result, err := data.DB.Exec(
			"INSERT INTO transactions(date, description, amount, category) VALUES(?, ?, ?, ?)",
			t.Date.Format("2006-01-02"),
			t.Description,
			t.Amount,
			t.Category,
		)
		if err != nil {
			log.Fatalf("Database error: %v", err)
		}

		id, _ := result.LastInsertId()
		t.ID = fmt.Sprintf("%d", id)

		fmt.Printf("Transaction added: %v\n", t)
	},
}
