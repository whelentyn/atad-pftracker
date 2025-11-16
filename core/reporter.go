package core

import "fmt"

func PrintTransactions(transactions []Transaction) {
	fmt.Println("Date       | Description       | Amount | Category")
	fmt.Println("--------------------------------------------------")
	for _, t := range transactions {
		fmt.Printf("%s | %-16s | %7.2f | %s\n", t.Date.Format("2006-01-02"), t.Description, t.Amount, t.Category)
	}
}
