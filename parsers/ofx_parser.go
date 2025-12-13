package parsers

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/whelentyn/atad-pftracker/core"
)

func ImportOFX(filePath string) ([]core.Transaction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot open OFX file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var transactions []core.Transaction
	var t core.Transaction
	inTransaction := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "<STMTTRN>") {
			inTransaction = true
			t = core.Transaction{Category: ""}
			continue
		}

		if strings.HasPrefix(line, "</STMTTRN>") || strings.HasPrefix(line, "<STMTTRN/>") {
			inTransaction = false
			transactions = append(transactions, t)
			continue
		}

		if inTransaction {
			if idx := strings.Index(line, ">"); idx != -1 {
				tag := line[1:idx]
				value := line[idx+1:]

				switch tag {
				case "DTPOSTED":
					t.Date, _ = parseOFXDate(value)
				case "TRNAMT":
					t.Amount, _ = strconv.ParseFloat(strings.TrimSpace(value), 64)
				case "FITID":
					t.ID = value
				case "NAME":
					t.Description = value
				case "MEMO":
					if value != "" {
						t.Description = value
					}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading OFX file: %v", err)
	}

	return transactions, nil
}

func parseOFXDate(dt string) (time.Time, error) {
	layout := "20060102"
	if len(dt) >= 14 {
		layout = "20060102150405"
		dt = dt[:14]
	}
	return time.Parse(layout, dt)
}
