package core

import "strings"

func CategorizeTransaction(t *Transaction) string {
	desc := strings.ToLower(t.Description)

	switch {
	case strings.Contains(desc, "coffee") || strings.Contains(desc, "restaurant"):
		return "Food"
	case strings.Contains(desc, "uber") || strings.Contains(desc, "bus") || strings.Contains(desc, "train"):
		return "Transport"
	case strings.Contains(desc, "salary") || strings.Contains(desc, "freelance"):
		return "Income"
	default:
		return "Other"
	}
}
