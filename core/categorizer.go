package core

import "strings"

type CategoryRule struct {
	Pattern  string
	Category string
}

type Categorizer struct {
	rules []CategoryRule
}

func NewCategorizer() *Categorizer {
	c := &Categorizer{
		rules: []CategoryRule{},
	}
	c.loadDefaultRules()
	return c
}

func (c *Categorizer) loadDefaultRules() {
	defaultRules := []CategoryRule{
		// Food & Dining
		{"coffee", "Food"},
		{"restaurant", "Food"},
		{"starbucks", "Food"},
		{"mcdonald", "Food"},
		{"burger", "Food"},
		{"pizza", "Food"},
		{"cafe", "Food"},

		// Groceries
		{"kaufland", "Groceries"},
		{"lidl", "Groceries"},
		{"auchan", "Groceries"},
		{"profi", "Groceries"},
		{"mega image", "Groceries"},
		{"carrefour", "Groceries"},

		// Transport
		{"uber", "Transport"},
		{"bolt", "Transport"},
		{"bus", "Transport"},
		{"train", "Transport"},
		{"metro", "Transport"},
		{"taxi", "Transport"},
		{"gas", "Transport"},
		{"fuel", "Transport"},
		{"parking", "Transport"},

		// Utilities
		{"electric", "Utilities"},
		{"water", "Utilities"},
		{"internet", "Utilities"},
		{"phone", "Utilities"},
		{"cable", "Utilities"},

		// Entertainment
		{"netflix", "Entertainment"},
		{"spotify", "Entertainment"},
		{"hbo", "Entertainment"},
		{"movie", "Entertainment"},
		{"cinema", "Entertainment"},
		{"game", "Entertainment"},

		// Income
		{"salary", "Income"},
		{"payroll", "Income"},
		{"freelance", "Income"},
		{"deposit", "Income"},
		{"payment received", "Income"},
	}

	c.rules = defaultRules
}

func CategorizeTransaction(t *Transaction) string {
	c := NewCategorizer()
	return c.Categorize(t)
}

func (c *Categorizer) Categorize(t *Transaction) string {
	desc := strings.ToLower(t.Description)

	for _, rule := range c.rules {
		if strings.Contains(desc, rule.Pattern) {
			return rule.Category
		}
	}

	return "Other"
}

func (c *Categorizer) AddRule(pattern, category string) {
	c.rules = append(c.rules, CategoryRule{
		Pattern:  strings.ToLower(pattern),
		Category: category,
	})
}

func (c *Categorizer) GetRules() []CategoryRule {
	return c.rules
}

func AutoCategorizeAll(transactions []*Transaction) int {
	categorized := 0
	c := NewCategorizer()

	for _, tx := range transactions {
		if tx.Category == "Other" || tx.Category == "" {
			newCategory := c.Categorize(tx)
			if newCategory != "Other" {
				tx.Category = newCategory
				categorized++
			}
		}
	}

	return categorized
}
