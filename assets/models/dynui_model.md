<!-- markdownlint-disable MD022 -->
<!-- markdownlint-disable MD025 -->
<!-- markdownlint-disable MD031 -->
<!-- markdownlint-disable MD012 -->
<!-- markdownlint-disable MD047 -->

# UI_MODEL
```yaml
name: UI
description: Database-backed template websites, pages, partials, assets and C7 OData to be avaliable for the templates
runs_as: MODEL
database: UI
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
create_all: checkfirst
update_table_metadata: true
active: true
cs_app:
  Dashboards:
    menu_icon: document-report
    menu_order: 1
    active: true
    menu_config: '{"label": "dashboard","tooltip": "dashboard_desc","load_items": {"table": "dashboard","tables": ["dashboard"]}}'
    tables:
      - dashboard
  UI:
    menu_icon: paint-brush
    menu_order: 8
    active: true
    tables:
      - ui
      - {table: ui_partial, active: false}
      - {table: ui_partial_data, active: false}
      - {table: ui_page, active: false}
      - {table: ui_page_data, active: false}
      - {table: ui_page_partial, active: false}
      - {table: ui_asset, active: false}
```

## DASHBOARD
```yaml
table: dashboard
comment: Dashboards
columns:
  dashboard_id:   { type: integer, pk: true, autoincrement: true, comment: "Dashboard ID" }
  dashboard:      { type: varchar, len: 200, comment: "Dashboard", form_display: true, table_display: true, form_size: 8, order: 1 }
  dashboard_desc: { type: text, comment: "Description", form_display: true, table_display: true, form_long_text: true, form_size: 12, order: 4 }
  dashboard_conf: { type: text, nullable: false, comment: "Conf / Params", form_display: true, form_long_text: true, form_code: markdown, order: 5 }
  order:          { type: integer, comment: "Order", form_display: true, table_display: true, form_size: 2, order: 2 }
  active:         { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, order: 3 }
  user_id:        { type: integer, comment: "User ID" }
  app_id:         { type: integer, comment: "App ID" }
  created_at:     { type: datetime, comment: "Created at" }
  updated_at:     { type: datetime, comment: "Updated at" }
  excluded:       { type: boolean, default: false, comment: "Excluded" }
form_layout:
  tabs_steps: tabs
  form_in_popup: false
  size: 9
table_layout:
  default_order: [{field: order, order: ASC}]
table_extra_options:
  - { component: EvidenceDash, label: dashboard, intercept_r: true, size: 12 }
```

## UI
```yaml
table: ui
comment: Dynamic Website
tooltip: A website served below /ui/{page}
columns:
  ui_id:            { type: integer, pk: true, autoincrement: true, comment: "UI ID" }
  ui_name:          { type: varchar, len: 200, nullable: false, comment: "Website Name", form_display: true, table_display: true, form_size: 5, order: 1 }
  ui_slug:          { type: varchar, len: 100, unique: true, nullable: false, comment: "URL Slug", form_display: true, table_display: true, form_size: 3, order: 2, form_regex_val: "^[a-z][a-z0-9-]*$", form_val_msg: "Use lowercase letters, numbers and hyphens; begin with a letter." }
  ui_desc:          { type: text, comment: "Description", form_display: true, table_display: true, form_long_text: true, order: 5 }
  default_locale:   { type: varchar, len: 10, default: "en", comment: "Default Locale", form_display: true, table_display: true, form_size: 2, form_order: 3 }
#  database:         { type: varchar, len: 50, default: "en", comment: "Database", form_display: true, table_display: true, form_size: 3, order: 4 }
  active:           { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, form_order: 4 }
  user_id:          { type: integer, comment: "User ID" }
  app_id:           { type: integer, comment: "App ID" }
  created_at:       { type: datetime, comment: "Created At" }
  updated_at:       { type: datetime, comment: "Updated At" }
  excluded:         { type: boolean, default: false, comment: "Excluded" }
form_layout:
  tabs_steps: tabs
  form_in_popup: false
  size: 9
  allow_in_subform: {ui_page: true, ui_partial: true, ui_asset: true}
#  tabs_steps_conf: [{label: Website, fields: [ui_slug, ui_name, ui_desc, default_locale, active]}]
table_layout:
  default_order: [{field: ui_id, order: DESC}]
```

## UI_PARTIAL
```yaml
table: ui_partial
comment: UI Partial
tooltip: Reusable Go HTML templates. Every active partial for the selected UI is parsed with the page template before rendering.
columns:
  ui_partial_id:     { type: integer, pk: true, autoincrement: true, comment: "Partial ID" }
  ui_partial:        { type: varchar, len: 150, nullable: false, comment: "Partial Name", form_display: true, table_display: true, form_size: 7, order: 2, form_regex_val: "^[a-z][a-z0-9_-]*$", form_val_msg: "Use lowercase letters, numbers, underscores and hyphens." }
  ui_partial_desc:   { type: text, comment: "Partial Description", form_display: true, table_display: true, form_long_text: true, order: 4 }
  partial_template:  { type: text, nullable: false, comment: "Partial Template", form_display: true, form_long_text: true, form_code: html, order: 5}
  active:            { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, form_order: 3 }
  ui_id:             { type: integer, fk: "ui.ui_id", nullable: false, comment: "Website", form_display: true, table_display: true, form_size: 3, order: 1 }
  user_id:           { type: integer, comment: "User ID" }
  app_id:            { type: integer, comment: "App ID" }
  created_at:        { type: datetime, comment: "Created At" }
  updated_at:        { type: datetime, comment: "Updated At" }
  excluded:          { type: boolean, default: false, comment: "Excluded" }
form_layout:
  tabs_steps: tabs
  form_in_popup: false
  size: 9
  allow_in_subform: {ui_partial_data: true}
  tabs_steps_conf:
    - {label: Partial, fields: [ui, ui_partial, ui_partial_desc, active]}
    - {label: Template, fields: [partial_template]}
table_layout:
  default_order: [{field: ui_partial_id, order: ASC}]
```

