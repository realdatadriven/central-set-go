# Personal Finance

Central Set's Personal Finance application is a responsive, server-rendered finance workspace. It stores finance records in the `FINANCE` application database, renders pages and partials through Central Set's Dynamic UI, reads data through authenticated OData calls embedded in DuckDB SQL, and sends form changes to Central Set's existing CRUD API.

This document covers the implementation and the day-to-day user workflow.

## Contents

- [What is included](#what-is-included)
- [Project files](#project-files)
- [Architecture](#architecture)
- [Setup and model application](#setup-and-model-application)
- [Using the application](#using-the-application)
- [Data and accounting behavior](#data-and-accounting-behavior)
- [Access and operations](#access-and-operations)
- [Troubleshooting](#troubleshooting)
- [Current limitations](#current-limitations)

## What is included

The Dynamic UI has a home overview and a sidebar for these subjects:

| Sidebar section | Records managed |
| --- | --- |
| Overview | Account balances, recent transactions, budget and goal counts |
| Transactions | Income, expenses, and account transfers |
| Accounts and setup | Accounts, categories, and income sources |
| Planning | Budgets, budget allocations, savings goals, and goal contributions |
| Transaction details | Transaction split lines and the void audit |

The account, category, income source, budget, budget allocation, savings goal, goal contribution, transaction, and transaction line views provide create, edit, and delete controls. The void audit is read-only because it represents correction history.

## Project files

| File | Purpose |
| --- | --- |
| [`home.html`](home.html) | Responsive app shell, sidebar, and default overview request |
| [`transactions.html`](transactions.html) | Standalone transactions page shell |
| [`parts/overview.html`](parts/overview.html) | Overview queries and content |
| [`parts/transactions.html`](parts/transactions.html) | Transaction list, search, paging, draft CRUD, and transfers |
| [`parts/accounts.html`](parts/accounts.html) | Account CRUD and computed balances |
| [`parts/categories.html`](parts/categories.html) | Income and expense category CRUD |
| [`parts/income_sources.html`](parts/income_sources.html) | Income source CRUD |
| [`parts/budgets.html`](parts/budgets.html) | Budget period CRUD |
| [`parts/budget_items.html`](parts/budget_items.html) | Budget allocation CRUD |
| [`parts/savings_goals.html`](parts/savings_goals.html) | Savings goal CRUD |
| [`parts/goal_contributions.html`](parts/goal_contributions.html) | Goal contribution CRUD |
| [`parts/transaction_lines.html`](parts/transaction_lines.html) | Transaction split line CRUD |
| [`parts/transaction_voids.html`](parts/transaction_voids.html) | Read-only void audit list |
| [`../../assets/models/finance_model.md`](../../assets/models/finance_model.md) | FINANCE schema and starter/test data declarations |
| [`../../assets/models/dynui_model.md`](../../assets/models/dynui_model.md) | Dynamic UI, page, and partial registrations |

## Architecture

### Page shell and navigation

`/ui/personal-finance` serves `home.html`. The page shell loads `finance_overview` into `#main-content` with `hx-get` and `hx-trigger="load"`. Sidebar buttons request their own partial and replace the same target with `hx-target="#main-content"` and `hx-swap="innerHTML"`. The controls use HTMX 4.0.2 and do not use URL `href` navigation for app sections.

The standalone transactions route is `/ui/personal-finance/transactions`. It is a small shell that requests `finance_transactions` on load.

### Partial rendering

Each partial is registered as an active `ui_partial` record in `dynui_model.md`. Its endpoint is:

```text
GET /ui/personal-finance/partial/{partial_name}
```

For example:

```text
/ui/personal-finance/partial/finance_categories
/ui/personal-finance/partial/finance_transactions?top=25&offset=0
```

The Dynamic UI renderer reads active partial records, extracts fenced `sql` blocks, renders their Go template expressions, executes the SQL with DuckDB, and exposes named results as `.queries.<name>` to the selected partial. Each partial uses distinct query names to avoid collisions.

### Data loading

The partials follow the embedded OData pattern in `ui/saas-v2/dashboard.html`:

1. Install and load DuckDB's `erpl_odata` extension.
2. Create an HTTP bearer secret from `.user.token`, scoped to `.Host`.
3. Attach `{{.Host}}/odata/FINANCE` as the `finance` catalog.
4. Run named SELECT queries against `finance.<table>` and related tables.
5. Render result slices from `.queries` into HTML.

List queries accept `top`, `offset`, and `search` request parameters. The templates validate the numeric paging values, escape apostrophes in search text before inserting it into SQL, sort by `created_at DESC` with the primary key as a tie-breaker, and use `LIMIT` and `OFFSET`. The default page size is 25 and the allowed page size is 1 through 100; the UI offers 10, 25, 50, and 100 rows.

Some queries join related tables to display readable names and populate form selectors. The partials check that query results are slices before ranging over them. If OData returns a query error, the page can show the query error rather than failing the Go template render.

### UI and CRUD

The UI uses DaisyUI and Tailwind's browser CDN build. HTMX 4.0.2 handles partial navigation, search, pagination, and form requests. No separate frontend build step is required.

The partial forms call the existing routes:

| Operation | Request |
| --- | --- |
| Create | `POST /crud/FINANCE/{table}` |
| Update | `PUT /crud/FINANCE/{table}/{id}` |
| Delete | `DELETE /crud/FINANCE/{table}/{id}` |

Central Set handles form-encoded HTMX requests and applies its normal permissions and validation. Successful changes refresh the current list. Related form controls load accounts, categories, budgets, goals, or transactions from named OData queries as appropriate.

## Setup and model application

The application requires a working Central Set installation, a registered and active `FINANCE` application, a working Dynamic UI database, and OData enabled on the server (`ENABLE_ODATA=true`). The signed-in user's session must be valid and have the required read and CRUD permissions on the finance tables.

From the repository root, initialize FINANCE when it has not been created yet:

```bash
./central-set --init --model assets/models/finance_model.md
```

For an existing FINANCE application, apply schema/model changes with:

```bash
./central-set --update --model assets/models/finance_model.md
```

Initialize the UI database from the Dynamic UI model if it has not been initialized yet:

```bash
./central-set --init --model assets/models/dynui_model.md
```

For an existing UI database, apply Dynamic UI declarations with:

```bash
./central-set --update --model assets/models/dynui_model.md
```

Use `--init` for a database that has not been initialized. Use `--update` for an existing database. The model commands need the same environment and database configuration as the running Central Set instance. Confirm that the UI and `FINANCE` application are active after applying the models.

### Starter records and test fixtures

`FINANCE_DEFAULT_DATA` declares zero-balance starter accounts, common income/expense categories, and income sources. Starter accounts do not include an assumed real-world balance; users should enter their actual opening balance and optional opening date.

`FINANCE_TEST_FIXTURES` declares fabricated records prefixed with `TEST -`, including transactions, a budget, a savings goal, contributions, and a void audit record. **That fixture declaration currently lives in the same `finance_model.md` file as the production schema and defaults. Review or disable that section before applying the full model to a production database.** Keep it enabled only in development or test environments.

## Using the application

### First-time setup

1. Open `/ui/personal-finance` and sign in.
2. Review or rename the starter accounts, then set each real opening balance. Set an opening date if only transactions from that date onward should affect the displayed balance.
3. Review the seeded categories and income sources; deactivate or rename entries that do not fit.
4. Add missing accounts, categories, or income sources before entering transactions that refer to them.

### Income and expenses

Use **Transactions → Add income or expense**. Enter a date, transaction type, description, whole-CVE amount, account, and optional category or income source. The form creates the transaction as a `draft`.

Draft transactions can be edited or deleted from the row actions. The current UI does not provide a post button for ordinary income or expense drafts, so they remain drafts and do not affect account balances until an authorized workflow sets their status to `posted`. Posted transactions are locked in the current UI; correct posted activity through a void and replacement process rather than editing the posted row.

### Moving money between accounts

Use **Transactions → Move money between accounts**. Select distinct source and destination accounts, a positive whole-CVE amount, date, and note. The UI creates one `posted` transaction with:

- `account_id`: account being debited
- `destination_account_id`: account being credited
- `amount`: equal on both sides
- `transaction_type`: `transfer`

The account balance query derives a negative movement on the source and an equal positive movement on the destination. The transfer therefore nets to zero across the two accounts. Transfers are posted immediately and are locked from editing/deletion in the current transaction list.

### Categories and income sources

Use the **Accounts and setup** section to add, update, deactivate, or delete categories and income sources. Categories have an income/expense type and may have an optional parent category. Income sources have a name and optional source type. Existing transaction references may prevent deleting a referenced record; deactivate it instead when Central Set's database constraints reject the deletion.

### Budgets and allocations

Create a budget with a name, start/end dates, and status. Add budget allocations by selecting a budget and an expense category and entering a planned amount in CVE. Allocations are separate records in `budget_items`.

### Savings goals and contributions

Create a savings goal with a target amount and optional target date or dedicated account. Add goal contributions separately. A contribution can optionally reference a posted transaction, but the current UI does not automatically create or reconcile a contribution when a transfer is recorded.

### Transaction splits

Use **Transaction splits** to add category-level lines to a transaction. Each line stores a transaction, category, optional line description, and amount. The current UI does not verify that split line amounts add up to the parent transaction amount; reconcile those amounts manually.

### Void audit

**Void audit** lists transaction void records and is intentionally read-only. It does not currently provide a control to void a posted transaction or create a replacement. Posted transaction correction is therefore a separate operational workflow and must preserve the transaction and audit relationship in the FINANCE data.

## Data and accounting behavior

- All monetary amounts are integer CVE; the UI does not accept fractional CVE.
- `transactions.status` uses `draft`, `posted`, or `voided`.
- Only posted income, expense, and transfer transactions affect computed account balances. Drafts are excluded.
- Account balance is opening balance plus posted movements on/after the account's optional opening date.
- Income credits the selected account; expense debits it.
- Transfers use a single row with source and destination accounts, then the balance query derives both ledger legs.
- Budget periods, budget allocations, goals, contributions, transaction splits, and void audit entries are separate tables in the `FINANCE` model.
- The overview displays configured budget and goal counts. Its savings progress bar is currently a placeholder and does not calculate progress from contributions.

## Access and operations

- Serve the UI over the configured Central Set base URL so `.Host` points to the same reachable server used by the DuckDB OData attachment.
- Keep `ENABLE_ODATA=true` for these embedded OData queries.
- Grant the signed-in role read access to the FINANCE tables used by the partial queries and CRUD access to the tables it should manage. The partial renderer executes SQL blocks for active partials while preparing a partial response, so a missing permission or unavailable table in a related query can surface as a partial data error.
- Apply schema and Dynamic UI model updates through the same environment used by the app. Keep model application repeatable and review any active seed data before applying it to a production database.
- Keep sample fixture data out of production. The fixture names begin with `TEST -`, but those names are not a production safeguard.
- For database backups, include the FINANCE database alongside ADMIN and UI databases; finance records are stored in the FINANCE app database rather than in page templates.

## Troubleshooting

### “No value array found in OData response”

The DuckDB OData extension expected a normal OData response containing a `value` array but received a different response, commonly an OData error object. An empty table should still return an empty array; this message does not by itself mean there are simply no accounts.

Check:

1. `ENABLE_ODATA=true` in the running server environment.
2. The FINANCE model has been initialized/applied and the required table exists in the registered FINANCE app.
3. The current user's token is valid and has read access to the queried table and related tables.
4. The configured base URL resolves back to this Central Set server from the process executing DuckDB.
5. The query's alert text or server logs for the failing table/query.

### A partial renders a query error alert

Check the specific table, OData permissions, model registration, and related lookup queries. For example, transaction forms need readable accounts, categories, and income sources. Account balance queries also read transactions.

### A CRUD request returns an error

The form response is placed in the feedback area. Check required fields, foreign-key selections, permissions for the requested operation, and whether another record still references the row being deleted.

### A date input appears blank during editing

The form date fields use Sprig's `date` helper to render HTML's required `YYYY-MM-DD` date value. The visible list uses Go's reference-time layouts, such as `06/01/02 15:04` for year/month/day and hour/minute. Confirm that the OData driver returned a date/time value the helper can parse.

## Current limitations

- The void audit is read-only; the UI does not yet implement the atomic void-and-replacement workflow.
- Posted transactions cannot be edited or deleted from this UI.
- Goal progress is not calculated in the overview yet.
- Transaction split totals are not checked against the parent transaction amount.
- Goal contributions are not automatically created from transfers.
- Table-level access and referential integrity are enforced by Central Set and the configured database, so some delete actions can be rejected when related data exists.
