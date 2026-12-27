<!-- markdownlint-disable MD022 -->
<!-- markdownlint-disable MD025 -->
<!-- markdownlint-disable MD031 -->
<!-- markdownlint-disable MD047 -->

# PERSONAL_FINANCE_MODEL
```yaml
name: FINANCE
description: Personal finance management in CVE with accounts, transactions, budgets and savings goals
runs_as: MODEL
database: FINANCE
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
create_all: checkfirst
update_table_metadata: true
active: true
cs_app:
  Personal Finance:
    menu_icon: banknotes
    menu_order: 1
    active: true
    tables:
      - accounts
      - categories
      - income_sources
      - transactions
      - transaction_lines
      - transaction_voids
      - budgets
      - budget_items
      - savings_goals
      - goal_contributions
```

This model is the Central Set data layer for the Personal Finance plan. Amounts are integer CVE (no floating point), and all table reads and writes use the standard Central Set access controls. A transfer is one transaction row with a source account, destination account, and amount. The authenticated DuckDB OData template derives the paired debit and credit ledger legs from that row, so both account movements are calculated together and the transfer nets to zero. A transaction is a draft until `status` is set to `posted`; posted activity should be corrected with a void and replacement record.

## ACCOUNT
```yaml
table: accounts
comment: Financial Accounts
columns:
  account_id: { type: integer, pk: true, autoincrement: true, comment: "Account ID" }
  account_name: { type: varchar, len: 120, nullable: false, comment: "Account", form_display: true, table_display: true, form_size: 6, order: 1 }
  account_type: { type: varchar, len: 30, nullable: false, default: "bank", comment: "Type: bank, cash, savings, mobile_money, investment", form_display: true, table_display: true, form_size: 3, order: 2 }
  opening_balance: { type: integer, default: 0, comment: "Opening balance (CVE)", form_display: true, table_display: true, form_size: 3, order: 3 }
  opening_date: { type: date, comment: "Opening date", form_display: true, table_display: true, form_size: 3, order: 4 }
  institution: { type: varchar, len: 120, comment: "Bank or institution", form_display: true, table_display: true, form_size: 5, order: 5 }
  active: { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, order: 6 }
  notes: { type: text, comment: "Notes", form_display: true, form_long_text: true, form_size: 12 }
  user_id: { type: integer, comment: "User ID" }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: account_name, order: ASC}]}
```

## CATEGORY
```yaml
table: categories
comment: Income and Expense Categories
columns:
  category_id: { type: integer, pk: true, autoincrement: true, comment: "Category ID" }
  category_name: { type: varchar, len: 100, nullable: false, comment: "Category", form_display: true, table_display: true, form_size: 5, order: 1 }
  category_type: { type: varchar, len: 20, nullable: false, comment: "income or expense", form_display: true, table_display: true, form_size: 3, order: 2 }
  parent_category_id: { type: integer, fk: "categories.category_id", comment: "Parent category", form_display: true, table_display: true, form_size: 3, order: 3 }
  active: { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, order: 4 }
  user_id: { type: integer, comment: "User ID" }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: category_name, order: ASC}]}
```

## INCOME_SOURCE
```yaml
table: income_sources
comment: Income Sources
columns:
  income_source_id: { type: integer, pk: true, autoincrement: true, comment: "Income Source ID" }
  source_name: { type: varchar, len: 120, nullable: false, comment: "Source", form_display: true, table_display: true, form_size: 6, order: 1 }
  source_type: { type: varchar, len: 40, comment: "salary, subsidy, business, other", form_display: true, table_display: true, form_size: 4, order: 2 }
  active: { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, order: 3 }
  notes: { type: text, comment: "Notes", form_display: true, form_long_text: true }
  user_id: { type: integer, comment: "User ID" }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: source_name, order: ASC}]}
```