## UI_PARTIAL_DATA
```yaml
table: ui_partial_data
comment: UI Partial Data
tooltip: Named data pulled from C7 OData path and made available to its partial template.
columns:
  ui_partial_data_id:   { type: integer, pk: true, autoincrement: true, comment: "Partial Data ID" }
  ui_partial_data:      { type: varchar, len: 100, nullable: false, comment: "Data Name", form_display: true, table_display: true, form_size: 6, order: 3, form_regex_val: "^[A-Za-z_][A-Za-z0-9_]*$", form_val_msg: "Must not begin with a number; use letters, numbers and underscores." }
  ui_partial_data_desc: { type: text, comment: "Data Description", form_display: true, form_long_text: true, form_code: text, table_display: true, form_size: 12, order: 7 }
  odata_path:           { type: text, nullable: false, comment: "OData Path", form_display: true, table_display: true, form_size: 8, order: 6 }
  single_row_obj:       { type: boolean, default: false, comment: "Single Row", form_display: true, table_display: true, form_size: 2, form_order: 5 }
  active:               { type: boolean, default: true, comment: "Active", table_display: true, form_display: true, form_size: 2, form_order: 4 }
  ui_partial_id:        { type: integer, fk: "ui_partial.ui_partial_id", nullable: false, comment: "Partial", form_display: true, table_display: true, form_size: 3, order: 2 }
  ui_id:                { type: integer, fk: "ui.ui_id", nullable: false, comment: "Website", form_display: true, table_display: true, form_size: 3, order: 1 }
  user_id:              { type: integer, comment: "User ID" }
  app_id:               { type: integer, comment: "App ID" }
  created_at:           { type: datetime, comment: "Created At" }
  updated_at:           { type: datetime, comment: "Updated At" }
  excluded:             { type: boolean, default: false, comment: "Excluded" }
form_layout:
  size: 6
table_layout:
  default_order: [{field: ui_partial_data_id, order: ASC}]
```

## UI_PAGE
```yaml
table: ui_page
comment: UI Page
tooltip: A page template parsed with the active partials for its website.
columns:
  ui_page_id:       { type: integer, pk: true, autoincrement: true, comment: "Page ID" }
  page_key:         { type: varchar, len: 150, nullable: false, comment: "Page Key", form_display: true, table_display: true, form_size: 3, order: 2, form_regex_val: "^[a-z][a-z0-9_-]*$", form_val_msg: "Use lowercase letters, numbers, underscores and hyphens." }
  page_title:       { type: varchar, len: 255, nullable: false, comment: "Title", form_display: true, table_display: true, form_size: 4, order: 3 }
  meta_description: { type: text, comment: "SEO Description", form_display: true, form_long_text: false, order: 6, form_size: 8 }
  page_template:    { type: text, nullable: false, comment: "Page Template", form_display: true, form_long_text: true, form_code: html, order: 10 }
  response_tmpl:    { type: text, comment: "Response Template", form_display: true, form_long_text: true, form_code: html, order: 11 }
  cache_seconds:    { type: integer, default: 0, comment: "Public Cache Seconds", form_display: true, table_display: true, form_size: 2, order: 7 }
  default_page:     { type: boolean, default: true, comment: "Default Page", form_display: true, table_display: true, form_size: 2, order: 8 }
  login_required:   { type: boolean, default: false, comment: "Requires Login", form_display: true, table_display: true, form_size: 2, order: 9 }
  active:           { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, form_order: 4 }
  ui_id:            { type: integer, fk: "ui.ui_id", nullable: false, comment: "Website", form_display: true, table_display: true, form_size: 3, order: 1 }
  user_id:          { type: integer, comment: "User ID" }
  app_id:           { type: integer, comment: "App ID" }
  created_at:       { type: datetime, comment: "Created At" }
  updated_at:       { type: datetime, comment: "Updated At" }
  excluded:         { type: boolean, default: false, comment: "Excluded" }
form_layout:
  tabs_steps: tabs
  form_in_popup: false
  size: 9
  allow_in_subform: {ui_page_data: true, ui_page_partial: true}
  tabs_steps_conf:
    - {label: Page, fields: [ui, page_key, page_title, meta_description, cache_seconds, default_page, login_required, active]}
    - {label: Template, fields: [page_template]}
    - {label: Response Template, fields: [response_tmpl]}
table_layout:
  default_order: [{field: ui_page_id, order: DESC}]
```

## UI_PAGE_DATA
```yaml
table: ui_page_data
comment: UI Page Data
tooltip: Named data pulled from C7 OData path and made available to its page template.
columns:
  ui_page_data_id:   { type: integer, pk: true, autoincrement: true, comment: "Page Data ID" }
  ui_page_data:      { type: varchar, len: 100, nullable: false, comment: "Data Name", form_display: true, table_display: true, form_size: 4, order: 3, form_regex_val: "^[A-Za-z_][A-Za-z0-9_]*$", form_val_msg: "Must not begin with a number; use letters, numbers and underscores." }
  ui_page_data_desc: { type: text, comment: "Data Description", form_display: true, form_long_text: true, form_code: text, table_display: true, form_size: 12, order: 7 }
  odata_path:        { type: text, nullable: false, comment: "OData Path", form_display: true, table_display: true, form_size: 10, order: 5 }
  single_row_obj:    { type: boolean, default: false, comment: "Single Row Object", form_display: true, table_display: true, form_size: 3, order: 6 }
  active:            { type: boolean, default: true, comment: "Active", table_display: true, form_display: true, form_size: 2, order: 4 }
  ui_page_id:        { type: integer, fk: "ui_page.ui_page_id", nullable: false, comment: "Page", form_display: true, table_display: true, form_size: 3, order: 2 }
  ui_id:             { type: integer, fk: "ui.ui_id", nullable: false, comment: "Website", form_display: true, table_display: true, form_size: 3, order: 1 }
  user_id:           { type: integer, comment: "User ID" }
  app_id:            { type: integer, comment: "App ID" }
  created_at:        { type: datetime, comment: "Created At" }
  updated_at:        { type: datetime, comment: "Updated At" }
  excluded:          { type: boolean, default: false, comment: "Excluded" }
form_layout:
  size: 6
table_layout:
  default_order: [{field: ui_page_data_id, order: ASC}]
```

