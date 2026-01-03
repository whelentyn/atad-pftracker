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
		// Food & Dining (Romanian chains and restaurants)
		{"mccafe", "Food"},
		{"kfc", "Food"},
		{"pizza hut", "Food"},
		{"dristor kebab", "Food"},
		{"spring time", "Food"},
		{"city grill", "Food"},
		{"restaurant", "Food"},
		{"cafenea", "Food"},
		{"bistro", "Food"},
		{"terasa", "Food"},
		{"cofetarie", "Food"},
		{"patiserie", "Food"},

		// Groceries (Romanian supermarket chains)
		{"kaufland", "Groceries"},
		{"lidl", "Groceries"},
		{"carrefour", "Groceries"},
		{"mega image", "Groceries"},
		{"auchan", "Groceries"},
		{"penny", "Groceries"},
		{"profi", "Groceries"},
		{"cora", "Groceries"},
		{"selgros", "Groceries"},
		{"alimentara", "Groceries"},
		{"supermarket", "Groceries"},

		// Transport (Romanian transport services)
		{"bolt", "Transport"},
		{"uber", "Transport"},
		{"clever taxi", "Transport"},
		{"star taxi", "Transport"},
		{"ratt", "Transport"},
		{"stpt", "Transport"},
		{"ratb", "Transport"},
		{"metrorex", "Transport"},
		{"cfr", "Transport"},
		{"autobuz", "Transport"},
		{"tramvai", "Transport"},
		{"metrou", "Transport"},
		{"taxi", "Transport"},
		{"benzinarie", "Transport"},
		{"petrom", "Transport"},
		{"omv", "Transport"},
		{"mol", "Transport"},
		{"rompetrol", "Transport"},
		{"parcare", "Transport"},

		// Utilities (Romanian utility companies)
		{"enel", "Utilities"},
		{"electrica", "Utilities"},
		{"e-on", "Utilities"},
		{"eon energie", "Utilities"},
		{"distrigaz", "Utilities"},
		{"engie", "Utilities"},
		{"apa nova", "Utilities"},
		{"apavital", "Utilities"},
		{"compania de apa", "Utilities"},
		{"digi", "Utilities"},
		{"orange", "Utilities"},
		{"vodafone", "Utilities"},
		{"telekom", "Utilities"},
		{"rcs rds", "Utilities"},
		{"upc", "Utilities"},
		{"energie electrica", "Utilities"},
		{"gaze naturale", "Utilities"},
		{"telefon", "Utilities"},
		{"internet", "Utilities"},
		{"tv", "Utilities"},

		// Entertainment (Romanian entertainment)
		{"cinema city", "Entertainment"},
		{"cinema", "Entertainment"},
		{"teatru", "Entertainment"},
		{"muzeu", "Entertainment"},
		{"concert", "Entertainment"},
		{"spectacol", "Entertainment"},
		{"netflix", "Entertainment"},
		{"hbo", "Entertainment"},
		{"spotify", "Entertainment"},
		{"jocuri", "Entertainment"},
		{"gaming", "Entertainment"},

		// Shopping (Romanian retail)
		{"emag", "Shopping"},
		{"altex", "Shopping"},
		{"flanco", "Shopping"},
		{"media galaxy", "Shopping"},
		{"fashion days", "Shopping"},
		{"about you", "Shopping"},
		{"h&m", "Shopping"},
		{"zara", "Shopping"},
		{"reserved", "Shopping"},
		{"decathlon", "Shopping"},
		{"ikea", "Shopping"},
		{"dedeman", "Shopping"},
		{"hornbach", "Shopping"},

		// Healthcare (Romanian healthcare)
		{"farmacia", "Healthcare"},
		{"catena", "Healthcare"},
		{"help net", "Healthcare"},
		{"dona", "Healthcare"},
		{"sensiblu", "Healthcare"},
		{"hospital", "Healthcare"},
		{"spital", "Healthcare"},
		{"clinica", "Healthcare"},
		{"laborator", "Healthcare"},
		{"medic", "Healthcare"},
		{"stomatolog", "Healthcare"},

		// Income (Romanian income keywords)
		{"salariu", "Income"},
		{"salarii", "Income"},
		{"venit", "Income"},
		{"plata", "Income"},
		{"transfer", "Income"},
		{"bonus", "Income"},
		{"freelance", "Income"},
		{"onorariu", "Income"},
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