## TRANSACTION
```yaml
table: transactions
comment: Financial Transactions
columns:
  transaction_id: { type: integer, pk: true, autoincrement: true, comment: "Transaction ID" }
  transaction_date: { type: date, nullable: false, comment: "Date", form_display: true, table_display: true, form_size: 3, order: 1 }
  transaction_type: { type: varchar, len: 20, nullable: false, comment: "income, expense, transfer", form_display: true, table_display: true, form_size: 3, order: 2 }
  description: { type: varchar, len: 255, nullable: false, comment: "Description", form_display: true, table_display: true, form_size: 6, order: 3 }
  amount: { type: integer, nullable: false, comment: "Amount (CVE)", form_display: true, table_display: true, form_size: 3, order: 4 }
  account_id: { type: integer, fk: "accounts.account_id", nullable: false, comment: "Account", form_display: true, table_display: true, form_size: 3, order: 5 }
  destination_account_id: { type: integer, fk: "accounts.account_id", comment: "Transfer destination", form_display: true, table_display: true, form_size: 3, order: 6 }
  category_id: { type: integer, fk: "categories.category_id", comment: "Category", form_display: true, table_display: true, form_size: 3, order: 7 }
  income_source_id: { type: integer, fk: "income_sources.income_source_id", comment: "Income source", form_display: true, table_display: true, form_size: 3, order: 8 }
  status: { type: varchar, len: 20, default: "draft", comment: "draft, posted, voided", form_display: true, table_display: true, form_size: 3, order: 9 }
  notes: { type: text, comment: "Notes", form_display: true, form_long_text: true, form_size: 12 }
  user_id: { type: integer, comment: "User ID" }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 12}
table_layout: {default_order: [{field: transaction_date, order: DESC}]}
```

## TRANSACTION_LINE
```yaml
table: transaction_lines
comment: Split Transaction Lines
columns:
  transaction_line_id: { type: integer, pk: true, autoincrement: true, comment: "Line ID" }
  transaction_id: { type: integer, fk: "transactions.transaction_id", nullable: false, comment: "Transaction", form_display: true, table_display: true, form_size: 3, order: 1 }
  category_id: { type: integer, fk: "categories.category_id", nullable: false, comment: "Category", form_display: true, table_display: true, form_size: 3, order: 2 }
  line_description: { type: varchar, len: 255, comment: "Description", form_display: true, table_display: true, form_size: 4, order: 3 }
  amount: { type: integer, nullable: false, comment: "Amount (CVE)", form_display: true, table_display: true, form_size: 2, order: 4 }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: transaction_line_id, order: ASC}]}
```

## TRANSACTION_VOID
```yaml
table: transaction_voids
comment: Transaction Void Audit
columns:
  transaction_void_id: { type: integer, pk: true, autoincrement: true, comment: "Void ID" }
  transaction_id: { type: integer, fk: "transactions.transaction_id", nullable: false, comment: "Transaction", form_display: true, table_display: true, form_size: 3, order: 1 }
  void_date: { type: date, nullable: false, comment: "Void date", form_display: true, table_display: true, form_size: 3, order: 2 }
  reason: { type: text, nullable: false, comment: "Reason", form_display: true, form_long_text: true, form_size: 12 }
  user_id: { type: integer, comment: "User ID" }
  created_at: { type: datetime, comment: "Created at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: transaction_void_id, order: DESC}]}
```

## BUDGET
```yaml
table: budgets
comment: Monthly Budgets
columns:
  budget_id: { type: integer, pk: true, autoincrement: true, comment: "Budget ID" }
  budget_name: { type: varchar, len: 120, nullable: false, comment: "Budget", form_display: true, table_display: true, form_size: 5, order: 1 }
  period_start: { type: date, nullable: false, comment: "Period start", form_display: true, table_display: true, form_size: 3, order: 2 }
  period_end: { type: date, nullable: false, comment: "Period end", form_display: true, table_display: true, form_size: 3, order: 3 }
  status: { type: varchar, len: 20, default: "planned", comment: "planned, active, closed", form_display: true, table_display: true, form_size: 3, order: 4 }
  notes: { type: text, comment: "Notes", form_display: true, form_long_text: true }
  user_id: { type: integer, comment: "User ID" }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: period_start, order: DESC}]}
```

## BUDGET_ITEM
```yaml
table: budget_items
comment: Budget Category Allocations
columns:
  budget_item_id: { type: integer, pk: true, autoincrement: true, comment: "Budget Item ID" }
  budget_id: { type: integer, fk: "budgets.budget_id", nullable: false, comment: "Budget", form_display: true, table_display: true, form_size: 3, order: 1 }
  category_id: { type: integer, fk: "categories.category_id", nullable: false, comment: "Category", form_display: true, table_display: true, form_size: 3, order: 2 }
  planned_amount: { type: integer, nullable: false, comment: "Planned CVE", form_display: true, table_display: true, form_size: 3, order: 3 }
  notes: { type: text, comment: "Notes", form_display: true, form_long_text: true }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: budget_item_id, order: ASC}]}
```

