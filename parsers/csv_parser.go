package parsers

import (
	"encoding/csv"
	_ "fmt"
	"os"
	"strconv"
	"time"

	"github.com/whelentyn/atad-pftracker/core"
)

// ImportCSV reads a CSV file and returns a slice of Transactions
func ImportCSV(filePath string) ([]core.Transaction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	lines, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var transactions []core.Transaction
	for i, line := range lines {
		if i == 0 {
			// Skip header
			continue
		}

		date, _ := time.Parse("2006-01-02", line[0])
		amount, _ := strconv.ParseFloat(line[2], 64)

		t := core.Transaction{
			Date:        date,
			Description: line[1],
			Amount:      amount,
			Category:    "", // will be categorized later
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}
