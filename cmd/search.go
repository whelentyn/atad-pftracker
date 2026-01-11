package cmd

import (
	"fmt"
	"log"
	"time"

	"github.com/spf13/cobra"
	"github.com/whelentyn/atad-pftracker/core"
	"github.com/whelentyn/atad-pftracker/data"
)

var (
	searchDescription string
	searchCategory    string
	searchMinAmount   float64
	searchMaxAmount   float64
	searchStartDate   string
	searchEndDate     string
	listCategories    bool
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search and filter transactions",
	Long: `Search and filter transactions by various criteria:
- Description keyword
- Category
- Amount range
- Date range
- Or any combination of the above

Examples:
  pftracker search --description "grocery"
  pftracker search --category "Food"
  pftracker search --min 50 --max 200
  pftracker search --start-date 2024-01-01 --end-date 2024-12-31
  pftracker search --description "coffee" --category "Food" --min 5 --max 20
  pftracker search --list-categories`,
	Run: func(cmd *cobra.Command, args []string) {
		data.InitDB()

		if listCategories {
			categories, err := data.GetAllCategories()
			if err != nil {
				log.Fatal("Error fetching categories:", err)
			}

			fmt.Println("Available Categories:")
			fmt.Println("═════════════════════")
			for _, cat := range categories {
				fmt.Printf("• %s\n", cat)
			}
			return
		}

		criteria := data.SearchCriteria{
			Description: searchDescription,
			Category:    searchCategory,
		}

		if cmd.Flags().Changed("min") {
			criteria.MinAmount = &searchMinAmount
		}
		if cmd.Flags().Changed("max") {
			criteria.MaxAmount = &searchMaxAmount
		}

		if searchStartDate != "" {
			startDate, err := time.Parse("2006-01-02", searchStartDate)
			if err != nil {
				log.Fatal("Invalid start date format. Use YYYY-MM-DD:", err)
			}
			criteria.StartDate = &startDate
		}
		if searchEndDate != "" {
			endDate, err := time.Parse("2006-01-02", searchEndDate)
			if err != nil {
				log.Fatal("Invalid end date format. Use YYYY-MM-DD:", err)
			}
			criteria.EndDate = &endDate
		}

		transactions, err := data.AdvancedSearch(criteria)
		if err != nil {
			log.Fatal("Error searching transactions:", err)
		}

		displaySearchResults(transactions, criteria)
	},
}

func displaySearchResults(transactions []*core.Transaction, criteria data.SearchCriteria) {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║ Search Results                                               ║")
	fmt.Println("╠══════════════════════════════════════════════════════════════╣")
	fmt.Println("║ Search Criteria:                                             ║")

	if criteria.Description != "" {
		fmt.Printf("║   Description: %-45s ║\n", criteria.Description)
	}
	if criteria.Category != "" {
		fmt.Printf("║   Category: %-48s ║\n", criteria.Category)
	}
	if criteria.MinAmount != nil {
		fmt.Printf("║   Min Amount: %-46.2f ║\n", *criteria.MinAmount)
	}
	if criteria.MaxAmount != nil {
		fmt.Printf("║   Max Amount: %-46.2f ║\n", *criteria.MaxAmount)
	}
	if criteria.StartDate != nil {
		fmt.Printf("║   Start Date: %-46s ║\n", criteria.StartDate.Format("2006-01-02"))
	}
	if criteria.EndDate != nil {
		fmt.Printf("║   End Date: %-48s ║\n", criteria.EndDate.Format("2006-01-02"))
	}

	fmt.Println("╠══════════════════════════════════════════════════════════════╣")
	fmt.Printf("║ Found %d transaction(s)                                      ║\n", len(transactions))
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	if len(transactions) == 0 {
		fmt.Println("No transactions found matching the search criteria.")
		return
	}

	fmt.Println("╔════════════╦═══════════════════════════╦══════════════╦═══════════════╗")
	fmt.Println("║ Date       ║ Description               ║ Amount       ║ Category      ║")
	fmt.Println("╠════════════╬═══════════════════════════╬══════════════╬═══════════════╣")

	totalIncome := 0.0
	totalExpenses := 0.0

	for _, t := range transactions {
		desc := t.Description
		if len(desc) > 25 {
			desc = desc[:22] + "..."
		}

		cat := t.Category
		if len(cat) > 15 {
			cat = cat[:12] + "..."
		}

		fmt.Printf("║ %s ║ %-25s ║ %12.2f ║ %-13s ║\n",
			t.Date.Format("2006-01-02"),
			desc,
			t.Amount,
			cat)

		if t.Amount > 0 {
			totalIncome += t.Amount
		} else {
			totalExpenses += -t.Amount
		}
	}

	fmt.Println("╠════════════╩═══════════════════════════╩══════════════╩═══════════════╣")
	fmt.Printf("║ Total Income:      %12.2f                                    ║\n", totalIncome)
	fmt.Printf("║ Total Expenses:    %12.2f                                    ║\n", totalExpenses)
	fmt.Printf("║ Net:               %12.2f                                    ║\n", totalIncome-totalExpenses)
	fmt.Println("╚═══════════════════════════════════════════════════════════════════════╝")
}

func init() {
	rootCmd.AddCommand(searchCmd)

	searchCmd.Flags().StringVarP(&searchDescription, "description", "d", "", "Search by description keyword")
	searchCmd.Flags().StringVarP(&searchCategory, "category", "c", "", "Filter by category")
	searchCmd.Flags().Float64Var(&searchMinAmount, "min", 0, "Minimum amount (use negative for expenses)")
	searchCmd.Flags().Float64Var(&searchMaxAmount, "max", 0, "Maximum amount")
	searchCmd.Flags().StringVar(&searchStartDate, "start-date", "", "Start date (YYYY-MM-DD)")
	searchCmd.Flags().StringVar(&searchEndDate, "end-date", "", "End date (YYYY-MM-DD)")
	searchCmd.Flags().BoolVarP(&listCategories, "list-categories", "l", false, "List all available categories")
}