## UI_PAGE_PARTIAL
```yaml
table: ui_page_partial
comment: UI Page Partial
tooltip: Partial to be available to the page
columns:
  ui_page_partial_id: { type: integer, pk: true, autoincrement: true, comment: "Page Partial ID" }
  ui_page_partial:    { type: varchar, len: 100, nullable: false, comment: "Page Partial", form_display: true, table_display: true, form_size: 9, order: 4 }
  active:             { type: boolean, default: true, comment: "Active", table_display: true, form_display: true, form_size: 3, order: 5 }
  ui_partial_id:      { type: integer, fk: "ui_partial.ui_partial_id", nullable: false, comment: "Partial", form_display: true, table_display: true, form_size: 4, order: 3 }
  ui_page_id:         { type: integer, fk: "ui_page.ui_page_id", nullable: false, comment: "Page", form_display: true, table_display: true, form_size: 4, order: 2 }
  ui_id:              { type: integer, fk: "ui.ui_id", nullable: false, comment: "Website", form_display: true, table_display: true, form_size: 4, order: 1 }
  user_id:            { type: integer, comment: "User ID" }
  app_id:             { type: integer, comment: "App ID" }
  created_at:         { type: datetime, comment: "Created At" }
  updated_at:         { type: datetime, comment: "Updated At" }
  excluded:           { type: boolean, default: false, comment: "Excluded" }
form_layout:
  size: 5
table_layout:
  default_order: [{field: ui_page_partial_id, order: ASC}]
```

## UI_ASSET
```yaml
table: ui_asset
comment: UI Asset
tooltip: Store UTF-8 assets directly or binary assets as base64 text. The content is database-backed, not a filesystem path.
columns:
  ui_asset_id:      { type: integer, pk: true, autoincrement: true, comment: "Asset ID" }
  asset_path:       { type: varchar, len: 500, nullable: false, comment: "Relative Asset Path", form_display: true, table_display: true, form_size: 5, order: 2 }
  mime_type:        { type: varchar, len: 150, nullable: false, comment: "MIME Type", form_display: true, table_display: true, form_size: 3, order: 3 }
  content_encoding: { type: varchar, len: 20, default: "utf-8", nullable: false, comment: "Encoding", form_display: true, table_display: true, form_size: 3, order: 5 }
  asset_content:    { type: text, nullable: false, comment: "Content", form_display: true, form_long_text: true, form_code: text, order: 8 }
  checksum:         { type: varchar, len: 128, comment: "Content Checksum", form_display: true, table_display: true, form_size: 3, order: 6 }
  cache_seconds:    { type: integer, default: 86400, comment: "Cache Seconds", form_display: true, table_display: true, form_size: 3, order: 7 }
  active:           { type: boolean, default: true, comment: "Active", form_display: true, table_display: true, form_size: 2, order: 4 }
  ui_id:            { type: integer, fk: "ui.ui_id", nullable: false, comment: "Website", form_display: true, table_display: true, form_size: 2, order: 1 }
  user_id:          { type: integer, comment: "User ID" }
  app_id:           { type: integer, comment: "App ID" }
  created_at:       { type: datetime, comment: "Created At" }
  updated_at:       { type: datetime, comment: "Updated At" }
  excluded:         { type: boolean, default: false, comment: "Excluded" }
form_layout:
  tabs_steps: tabs
  size: 9
  tabs_steps_conf:
    - {label: Asset, fields: [ui_id, asset_path, mime_type, content_encoding, checksum, cache_seconds, active]}
    - {label: Content, fields: [asset_content]}
table_layout:
  default_order: [{field: asset_path, order: ASC}]
```

# UI_DATA
```yaml
name: UI_DATA
description: RealDataDriven consulting + SaaS landing page (DaisyUI + htmx)
database: UI
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

## UI_RDD
```yaml
table: ui
description: Add the RealDataDriven consulting website
cond: 'WHERE ui_slug = :ui_slug AND excluded = false'
data:
  ui_id: 1
  ui_slug: rdd
  ui_name: RealDataDriven
  ui_desc: Data engineering consulting - ETL/ELT/Reverse ETL, warehouses, lakehouses, and open-source-backed SaaS
  default_locale: en
  active: true
```

## UI_RDD_CLOUD
```yaml
table: ui
description: Add the RealDataDriven C7 Cloud UI as a separate website
cond: 'WHERE ui_slug = :ui_slug AND excluded = false'
data:
  ui_id: 5
  ui_slug: rdd-cloud
  ui_name: RealDataDriven Cloud
  ui_desc: C7 Dynamic UI SaaS and data engineering consulting, using the DaisyUI and HTMX design
  default_locale: en
  active: true
```

## UI_PARTIAL_HEADER
```yaml
table: ui_partial
description: Add the RealDataDriven header/navbar partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 1
  ui_id: 1
  ui_partial: header
  ui_partial_desc: Sticky navbar with brand and section links
  partial_template: FileContent(ui/parts/header.html)
  active: true
