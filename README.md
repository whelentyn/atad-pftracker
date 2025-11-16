# PFTracker CLI

A simple **command-line tool** for tracking personal income and expenses.  
This project allows you to import transactions from bank statements, categorize them, set budgets, and generate reports from CLI.

## Project Architecture

- **cmd/** – CLI commands (entry points)
    - `root.go` – root command
    - `import.go` – import transactions from CSV/OFX
    - `add.go` – manually add a transaction
    - `report.go` – generate reports
    - `budget.go` – manage budgets
    - `search.go` – search and filter transactions

- **core/** – Business logic
    - `models.go` – Transaction, Budget, and Category structs
    - `categorizer.go` – automatic categorization logic
    - `budget_engine.go` – budget checking and alerts
    - `reporter.go` – reporting logic and aggregations

- **data/** – Database layer (SQLite)
    - `database.go` – database initialization
    - `transaction_repo.go` – CRUD operations for transactions
    - `budget_repo.go` – CRUD operations for budgets

- **parsers/** – File parsers
    - `csv_parser.go` – parse CSV bank statements
    - `ofx_parser.go` – parse OFX bank statements

- **config/**
    - `config.go` – application configuration

- **main.go** – starts the CLI
- **go.mod** – Go module configuration

## Functionalities

The Finance CLI allows users to:

1. **Import transactions**
    - Import from CSV or OFX bank statements.
    - Automatically store them in SQLite.

2. **Manually add transactions**
    - Add income or expense entries from CLI.

3. **Automatic categorization**
    - Assign categories to transactions using simple rules.

4. **Budget management**
    - Set monthly budgets per category.
    - Receive alerts when spending approaches or exceeds a budget.

5. **Reporting**
    - Generate monthly spending reports.
    - Get breakdowns by category.
    - Identify trends and visualize spending (text-based charts or tables).

6. **Search and filter**
    - Search transactions by description, date, amount, or category.
