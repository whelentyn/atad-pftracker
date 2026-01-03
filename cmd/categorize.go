package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/whelentyn/atad-pftracker/core"
	"github.com/whelentyn/atad-pftracker/data"
)

var categorizeCmd = &cobra.Command{
	Use:   "categorize",
	Short: "Automatically categorize transactions",
	Long:  `Automatically assigns categories to transactions based on their descriptions.`,
}

var categorizeAutoCmd = &cobra.Command{
	Use:   "auto",
	Short: "Auto-categorize all uncategorized transactions",
	Run: func(cmd *cobra.Command, args []string) {
		data.InitDB()

		count, err := data.AutoCategorizeTransactions()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Printf("Successfully categorized %d transactions\n", count)
	},
}

var categorizeRulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Show all categorization rules",
	Run: func(cmd *cobra.Command, args []string) {
		c := core.NewCategorizer()
		rules := c.GetRules()

		fmt.Println("Categorization Rules:")
		fmt.Println("---------------------")

		currentCategory := ""
		for _, rule := range rules {
			if rule.Category != currentCategory {
				fmt.Printf("\n%s:\n", rule.Category)
				currentCategory = rule.Category
			}
			fmt.Printf("  - %s\n", rule.Pattern)
		}
	},
}

var categorizeTestCmd = &cobra.Command{
	Use:   "test [description]",
	Short: "Test what category a description would get",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		description := args[0]

		t := &core.Transaction{
			Description: description,
		}

		category := core.CategorizeTransaction(t)
		fmt.Printf("Description: %s\n", description)
		fmt.Printf("Category: %s\n", category)
	},
}

func init() {
	categorizeCmd.AddCommand(categorizeAutoCmd)
	categorizeCmd.AddCommand(categorizeRulesCmd)
	categorizeCmd.AddCommand(categorizeTestCmd)
}