## SAVINGS_GOAL
```yaml
table: savings_goals
comment: Savings Goals
columns:
  savings_goal_id: { type: integer, pk: true, autoincrement: true, comment: "Goal ID" }
  goal_name: { type: varchar, len: 120, nullable: false, comment: "Goal", form_display: true, table_display: true, form_size: 5, order: 1 }
  target_amount: { type: integer, nullable: false, comment: "Target CVE", form_display: true, table_display: true, form_size: 3, order: 2 }
  target_date: { type: date, comment: "Target date", form_display: true, table_display: true, form_size: 3, order: 3 }
  account_id: { type: integer, fk: "accounts.account_id", comment: "Dedicated account", form_display: true, table_display: true, form_size: 4, order: 4 }
  status: { type: varchar, len: 20, default: "active", comment: "active, completed, paused", form_display: true, table_display: true, form_size: 3, order: 5 }
  notes: { type: text, comment: "Notes", form_display: true, form_long_text: true }
  user_id: { type: integer, comment: "User ID" }
  created_at: { type: datetime, comment: "Created at" }
  updated_at: { type: datetime, comment: "Updated at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: savings_goal_id, order: DESC}]}
```

## GOAL_CONTRIBUTION
```yaml
table: goal_contributions
comment: Savings Goal Contributions
columns:
  goal_contribution_id: { type: integer, pk: true, autoincrement: true, comment: "Contribution ID" }
  savings_goal_id: { type: integer, fk: "savings_goals.savings_goal_id", nullable: false, comment: "Goal", form_display: true, table_display: true, form_size: 3, order: 1 }
  transaction_id: { type: integer, fk: "transactions.transaction_id", comment: "Transfer transaction", form_display: true, table_display: true, form_size: 3, order: 2 }
  contribution_date: { type: date, nullable: false, comment: "Date", form_display: true, table_display: true, form_size: 3, order: 3 }
  amount: { type: integer, nullable: false, comment: "Amount CVE", form_display: true, table_display: true, form_size: 3, order: 4 }
  notes: { type: text, comment: "Notes", form_display: true, form_long_text: true }
  created_at: { type: datetime, comment: "Created at" }
  excluded: { type: boolean, default: false, comment: "Excluded" }
form_layout: {size: 9}
table_layout: {default_order: [{field: contribution_date, order: DESC}]}
```

# FINANCE_DEFAULT_DATA
```yaml
name: FINANCE_DEFAULT_DATA
description: Starter accounts, categories, and income sources for Personal Finance
database: FINANCE
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

## FINANCE_CATEGORIES
```yaml
table: categories
description: Seed common CVE personal finance categories
cond: 'WHERE category_name = :category_name AND category_type = :category_type AND excluded = false'
data:
  - {category_name: Salary, category_type: income, active: true}
  - {category_name: Business Income, category_type: income, active: true}
  - {category_name: Freelance Income, category_type: income, active: true}
  - {category_name: Rental Income, category_type: income, active: true}
  - {category_name: Investment Income, category_type: income, active: true}
  - {category_name: Holiday Subsidy, category_type: income, active: true}
  - {category_name: Christmas Subsidy, category_type: income, active: true}
  - {category_name: Pension, category_type: income, active: true}
  - {category_name: Refunds, category_type: income, active: true}
  - {category_name: Gifts, category_type: income, active: true}
  - {category_name: Other Income, category_type: income, active: true}
  - {category_name: Housing, category_type: expense, active: true}
  - {category_name: Food, category_type: expense, active: true}
  - {category_name: Restaurants and Cafes, category_type: expense, active: true}
  - {category_name: Transportation, category_type: expense, active: true}
  - {category_name: Utilities, category_type: expense, active: true}
  - {category_name: Communication, category_type: expense, active: true}
  - {category_name: Health, category_type: expense, active: true}
  - {category_name: Education, category_type: expense, active: true}
  - {category_name: Childcare, category_type: expense, active: true}
  - {category_name: Insurance, category_type: expense, active: true}
  - {category_name: Debt Payments, category_type: expense, active: true}
  - {category_name: Bank Fees, category_type: expense, active: true}
  - {category_name: Taxes and Government Fees, category_type: expense, active: true}
  - {category_name: Household Supplies, category_type: expense, active: true}
  - {category_name: Clothing, category_type: expense, active: true}
  - {category_name: Personal Care, category_type: expense, active: true}
  - {category_name: Entertainment, category_type: expense, active: true}
  - {category_name: Subscriptions, category_type: expense, active: true}
  - {category_name: Travel, category_type: expense, active: true}
  - {category_name: Gifts and Donations, category_type: expense, active: true}
  - {category_name: Pets, category_type: expense, active: true}
  - {category_name: Personal, category_type: expense, active: true}
  - {category_name: Savings, category_type: expense, active: true}
  - {category_name: Other Expense, category_type: expense, active: true}
