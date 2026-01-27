# PFTracker CLI - Technical Student Documentation

> A comprehensive technical guide for students learning Go and CLI application development

---

## Table of Contents
1. [Project Overview](#project-overview)
2. [Architecture](#architecture)
3. [Project Structure](#project-structure)
4. [Features](#features)
5. [Installation & Usage](#installation--usage)
6. [Code Walkthrough](#code-walkthrough)

---

## Project Overview

### Purpose

PFTracker is a command-line financial management application built in Go that demonstrates practical implementation of:
- CLI framework design using Cobra
- Database persistence with SQLite
- File parsing and data transformation
- Pattern matching algorithms
- Business logic separation
- Repository pattern implementation

### Technical stack

**Language:** Go 1.25  
**CLI Framework:** Cobra (github.com/spf13/cobra)  
**Database:** SQLite3 (github.com/mattn/go-sqlite3)  
**Additional Libraries:**
- UUID generation (github.com/google/uuid)
- Standard library packages (encoding/csv, database/sql, time, strings, etc.)

### Core functionality

The application provides six primary capabilities:

1. **Transaction Import** - Parse CSV/OFX files and bulk insert into database
2. **Manual Transaction Entry** - CRUD operations for individual transactions
3. **Automatic Categorization** - Pattern-matching engine for transaction classification
4. **Budget Management** - Set spending limits with threshold-based alerting
5. **Report Generation** - Aggregate and visualize financial data
6. **Transaction Search** - Dynamic query building with multiple filter criteria

### Use case

Students building this project will gain hands-on experience with:
- Designing maintainable CLI applications
- Implementing layered architecture patterns
- Working with SQL databases programmatically
- Parsing structured data formats
- Building modular, testable code
- Managing application state and configuration

---

## Architecture

### Architectural pattern

The application follows a **three-tier layered architecture** with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────┐
│               Presentation Layer                        │
│                    (cmd/)                               │
│  - Command definitions and argument parsing             │
│  - User input validation                                │
│  - Output formatting                                    │
└─────────────────────────────────────────────────────────┘
                         ↓ ↑
┌─────────────────────────────────────────────────────────┐
│              Business Logic Layer                       │
│                   (core/)                               │
│  - Domain models and business rules                     │
│  - Categorization algorithms                            │
│  - Budget calculations and alerts                       │
│  - Report generation and aggregation                    │
└─────────────────────────────────────────────────────────┘
                         ↓ ↑
┌─────────────────────────────────────────────────────────┐
│              Data Access Layer                          │
│                   (data/)                               │
│  - Database initialization and schema management        │
│  - Repository pattern implementation                    │
│  - SQL query execution and result mapping              │
└─────────────────────────────────────────────────────────┘
                         ↓ ↑
┌─────────────────────────────────────────────────────────┐
│              Persistence Layer                          │
│             (SQLite Database)                           │
└─────────────────────────────────────────────────────────┘
```

### Data flow

```
User Input → Command Handler → Business Logic → Repository → Database
              ↓                    ↓                ↓
         Validation          Computation      SQL Execution
              ↓                    ↓                ↓
         Arguments           Results          Rows/Error
              ↓                    ↓                ↓
User Output ← Formatter ← Domain Objects ← Row Mapping
```

**Example flow**:
1. User executes: `pftracker import transactions.csv`
2. Cobra routes to `cmd/import.go:importCmd.Run()`
3. File extension determines parser (CSV vs OFX)
4. Parser reads file and returns `[]Transaction`
5. For each transaction: `core.CategorizeTransaction()` applies rules
6. Repository method `SaveTransaction()` executes SQL INSERT
7. Success message formatted and displayed

---

## Project Structure

### Directory layout

```
atad-pftracker/
│
├── main.go                     # Application entry point
│
├── cmd/                        # Presentation layer - CLI commands
│   ├── root.go                # Root command and global configuration
│   ├── import.go              # Import transactions from files
│   ├── add.go                 # Manual transaction entry
│   ├── report.go              # Report generation commands
│   ├── budget.go              # Budget management commands
│   ├── search.go              # Transaction search/filter
│   └── categorize.go          # Re-categorization command
│
├── core/                       # Business logic layer
│   ├── models.go              # Domain models (Transaction, Budget, etc.)
│   ├── categorizer.go         # Categorization engine and rules
│   ├── budget_engine.go       # Budget calculations and alert logic
│   └── reporter.go            # Aggregation and report generation
│
├── data/                       # Data access layer
│   ├── database.go            # Database initialization and schema
│   ├── transaction_repo.go    # Transaction CRUD operations
│   └── budget_repo.go         # Budget CRUD operations
│
├── parsers/                    # File parsing utilities
│   ├── csv_parser.go          # CSV file parser
│   └── ofx_parser.go          # OFX/XML file parser
│
├── config/                     # Configuration management
│   └── config.go              # Application configuration
│
├── go.mod                      # Go module definition
├── go.sum                      # Dependency checksums
└── atad-pftracker.db          # SQLite database (created at runtime)
```

### Package responsibilities

#### `main.go`
- Application bootstrap
- Database initialization
- Command execution delegation
- Resource cleanup (deferred database close)

#### `cmd/` Package
- Command-line interface definition using Cobra
- Argument parsing and validation
- Orchestration of business logic calls
- User-facing output formatting

#### `core/` Package
- Domain model definitions (Transaction, Budget, CategoryRule)
- Business rule implementation
- Algorithm implementations (categorization, calculations)
- Data transformation and aggregation

#### `data/` Package
- SQLite connection management
- Schema creation and migration
- SQL query construction and execution
- Object-relational mapping (database rows ↔ Go structs)

#### `parsers/` Package
- File format handling (CSV, OFX)
- Data extraction and transformation
- Error handling for malformed files

---

## Features

### Feature 1: Transaction import

**Purpose**: Bulk import transactions from bank statement files

**Supported formats**:
- CSV (Comma-Separated Values)
- OFX (Open Financial Exchange)

**Command**:
```bash
pftracker import <filepath>
```

**CSV Format Specification**:
```csv
Date,Description,Amount
2024-01-15,KAUFLAND STORE,-45.50
2024-01-16,SALARY DEPOSIT,2500.00
```

**Parser Logic** (`parsers/csv_parser.go`):
```go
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
        if i == 0 { continue }
        
        date, _ := time.Parse("2006-01-02", line[0])
        amount, _ := strconv.ParseFloat(line[2], 64)
        
        transactions = append(transactions, core.Transaction{
            Date:        date,
            Description: line[1],
            Amount:      amount,
        })
    }
    return transactions, nil
}
```

**Database Iisertion** (`cmd/import.go`):
```go
for _, t := range transactions {
    t.Category = core.CategorizeTransaction(&t)
    
    _, err := data.DB.Exec(
        "INSERT OR IGNORE INTO transactions(date, description, amount, category) VALUES(?, ?, ?, ?)",
        t.Date.Format("2006-01-02"), t.Description, t.Amount, t.Category,
    )
}
```

**Note**: `INSERT OR IGNORE` prevents duplicate entries (idempotent imports)

---

### Feature 2: Manual transaction entry

**Purpose**: Programmatically add individual transactions via CLI

**Command**:
```bash
pftracker add --date <YYYY-MM-DD> --description <string> --amount <float64> [--category <string>]
```

**Flag specifications**:
- `--date` (required): ISO 8601 date format (YYYY-MM-DD)
- `--description` (required): Transaction description (string)
- `--amount` (required): Transaction amount (float64, negative for expenses)
- `--category` (optional): Manual category override (default: auto-categorize)

**Implementation** (`cmd/add.go`):
```go
var addCmd = &cobra.Command{
    Use:   "add",
    Short: "Manually add a transaction",
    Run: func(cmd *cobra.Command, args []string) {
        dateStr, _ := cmd.Flags().GetString("date")
        desc, _ := cmd.Flags().GetString("description")
        amount, _ := cmd.Flags().GetFloat64("amount")
        category, _ := cmd.Flags().GetString("category")
        
        date, err := time.Parse("2006-01-02", dateStr)
        if err != nil {
            log.Fatal("Invalid date format")
        }
        
        transaction := core.Transaction{
            Date:        date,
            Description: desc,
            Amount:      amount,
        }
        
        if category == "" {
            transaction.Category = core.CategorizeTransaction(&transaction)
        } else {
            transaction.Category = category
        }
        
        data.SaveTransaction(transaction)
        fmt.Println("Transaction added successfully")
    },
}
```

**Amount convention**:
- Negative values: Expenses (outflow)
- Positive values: Income (inflow)

This simplifies calculations: `net_balance = sum(all_amounts)`

---

### Feature 3: Automatic categorization

**Purpose**: Pattern-based transaction classification engine

**Algorithm**: String matching with predefined rules

**Data structure**:
```go
type CategoryRule struct {
    Pattern  string  // Substring to match
    Category string  // Category to assign
}
```

**Rule set**: 140+ predefined patterns for Romanian merchants

**Categories**:
- Food (restaurants, cafes)
- Groceries (supermarkets)
- Transport (ride-sharing, fuel, public transit)
- Utilities (electricity, water, internet, telecom)
- Entertainment (streaming, cinema, gaming)
- Shopping (retail, e-commerce)
- Healthcare (pharmacies, medical services)
- Income (salary, freelance, bonuses)
- Other (uncategorized)

**Categorization logic** (`core/categorizer.go`):
```go
func (c *Categorizer) Categorize(t *Transaction) string {
    desc := strings.ToLower(t.Description)
    
    for _, rule := range c.rules {
        if strings.Contains(desc, rule.Pattern) {
            return rule.Category
        }
    }
    
    return "Other"
}
```

**Matching strategy**:
- Case-insensitive substring matching
- First-match-wins (order matters)
- Greedy matching (no ambiguity resolution)

**Example**:
```
Input: "KAUFLAND BUCURESTI NORD"
Process:
  1. Lowercase: "kaufland bucuresti nord"
  2. Iterate rules:
     - Contains "kaufland"? YES
  3. Return: "Groceries"
```

**Limitations**:
- No fuzzy matching (typos fail to match)
- No confidence scoring
- No context awareness
- Order-dependent (earlier rules have priority)

---

### Feature 4: Budget management

**Purpose**: Set spending limits and receive threshold-based alerts

**Commands**:
```bash
pftracker budget set <category> <limit>     # Create/update budget
pftracker budget list                       # Display all budgets
pftracker budget check                      # Check budget status
pftracker budget delete <category>          # Remove budget
```

**Budget model** (`core/models.go`):
```go
type Budget struct {
    Category       string
    Limit          float64
    Spent          float64
    PeriodStart    time.Time
    PeriodEnd      time.Time
    AlertThreshold float64  // Percentage (0-100)
}
```

**Alert conditions**:
```go
func CheckBudgetAlert(budget *Budget) *BudgetAlert {
    percentageUsed := (budget.Spent / budget.Limit) * 100
    
    if budget.Spent > budget.Limit {
        return &BudgetAlert{
            AlertLevel: "exceeded",
            Message:    fmt.Sprintf("Budget EXCEEDED: $%.2f / $%.2f", 
                                   budget.Spent, budget.Limit),
        }
    }
    
    if percentageUsed >= budget.AlertThreshold {
        return &BudgetAlert{
            AlertLevel: "warning",
            Message:    fmt.Sprintf("Budget WARNING: %.1f%% used", percentageUsed),
        }
    }
    
    return nil
}
```

**Spent calculation** (`core/budget_engine.go`):
```go
func CalculateBudgetSpent(transactions []*Transaction, 
                          category string, 
                          startDate, endDate time.Time) float64 {
    var total float64
    
    for _, tx := range transactions {
        if tx.Category == category && tx.Amount < 0 {
            if (tx.Date.Equal(startDate) || tx.Date.After(startDate)) &&
               (tx.Date.Equal(endDate) || tx.Date.Before(endDate)) {
                total += -tx.Amount  // Convert negative to positive
            }
        }
    }
    
    return total
}
```

**Period management**:
- Default: Current calendar month
- Customizable start/end dates
- Automatic rollover with `GetNextPeriod()`

**Database schema**:
```sql
CREATE TABLE budgets (
    category TEXT PRIMARY KEY,
    amount_limit REAL,
    spent REAL DEFAULT 0,
    period_start TEXT,
    period_end TEXT,
    alert_threshold REAL DEFAULT 80.0
);
```

---

### Feature 5: Report generation

**Purpose**: Aggregate and visualize financial data

**Report types**:

**1. Monthly report**
```bash
pftracker report monthly --year 2024 --month 1
```

**Generated metrics**:
- Total income (sum of positive amounts)
- Total expenses (sum of absolute negative amounts)
- Net savings (income - expenses)
- Transaction count
- Category breakdown with percentages

**Data structure**:
```go
type MonthlyReport struct {
    Month             string
    TotalIncome       float64
    TotalExpenses     float64
    NetSavings        float64
    CategoryBreakdown []CategorySummary
    TransactionCount  int
}

type CategorySummary struct {
    Category string
    Total    float64
    Count    int
}
```

**Generation algorithm** (`core/reporter.go`):
```go
func GenerateMonthlyReport(transactions []Transaction, 
                           year int, month time.Month) MonthlyReport {
    report := MonthlyReport{Month: fmt.Sprintf("%s %d", month.String(), year)}
    categoryTotals := make(map[string]*CategorySummary)
    
    for _, t := range transactions {
        if t.Date.Year() != year || t.Date.Month() != month {
            continue
        }
        
        report.TransactionCount++
        
        if t.Amount > 0 {
            report.TotalIncome += t.Amount
        } else {
            report.TotalExpenses += -t.Amount
        }
        
        if summary, exists := categoryTotals[t.Category]; exists {
            summary.Total += t.Amount
            summary.Count++
        } else {
            categoryTotals[t.Category] = &CategorySummary{
                Category: t.Category,
                Total:    t.Amount,
                Count:    1,
            }
        }
    }
    
    report.NetSavings = report.TotalIncome - report.TotalExpenses
    
    for _, summary := range categoryTotals {
        report.CategoryBreakdown = append(report.CategoryBreakdown, *summary)
    }
    
    return report
}
```

**2. Category breakdown**
```bash
pftracker report category
```

Aggregates all transactions by category (not time-bound)

**Output Formatting**:
- Box-drawing characters (Unicode U+2500-U+257F)
- Aligned columns with fixed widths
- Percentage calculations relative to total

---

### Feature 6: Transaction search

**Purpose**: Dynamic query construction with multiple filter criteria

**Command Signature**:
```bash
pftracker search [--category <cat>] [--from <date>] [--to <date>] 
                 [--desc <text>] [--min <amount>] [--max <amount>]
```

**Filter parameters**:
- `--category`: Exact category match
- `--from` / `--to`: Date range (inclusive)
- `--desc`: Substring search in description (case-insensitive)
- `--min` / `--max`: Amount range

**Dynamic query building** (`cmd/search.go`):
```go
query := "SELECT * FROM transactions WHERE 1=1"
args := []interface{}{}

if category != "" {
    query += " AND category = ?"
    args = append(args, category)
}

if fromDate != "" {
    query += " AND date >= ?"
    args = append(args, fromDate)
}

if toDate != "" {
    query += " AND date <= ?"
    args = append(args, toDate)
}

if description != "" {
    query += " AND LOWER(description) LIKE ?"
    args = append(args, "%"+strings.ToLower(description)+"%")
}

if minAmount > 0 {
    query += " AND amount >= ?"
    args = append(args, minAmount)
}

if maxAmount > 0 {
    query += " AND amount <= ?"
    args = append(args, maxAmount)
}

rows, err := data.DB.Query(query, args...)
```

**Query pattern**: `WHERE 1=1` anchor allows unconditional `AND` chaining

**Result display**:
- Tabular format with fixed-width columns
- Total count and sum of matching transactions
- Sorted by date (ascending)

---

## Installation & Usage

### Prerequisites

- Go 1.19 or higher
- GCC compiler (for SQLite CGO bindings)
- Unix-like shell (bash/zsh) or Windows PowerShell

### Installation steps

**1. Clone/Download project**
```bash
cd atad-pftracker
```

**2. Verify Go installation**
```bash
go version
# Expected output: go version go1.21.0 linux/amd64 (or similar)
```

**3. Download dependencies**
```bash
go mod download
```

This fetches:
- github.com/spf13/cobra
- github.com/mattn/go-sqlite3
- github.com/google/uuid

**4. Build binary**
```bash
go build -o pftracker
```

Produces executable: `./pftracker` (Unix) or `pftracker.exe` (Windows)

**5. (Optional) Install globally**
```bash
# Unix/Linux/macOS
sudo mv pftracker /usr/local/bin/

# Verify
pftracker --help
```

### Usage examples

**Initialize database**
```bash
./pftracker
# Database initializes automatically on first run
# Creates atad-pftracker.db in current directory
```

**Import transactions**
```bash
./pftracker import transactions_test1.csv
# Output: Imported 42 transactions successfully!
```

**Manual entry**
```bash
./pftracker add --date 2024-01-20 --desc "Starbucks Coffee" --amount -5.50
# Output: Transaction added successfully
```

**Set budget**
```bash
./pftracker budget set Groceries 500
./pftracker budget set Transport 200
./pftracker budget set Entertainment 100
```

**Check budget status**
```bash
./pftracker budget check
# Displays all budgets with current spending and alerts
```

**Generate monthly report**
```bash
./pftracker report monthly --year 2024 --month 1
# Displays formatted report with income, expenses, categories
```

**Search transactions**
```bash
# All groceries in January
./pftracker search --category Groceries --from 2024-01-01 --to 2024-01-31

# Transactions over $100
./pftracker search --min 100

# Find specific merchant
./pftracker search --desc "Kaufland"
```

---

## Summary

This project demonstrates:

**Architecture patterns**:
- Layered architecture (presentation, business, data)
- Repository pattern for data access
- Separation of concerns

**Go language features**:
- Package organization and imports
- Struct types and methods
- Interface implementation (implicit)
- Error handling with multiple return values
- Defer for resource cleanup
- Time and date handling
- String manipulation

**CLI development**:
- Cobra framework for command routing
- Flag parsing and validation
- Subcommand hierarchy
- User-friendly output formatting

**Database operations**:
- SQLite integration with CGO
- Schema creation and management
- Prepared statements (parameterized queries)
- Transaction handling

**Algorithm implementation**:
- Pattern matching for categorization
- Aggregation and grouping
- Time-based filtering
- Dynamic query construction

---

**End of Technical Documentation**