```

## UI_PARTIAL_FOOTER
```yaml
table: ui_partial
description: Add the RealDataDriven footer partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 2
  ui_id: 1
  ui_partial: footer
  ui_partial_desc: Footer with open-source links and copyright
  partial_template: FileContent(ui/parts/footer.html)
  active: true
```

## UI_PARTIAL_CRUD
```yaml
table: ui_partial
description: Add the RealDataDriven CRUD partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 3
  ui_id: 1
  ui_partial: crud
  ui_partial_desc: Crud with open-source links and copyright
  partial_template: FileContent(ui/parts/general_crud.html)
  active: true
  children:
    table: ui_partial_data
    data:
      ui_partial_data: crud_data
      ui_partial_data_desc: CRUD Data
      odata_path: |
        {{.PathParams.db}}/{{.PathParams.table}}?
          {{if .PathParams.select}}&$select={{.PathParams.select}}{{end}}
          {{if .PathParams.filter}}&$filter={{.PathParams.filter}}{{end}}
          {{if .PathParams.top}}&$top={{.PathParams.top}}{{end}}
          {{if .PathParams.skip}}&$skip={{.PathParams.skip}}{{end}}
          {{if .PathParams.search}}&$search={{.PathParams.search}}{{end}}
          {{if .PathParams.orderby}}&$orderby={{.PathParams.orderby}}{{end}}
          {{if .PathParams.schema}}&$schema={{.PathParams.schema}}{{end}}
          {{if .PathParams.format}}&$format={{.PathParams.format}}{{end}}
      ui_partial_id: ui_partial_id()
      ui_id: ui_id()
```

## UI_PARTIAL_CRUD_FORM
```yaml
table: ui_partial
description: Add the RealDataDriven CRUD Form  partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 4
  ui_id: 1
  ui_partial: form
  ui_partial_desc: Crud Form with open-source links and copyright
  partial_template: FileContent(ui/parts/general_crud_form.html)
  active: true
  children:
    table: ui_partial_data
    data:
      ui_partial_data: form_data
      ui_partial_data_desc: Form Data
      odata_path: '{{.PathParams.db}}/{{.PathParams.table}}?$filter={{.PathParams.filter}}&$schema=true'
      ui_partial_id: ui_partial_id()
      ui_id: ui_id()
```

## UI_PAGE_HOME
```yaml
table: ui_page
description: Add the RealDataDriven landing page (default page)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_page_id: 1
  ui_id: 1
  page_key: home
  page_title: RealDataDriven - Data Engineering Consulting
  meta_description: ETL/ELT/Reverse ETL, data warehouses, lakes and lakehouses, and spreadsheet-replacing data-entry apps - built on our own open-source stack, etlx and central-set-go.
  page_template: FileContent(ui/landing.html)
  cache_seconds: 60
  default_page: true
  active: true
```

## UI_PAGE_DASH
```yaml
table: ui_page
description: Add the RealDataDriven Dashboard
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 1
  page_key: dashboard
  page_title: RealDataDriven - Data Engineering Consulting
  meta_description: ETL/ELT/Reverse ETL, data warehouses, lakes and lakehouses, and spreadsheet-replacing data-entry apps - built on our own open-source stack, etlx and central-set-go.
  page_template: FileContent(ui/dashboard.html)
  cache_seconds: 60
  default_page: true
  active: true
```

## UI_PAGE_LOGIN
```yaml
table: ui_page
description: Add the login page (page_key "login" -> GET /ui/rdd/login)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 1
  page_key: login
  page_title: Log in - RealDataDriven
  meta_description: Log in to your RealDataDriven account
  page_template: FileContent(ui/auth/design-2-login.html)
  response_tmpl: |
    <div role="alert"
        class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
        <span>{{ .msg }}</span>
    </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_SIGNUP
```yaml
table: ui_page
description: Add the signup page (page_key "signup" -> GET /ui/rdd/signup)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 1
  page_key: signup
  page_title: Sign Up - RealDataDriven
  meta_description: Sign Up to your RealDataDriven account
  page_template: FileContent(ui/auth/design-2-signup.html)
  response_tmpl: |
    <div role="alert"
        class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
        <span>{{ .msg }}</span>
    </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_RESET_PASSWORD
```yaml
table: ui_page
description: Add the reset-password page (page_key "reset-password" -> GET /ui/rdd/reset-password)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 1
  page_key: reset-password
  page_title: Reset Password - RealDataDriven
  meta_description: Reset Password to your RealDataDriven account
  page_template: FileContent(ui/auth/design-2-password-reset.html)
  response_tmpl: |
    <div role="alert"
        class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
        <span>{{ .msg }}</span>
    </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_RECOVER_PASSWORD
```yaml
table: ui_page
description: Add the password-recovery page (page_key "password-recovery" -> GET /ui/rdd/password-recovery)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 1
  page_key: password-recovery
  page_title: Recover Password - RealDataDriven
  meta_description: Recover Password to your RealDataDriven account
  page_template: FileContent(ui/auth/design-2-recovery.html)
  response_tmpl: |
    {{if .success}}
      <div class="alert alert-soft alert-success mb-4">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" class="size-4">
          <polyline points="4 11 8 15 16 5" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="3"></polyline>
        </svg>
        <span>Recovery email sent successfully</span>
      </div>
    {{else}}
      <div role="alert"
          class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
          <span>{{ .msg }}</span>
      </div>
    {{end}}
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_ALTER_PASSWORD
```yaml
table: ui_page
description: Add the alter-password page (page_key "alter-password" -> GET /ui/rdd/alter-password)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 1
  page_key: alter-password
  page_title: Alter Password - RealDataDriven
  meta_description: Alter Password to your RealDataDriven account
  page_template: FileContent(ui/auth/design-2-alter-password.html)
  response_tmpl: |
      <div role="alert"
          class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
          <span>{{ .msg }}</span>
      </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_TWO_FACTOR