```

## FINANCE_DEFAULT_ACCOUNTS
```yaml
table: accounts
description: Create zero-balance starter accounts for a new finance workspace
cond: 'WHERE account_name = :account_name AND excluded = false'
data:
  - {account_name: Cash Wallet, account_type: cash, opening_balance: 0, active: true}
  - {account_name: Main Bank Account, account_type: bank, opening_balance: 0, active: true}
  - {account_name: Savings Account, account_type: savings, opening_balance: 0, active: true}
```

## FINANCE_DEFAULT_INCOME_SOURCES
```yaml
table: income_sources
description: Seed common personal income sources
cond: 'WHERE source_name = :source_name AND excluded = false'
data:
  - {source_name: Employer, source_type: salary, active: true}
  - {source_name: Business, source_type: business, active: true}
  - {source_name: Freelance or Contract Work, source_type: freelance, active: true}
  - {source_name: Rental Property, source_type: rental, active: true}
  - {source_name: Investments, source_type: investment, active: true}
  - {source_name: Pension, source_type: pension, active: true}
  - {source_name: Government Benefits, source_type: subsidy, active: true}
  - {source_name: Gifts and Support, source_type: other, active: true}
  - {source_name: Other Income, source_type: other, active: true}
```

Starter accounts have zero balances so the model does not assume a user's real money. Users can rename or deactivate them and add their actual opening balances and institutions.

# FINANCE_TEST_FIXTURES
```yaml
name: FINANCE_TEST_FIXTURES
description: Optional clearly labeled sample records for exercising Personal Finance screens
database: FINANCE
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

These records are intentionally separate from the default starter data. Apply this model-data section only in a development or test FINANCE database. Every sample name starts with `TEST -`; amounts and dates are fabricated.

## FINANCE_TEST_ACCOUNT_AND_TRANSACTIONS
```yaml
table: accounts
description: Add a test account and linked sample transactions
cond: 'WHERE account_name = :account_name AND excluded = false'
data:
  account_name: TEST - Demo Checking
  account_type: bank
  opening_balance: 0
  active: true
  children:
    table: transactions
    cond: 'WHERE description = :description AND account_id = :account_id AND excluded = false'
    data:
      - {transaction_date: '2026-12-20', transaction_type: income, description: 'TEST - Sample income', amount: 25000, account_id: account_id(), status: posted}
      - {transaction_date: '2026-12-21', transaction_type: expense, description: 'TEST - Sample grocery expense', amount: 1250, account_id: account_id(), status: posted}
      - {transaction_date: '2026-12-22', transaction_type: expense, description: 'TEST - Editable draft expense', amount: 800, account_id: account_id(), status: draft}
      - transaction_date: '2026-12-23'
        transaction_type: expense
        description: TEST - Voided sample expense
        amount: 300
        account_id: account_id()
        status: voided
        children:
          table: transaction_voids
          cond: 'WHERE transaction_id = :transaction_id AND void_date = :void_date AND excluded = false'
          data:
            transaction_id: transaction_id()
            void_date: '2026-12-24'
            reason: TEST - Sample transaction entered in error
```

## FINANCE_TEST_BUDGET
```yaml
table: budgets
description: Add a test budget period
cond: 'WHERE budget_name = :budget_name AND excluded = false'
data:
  budget_name: TEST - December 2026 Budget
  period_start: '2026-12-01'
  period_end: '2026-12-31'
  status: active
  notes: Test fixture only; planned amounts are fabricated.
```

## FINANCE_TEST_GOAL_AND_CONTRIBUTIONS
```yaml
table: savings_goals
description: Add a test savings goal and linked contributions
cond: 'WHERE goal_name = :goal_name AND excluded = false'
data:
  goal_name: TEST - Emergency Fund
  target_amount: 100000
  target_date: '2027-12-31'
  status: active
  notes: Test fixture only; target and contributions are fabricated.
  children:
    table: goal_contributions
    cond: 'WHERE savings_goal_id = :savings_goal_id AND contribution_date = :contribution_date AND excluded = false'
    data:
      - {contribution_date: '2026-12-10', amount: 5000, notes: 'TEST - First sample contribution', savings_goal_id: savings_goal_id()}
      - {contribution_date: '2026-12-20', amount: 7500, notes: 'TEST - Second sample contribution', savings_goal_id: savings_goal_id()}
```