```yaml
table: ui_page
description: Add the two-factor page (page_key "two-factor" -> GET /ui/rdd/two-factor)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 1
  page_key: two-factor
  page_title: Two Factor - RealDataDriven
  meta_description: Two Factor to your RealDataDriven account
  page_template: FileContent(ui/auth/design-2-two-factor-code.html)
  response_tmpl: |
      <div role="alert"
          class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
          <span>{{ .msg }}</span>
      </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_HOME_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud landing page
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: home
  page_title: RealDataDriven Cloud - Data Engineering Consulting
  meta_description: Configuration-driven ETLX data pipelines and Central Set (C7) data apps, with governance, observability, automation, APIs, Arrow Flight and consulting.
  page_template: FileContent(ui/saas-v2/landing.html)
  cache_seconds: 60
  default_page: true
  active: true
```

## UI_PAGE_DASH_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud dashboard
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: dashboard
  page_title: Your Instances - RealDataDriven Cloud
  meta_description: Manage your Central-Set-Go demo and service instances.
  page_template: FileContent(ui/saas-v2/dashboard.html)
  response_tmpl: |
    {{- if kindIs "slice" .data -}}
      {{- if gt (len .data) 0 -}}
        {{- range .data -}}
    <dl class="grid gap-3 rounded-xl border border-base-300 bg-base-100 p-4 text-sm sm:grid-cols-2">
      <div><dt class="text-base-content/50">Instance</dt><dd class="font-semibold">{{.subscription}}</dd></div>
      <div><dt class="text-base-content/50">Tenant</dt><dd class="font-semibold">{{.tenant_id}}</dd></div>
      <div><dt class="text-base-content/50">Product plan</dt><dd class="font-semibold">{{.plan_id}}</dd></div>
      <div><dt class="text-base-content/50">Status</dt><dd class="font-semibold">{{.status}}</dd></div>
      <div><dt class="text-base-content/50">Deployed</dt><dd class="font-semibold">{{.deployed}}</dd></div>
      {{if .tf_public_dns}}<div><dt class="text-base-content/50">Public DNS</dt><dd class="break-all font-semibold">{{.tf_public_dns}}</dd></div>{{end}}
      {{if .tf_public_ip}}<div><dt class="text-base-content/50">Public IP</dt><dd class="font-semibold">{{.tf_public_ip}}</dd></div>{{end}}
      {{if .server_status}}<div class="sm:col-span-2"><dt class="text-base-content/50">Latest service status</dt><dd><pre class="mt-1 whitespace-pre-wrap rounded-lg bg-base-200 p-3">{{.server_status}}</pre></dd></div>{{end}}
      {{if .tf_err_msg}}<div class="sm:col-span-2"><dt class="text-base-content/50">Deployment message</dt><dd class="mt-1 text-warning">{{.tf_err_msg}}</dd></div>{{end}}
    </dl>
        {{- end -}}
      {{- else -}}
    <div role="alert" class="alert alert-warning">No subscription details were found.</div>
      {{- end -}}
    {{- else -}}
    <div role="alert" class="alert {{if .success}}alert-success{{else}}alert-error{{end}}"><span>{{default "Request completed." .msg}}</span></div>
    {{with .data}}
      {{if .server_status}}<pre class="mt-3 max-h-72 overflow-auto whitespace-pre-wrap rounded-xl border border-base-300 bg-base-200 p-4 text-xs">{{.server_status}}</pre>{{end}}
      {{if .server_logs}}<pre class="mt-3 max-h-96 overflow-auto whitespace-pre-wrap rounded-xl border border-base-300 bg-base-200 p-4 text-xs">{{.server_logs}}</pre>{{end}}
    {{end}}
    {{- end -}}
  cache_seconds: 0
  login_required: true
  default_page: false
  active: true
```

## UI_PAGE_LOGIN_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud login page
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: login
  page_title: Log in - RealDataDriven Cloud
  meta_description: Log in to your RealDataDriven Cloud account
  page_template: FileContent(ui/saas-v2/login.html)
  response_tmpl: |
    <div role="alert"
        class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
        <span>{{ .msg }}</span>
    </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_SIGNUP_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud signup page
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: signup
  page_title: Sign Up - RealDataDriven Cloud
  meta_description: Create a RealDataDriven Cloud account
  page_template: FileContent(ui/saas-v2/signup.html)
  response_tmpl: |
    <div role="alert"
        class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
        <span>{{ .msg }}</span>
    </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_RESET_PASSWORD_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud password reset page
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: reset-password
  page_title: Reset Password - RealDataDriven Cloud
  meta_description: Reset your RealDataDriven Cloud account password
  page_template: FileContent(ui/saas-v2/password-reset.html)
  response_tmpl: |
    <div role="alert"
        class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
        <span>{{ .msg }}</span>
    </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_RECOVER_PASSWORD_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud password recovery page
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: password-recovery
  page_title: Recover Password - RealDataDriven Cloud
  meta_description: Recover your RealDataDriven Cloud account password
  page_template: FileContent(ui/saas-v2/password-recovery.html)
  response_tmpl: |
    {{if .success}}
      <div class="alert alert-soft alert-success mb-4">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" class="size-4">
          <polyline points="4 11 8 15 16 5" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="3"></polyline>
        </svg>
        <span>Recovery email sent successfully</span>
      </div>
    {{else}}
      <div role="alert"
          class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
          <span>{{ .msg }}</span>
      </div>
    {{end}}
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_ALTER_PASSWORD_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud password change page
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: alter-password
  page_title: Alter Password - RealDataDriven Cloud
  meta_description: Change your RealDataDriven Cloud account password
  page_template: FileContent(ui/saas-v2/alter-password.html)
  response_tmpl: |
      <div role="alert"
          class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
          <span>{{ .msg }}</span>
      </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_PAGE_TWO_FACTOR_CLOUD
```yaml
table: ui_page
description: Add the RealDataDriven Cloud two-factor page
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_id: 5
  page_key: two-factor
  page_title: Two Factor - RealDataDriven Cloud
  meta_description: Verify your RealDataDriven Cloud account
  page_template: FileContent(ui/saas-v2/two-factor-code.html)
  response_tmpl: |
      <div role="alert"
          class="alert {{ if .success }}alert-success{{ else }}alert-error{{ end }}">
          <span>{{ .msg }}</span>
      </div>
  cache_seconds: 0
  default_page: false
  active: true
```

## UI_ASSET_EX
```yaml
table: ui_asset
description: Add the ui asset example
cond: 'WHERE ui_id = :ui_id AND asset_path = :asset_path AND excluded = false'
data:
  - asset_path:       logo.svg
    mime_type:        MimeType(assets/static/img/logo.svg)
    content_encoding: utf-8
    asset_content:    FileContent(assets/static/img/logo.svg)
    active:           true
    ui_id:            1
  - asset_path:       logo.png
    mime_type:        MimeType(assets/static/img/icon.png)
    content_encoding: base64
    asset_content:    Base64(assets/static/img/icon.png)
    active:           true
    ui_id:            1
```

<!-- UI STORE -->
# STORE_UI_DATA
```yaml
name: STORE_UI_DATA
description: Online Store UI Demo (Tailwind + htmx + C7 DynUI)
database: UI
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

## STORE_UI
```yaml
table: ui
description: Online Store website
cond: 'WHERE ui_slug = :ui_slug AND excluded = false'
data:
  ui_id: 2
  ui_slug: store
  ui_name: RealDataDriven
  ui_desc: Data engineering consulting - ETL/ELT/Reverse ETL, warehouses, lakehouses, and open-source-backed SaaS
  default_locale: en
  active: true
```

## STORE_UI_PARTIAL_HEAD
```yaml
table: ui_partial
description: Add Online Store head partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 21
  ui_id: 2
  ui_partial: store_head
  ui_partial_desc: Add Online Store Head Script And Styles
  partial_template: FileContent(ui/store/parts/head.html)
  active: true
```

## STORE_UI_PARTIAL_HEADER
```yaml
table: ui_partial
description: Add Online Store header/navbar partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 22
  ui_id: 2
  ui_partial: store_header
  ui_partial_desc: Add Online Store Header partial
  partial_template: FileContent(ui/store/parts/header.html)
  active: true
```

## STORE_UI_PARTIAL_FOOTER
```yaml
table: ui_partial
description: Add Online Store footer partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 23
  ui_id: 2
  ui_partial: store_footer
  ui_partial_desc: Footer with links and copyright
  partial_template: FileContent(ui/store/parts/footer.html)
  active: true
```

## STORE_UI_PARTIAL_BOTTOM_NAV
```yaml
table: ui_partial
description: Add Online Store footer partial
cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
data:
  ui_partial_id: 24
  ui_id: 2
  ui_partial: store_bottom_nav
  ui_partial_desc: Add Online Store bottom nav partial
  partial_template: FileContent(ui/store/parts/bottom-nav.html)
  active: true
```

## STORE_UI_PAGE_HOME
```yaml
table: ui_page
description: Add Online Store home page (default page)
cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
data:
  ui_page_id: 21
  ui_id: 2
  page_key: home
  page_title: Online Store
  meta_description: Online Store
  page_template: FileContent(ui/store/home.html)
  cache_seconds: 60
  default_page: true
  active: true
  children:
    - table: ui_page_data
      cond: 'WHERE ui_id = :ui_id AND ui_page_id = :ui_page_id and ui_page_data = :ui_page_data'
      data:
        ui_page_data: store_data
        ui_page_data_desc: Sore Data
        odata_path: store/store?$filter=store_id eq {{.PathParams.id}}
        single_row_obj: true
        ui_page_id: ui_page_id()
        ui_id: ui_id()
        active: false
    - table: ui_page_partial
      cond: 'WHERE ui_id = :ui_id AND ui_page_id = :ui_page_id and ui_page_partial = :ui_page_partial'
      data:
        - ui_page_partial: Store Head
          ui_partial_id: 21
          ui_page_id: ui_page_id()
          ui_id: ui_id()
        - ui_page_partial: Store Header
          ui_partial_id: 22
          ui_page_id: ui_page_id()
          ui_id: ui_id()
        - ui_page_partial: Store Footer
          ui_partial_id: 23
          ui_page_id: ui_page_id()
          ui_id: ui_id()
        - ui_page_partial: Store Bottom Nav
          ui_partial_id: 24
          ui_page_id: ui_page_id()
          ui_id: ui_id()
```

<!-- UI STORE -->
# SURVEY_UI_DATA
```yaml
name: SURVEY_UI_DATA
description: Survey UI Example using survey-js core
database: UI
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

## SURVEY
```yaml
table: ui
description: Add a survey page
cond: 'WHERE ui_slug = :ui_slug AND excluded = false'
data:
  ui_slug: survey
  ui_name: Survey
  ui_desc: Survey
  default_locale: en
  active: true
  children:
    table: ui_page
    description: Add the default page
    cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
    data:
      ui_id: ui_id()
      page_key: survey
      page_title: Survey
      meta_description: Survey
      page_template: FileContent(assets/survey/survey.html)
      cache_seconds: 60
      default_page: true
      active: true
      children:
        table: ui_page_data
        cond: 'WHERE ui_id = :ui_id AND ui_page_id = :ui_page_id and ui_page_data = :ui_page_data'
        data:
          ui_page_data: survey_data
          ui_page_data_desc: Survey Data
          odata_path: survey/survey_json?$filter=survey_id eq {{.PathParams.id}}
          single_row_obj: true
          ui_page_id: ui_page_id()
          ui_id: ui_id()
```

# DASHBOARD_UI_DATA
```yaml
name: DASHBOARD_UI_DATA
description: Dashborad example, where md sql blocks are 
database: UI
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

## DASHBOARD2
```yaml
table: ui
description: Add a dashboard page
cond: 'WHERE ui_slug = :ui_slug AND excluded = false'
data:
  ui_slug: dashboard
  ui_name: Dashboard
  ui_desc: Dashboard
  default_locale: en
  active: true
  children:
    - table: ui_page
      description: Add the default page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: dashboard
        page_title: Dashboard
        meta_description: Dashboard
        page_template: FileContent(assets/models/dashboard.v3.md)
        cache_seconds: 60
        default_page: true
        active: true
        children:
          table: ui_page_data
          cond: 'WHERE ui_id = :ui_id AND ui_page_id = :ui_page_id and ui_page_data = :ui_page_data'
          data:
            ui_page_data: dashboard_data
            ui_page_data_desc: Dashboard Data
            odata_path: dashboard/dashboard_json?$filter=dashboard_id eq {{.PathParams.id}}
            single_row_obj: true
            ui_page_id: ui_page_id()
            ui_id: ui_id()
            active: false
    - table: ui_asset
      description: Add the ui asset example
      cond: 'WHERE ui_id = :ui_id AND asset_path = :asset_path AND excluded = false'
      data:
        - asset_path:       trendchart-elements.js
          mime_type:        MimeType(assets/models/trendchart-elements.js)
          content_encoding: utf-8
          asset_content:    FileContent(assets/models/trendchart-elements.js)
          ui_id:            ui_id()
        - asset_path:       trendchart-elements.css
          mime_type:        MimeType(assets/models/trendchart-elements.css)
          content_encoding: utf-8
          asset_content:    FileContent(assets/models/trendchart-elements.css)
          ui_id:            ui_id()
```

<!-- PERSONAL FINANCE DYNAMIC UI -->
# PERSONAL_FINANCE_UI_DATA
```yaml
name: PERSONAL_FINANCE_UI_DATA
description: DaisyUI + HTMX Personal Finance interface backed by FINANCE OData and CRUD
database: UI
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

## PERSONAL_FINANCE_UI
```yaml
table: ui
description: Personal Finance dynamic UI
cond: 'WHERE ui_slug = :ui_slug AND excluded = false'
data:
  ui_slug: personal-finance
  ui_name: Personal Finance
  ui_desc: Personal financial planning and monitoring in CVE
  default_locale: en
  active: true
  children:
    - table: ui_page
      description: Personal Finance overview page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: home
        page_title: Personal Finance Overview
        meta_description: Overview of accounts, activity and savings goals
        page_template: FileContent(ui/personal-finance/home.html)
        cache_seconds: 0
        default_page: true
        login_required: true
        active: true
        #children:
        #  - table: ui_page_data
        #    cond: 'WHERE ui_id = :ui_id AND ui_page_id = :ui_page_id AND ui_page_data = :ui_page_data AND excluded = false'
        #    data:
        #      - {ui_page_data: accounts, ui_page_data_desc: Active financial accounts, odata_path: 'FINANCE/accounts?$filter=active eq true&$orderby=account_name asc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: transactions, ui_page_data_desc: Latest transactions, odata_path: 'FINANCE/transactions?$orderby=transaction_date desc&$top=12', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: budgets, ui_page_data_desc: Budget periods, odata_path: 'FINANCE/budgets?$orderby=period_start desc&$top=12', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: goals, ui_page_data_desc: Savings goals, odata_path: "FINANCE/savings_goals?$filter=status eq 'active'&$orderby=savings_goal_id desc&$top=8", ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
    - table: ui_page
      description: Transactions and finance setup page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: transactions
        page_title: Transactions and Plans
        meta_description: Manage transactions, accounts, categories, budgets and savings goals
        page_template: FileContent(ui/personal-finance/transactions.html)
        cache_seconds: 0
        default_page: false
        login_required: true
        active: true
        #children:
        #  - table: ui_page_data
        #    cond: 'WHERE ui_id = :ui_id AND ui_page_id = :ui_page_id AND ui_page_data = :ui_page_data AND excluded = false'
        #    data:
        #      - {ui_page_data: transactions, ui_page_data_desc: Latest transactions, odata_path: 'FINANCE/transactions?$orderby=transaction_date desc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: accounts, ui_page_data_desc: Financial accounts, odata_path: 'FINANCE/accounts?$orderby=account_name asc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: categories, ui_page_data_desc: All categories, odata_path: 'FINANCE/categories?$orderby=category_name asc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: income_sources, ui_page_data_desc: Income sources, odata_path: 'FINANCE/income_sources?$orderby=source_name asc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: budgets, ui_page_data_desc: Budget periods, odata_path: 'FINANCE/budgets?$orderby=period_start desc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: budget_items, ui_page_data_desc: Budget allocations, odata_path: 'FINANCE/budget_items?$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: goals, ui_page_data_desc: Savings goals, odata_path: 'FINANCE/savings_goals?$orderby=savings_goal_id desc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: goal_contributions, ui_page_data_desc: Goal contributions, odata_path: 'FINANCE/goal_contributions?$orderby=contribution_date desc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: transaction_lines, ui_page_data_desc: Split transaction lines, odata_path: 'FINANCE/transaction_lines?$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
        #      - {ui_page_data: transaction_voids, ui_page_data_desc: Transaction void audit records, odata_path: 'FINANCE/transaction_voids?$orderby=void_date desc&$top=100', ui_page_id: ui_page_id(), ui_id: ui_id(), active: false}
    - table: ui_partial
      description: Transactions subject partial with search, pagination, and CRUD controls
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data:
        ui_partial: finance_transactions
        ui_partial_desc: Responsive searchable transaction table with paging and draft CRUD
        partial_template: FileContent(ui/personal-finance/parts/transactions.html)
        active: true
        ui_id: ui_id()
    - table: ui_partial
      description: Personal Finance overview content partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data:
        ui_partial: finance_overview
        ui_partial_desc: Overview cards, account balances, and savings goals
        partial_template: FileContent(ui/personal-finance/parts/overview.html)
        active: true
        ui_id: ui_id()
    - table: ui_partial
      description: Personal Finance account management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_accounts, ui_partial_desc: Accounts list and CRUD, partial_template: FileContent(ui/personal-finance/parts/accounts.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance category management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_categories, ui_partial_desc: Income and expense categories list and CRUD, partial_template: FileContent(ui/personal-finance/parts/categories.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance income source management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_income_sources, ui_partial_desc: Income source list and CRUD, partial_template: FileContent(ui/personal-finance/parts/income_sources.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance budget management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_budgets, ui_partial_desc: Budget periods list and CRUD, partial_template: FileContent(ui/personal-finance/parts/budgets.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance budget allocation management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_budget_items, ui_partial_desc: Budget category allocations list and CRUD, partial_template: FileContent(ui/personal-finance/parts/budget_items.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance savings goal management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_savings_goals, ui_partial_desc: Savings goals list and CRUD, partial_template: FileContent(ui/personal-finance/parts/savings_goals.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance goal contribution management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_goal_contributions, ui_partial_desc: Goal contributions list and CRUD, partial_template: FileContent(ui/personal-finance/parts/goal_contributions.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance transaction split management partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_transaction_lines, ui_partial_desc: Transaction split lines list and CRUD, partial_template: FileContent(ui/personal-finance/parts/transaction_lines.html), active: true, ui_id: ui_id()}
    - table: ui_partial
      description: Personal Finance transaction void audit partial
      cond: 'WHERE ui_id = :ui_id AND ui_partial = :ui_partial AND excluded = false'
      data: {ui_partial: finance_transaction_voids, ui_partial_desc: Read-only transaction void audit, partial_template: FileContent(ui/personal-finance/parts/transaction_voids.html), active: true, ui_id: ui_id()}
```

The Personal Finance templates attach `FINANCE` through authenticated `erpl_odata` DuckDB SQL blocks, following `ui/saas-v2/dashboard.html`. The home page loads `finance_overview` on page load; the sidebar swaps each subject partial into `#main-content`. Each list accepts `top`, `offset`, and `search` and uses the existing `/crud/FINANCE/{table}` API for CRUD. Posted transactions remain immutable; transaction voids are shown as an audit list. Apply the FINANCE model before this UI seed.

## GLOBAL_AUTH_UI_DATA
```yaml
name: GLOBAL_AUTH_UI_DATA
description: Shared authentication pages backed by the SAAS v2 auth templates
database: UI
runs_as: MODEL_DATA
admin_conn: '@DB_DRIVER_NAME:@DB_DSN'
```

## GLOBAL_AUTH_UI
```yaml
table: ui
description: Global authentication UI using the SAAS v2 login, signup and password pages
cond: 'WHERE ui_slug = :ui_slug AND excluded = false'
data:
  ui_slug: auth
  ui_name: Central Set Account
  ui_desc: Shared sign-in, account creation and password recovery pages
  default_locale: en
  active: true
  children:
    - table: ui_page
      description: Shared login page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: login
        page_title: Sign in - Central Set
        meta_description: Sign in to your Central Set account
        page_template: FileContent(ui/saas-v2/login.html)
        cache_seconds: 0
        default_page: true
        login_required: false
        active: true
    - table: ui_page
      description: Shared signup page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: signup
        page_title: Create an account - Central Set
        meta_description: Create a Central Set account
        page_template: FileContent(ui/saas-v2/signup.html)
        cache_seconds: 0
        default_page: false
        login_required: false
        active: true
    - table: ui_page
      description: Shared password recovery page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: password-recovery
        page_title: Recover password - Central Set
        meta_description: Request a password recovery link for your Central Set account
        page_template: FileContent(ui/saas-v2/password-recovery.html)
        cache_seconds: 0
        default_page: false
        login_required: false
        active: true
    - table: ui_page
      description: Shared password reset page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: reset-password
        page_title: Reset password - Central Set
        meta_description: Set a new password for your Central Set account
        page_template: FileContent(ui/saas-v2/password-reset.html)
        cache_seconds: 0
        default_page: false
        login_required: false
        active: true
    - table: ui_page
      description: Shared authenticated password change page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: alter-password
        page_title: Change password - Central Set
        meta_description: Change your Central Set account password
        page_template: FileContent(ui/saas-v2/alter-password.html)
        cache_seconds: 0
        default_page: false
        login_required: true
        active: true
    - table: ui_page
      description: Shared two-factor verification page
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: two-factor
        page_title: Verify sign-in - Central Set
        meta_description: Verify your Central Set account sign-in
        page_template: FileContent(ui/saas-v2/two-factor-code.html)
        cache_seconds: 0
        default_page: false
        login_required: false
        active: true
    - table: ui_page
      description: Authenticated application launcher
      cond: 'WHERE ui_id = :ui_id AND page_key = :page_key AND excluded = false'
      data:
        ui_id: ui_id()
        page_key: dashboard
        page_title: Available applications - Central Set
        meta_description: Open an application available to your Central Set account
        page_template: FileContent(ui/saas-v2/auth-dashboard.html)
        cache_seconds: 0
        default_page: false
        login_required: true
        active: true
```
