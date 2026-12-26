package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/realdatadriven/central-set-go/internal/response"
)

func ParseODataQuery(q url.Values /*r *http.Request*/) (Dict, error) {
	//q := r.URL.Query()
	out := make(Dict)
	for key, values := range q {
		if !strings.HasPrefix(key, "$") {
			continue
		}
		if len(values) == 0 {
			continue
		}
		value := values[0]
		switch key {
		case "$filter":
			out["$filter"] = value
		case "$top", "$skip":
			v, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("invalid %s: %s", key, value)
			}
			out[key] = v
		case "$select":
			out["$select"] = splitAndTrim(value)
		case "$orderby":
			out["$orderby"] = value
		case "$expand":
			out["$expand"] = splitAndTrim(value)
			return nil, fmt.Errorf("%s: %s not suported yet!", key, value)
		case "$count":
			b, err := strconv.ParseBool(value)
			if err != nil {
				return nil, fmt.Errorf("invalid $count: %s", value)
			}
			out["$count"] = b
			// return nil, fmt.Errorf("%s: %s not suported yet!", key, value)
		default:
			// keep unknown $params for future support
			out[key] = value
		}
	}
	return out, nil
}
func ODataToCentralParams(odata Dict) (Dict, error) {
	/*out := Dict{
		"filters":  []any{},
		"fields":   []any{},
		"offset":   any(0),
		"limit":    any(10),
		"order_by": []any{},

	}*/
	out := Dict{}
	// $select -> fields
	if v, ok := odata["$select"]; ok {
		out["fields"] = toAnySlice(v.([]string))
	}
	// $top -> limit
	if v, ok := odata["$top"]; ok {
		out["limit"] = v
	}
	// $skip -> offset
	if v, ok := odata["$skip"]; ok {
		out["offset"] = v
	}
	// $orderby -> order_by
	if v, ok := odata["$orderby"]; ok {
		orderBy, err := convertOrderBy(v.(string))
		if err != nil {
			return nil, err
		}
		out["order_by"] = orderBy
	}
	// $filter -> filters
	if v, ok := odata["$filter"]; ok {
		filters, err := convertFilter(v.(string))
		if err != nil {
			return nil, err
		}
		out["filters"] = filters
	}
	// $schema = true
	if v, ok := odata["$schema"]; ok {
		// fmt.Println("OData $schema:", v)
		if b, err := strconv.ParseBool(v.(string)); err == nil {
			out["include_schema"] = b
		}
	}
	// $search = search pattern
	if v, ok := odata["$search"].(string); ok {
		if v != "" {
			out["pattern"] = v
		}
	}
	return out, nil
}

var odataOpToCond = map[string]string{
	"eq":      "=",
	"ne":      "!=",
	"gt":      ">",
	"ge":      ">=",
	"lt":      "<",
	"le":      "<=",
	"like":    "LIKE",
	"in":      "IN",
	"between": "BETWEEN",
	// string functions
	"startswith": "LIKE",
	"endswith":   "LIKE",
	"contains":   "LIKE",
}

func convertFilter(expr string) ([]any, error) {
	clauses := splitOnAnd(expr)
	out := make([]any, 0, len(clauses))
	for _, c := range clauses {

		filter, err := parseSimpleFilter(c)
		if err != nil {
			return nil, err
		}
		out = append(out, filter)
	}
	return out, nil
}
func stripSingleQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}
func parseFunctionFilter(expr string) (Dict, error) {
	open := strings.Index(expr, "(")
	close := strings.LastIndex(expr, ")")
	if open < 0 || close <= open {
		return nil, fmt.Errorf("invalid function syntax: %s", expr)
	}
	fn := strings.ToLower(strings.TrimSpace(expr[:open]))
	args := expr[open+1 : close]
	parts := strings.SplitN(args, ",", 2)
	// println("PARTS:", parts)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid function args: %s", expr)
	}
	field := strings.TrimSpace(parts[0])
	value := stripSingleQuotes(strings.TrimSpace(parts[1]))
	cond, ok := odataOpToCond[fn]
	if !ok {
		return nil, fmt.Errorf("unsupported function: %s", fn)
	}
	switch fn {
	case "startswith":
		value = value + "%"
	case "endswith":
		value = "%" + value
	case "contains":
		value = "%" + value + "%"
	}
	filter := Dict{
		"field": field,
		"cond":  cond,
		"value": value,
	}
	return filter, nil
}
func parseSimpleFilter(expr string) (Dict, error) {
	expr = strings.TrimSpace(expr)
	// function-style
	//fmt.Println("FILTERS:", expr)
	if strings.Contains(expr, "(") && strings.HasSuffix(expr, ")") {
		open := strings.Index(expr, "(")
		fn := strings.TrimSpace(expr[:open])
		// fmt.Println("FUNCTION: ", fn)
		if strings.Contains(fn, " ") || fn == "" { // HAS ( BUT NOT A FUNCTION
		} else {
			return parseFunctionFilter(expr)
		}
	}
	tokens := strings.Fields(expr)
	if len(tokens) < 3 {
		return nil, fmt.Errorf("invalid filter: %s", expr)
	}
	field := tokens[0]
	op := strings.ToLower(tokens[1])
	cond, ok := odataOpToCond[op]
	if !ok {
		return nil, fmt.Errorf("unsupported operator: %s", op)
	}
	switch op {
	case "in":
		value := strings.Join(tokens[2:], " ")
		value = strings.Trim(value, "()")
		value = strings.ReplaceAll(value, ",", ";")
		// strip quotes from each item
		parts := strings.Split(value, ";")
		for i := range parts {
			parts[i] = stripSingleQuotes(strings.TrimSpace(parts[i]))
		}
		return Dict{
			"field": field,
			"cond":  cond,
			"value": strings.Join(parts, ","),
		}, nil
	case "between":
		if len(tokens) < 5 || strings.ToLower(tokens[3]) != "and" {
			return nil, fmt.Errorf("invalid between syntax: %s", expr)
		}
		v1 := stripSingleQuotes(tokens[2])
		v2 := stripSingleQuotes(tokens[4])
		return Dict{
			"field": field,
			"cond":  cond,
			"value": v1 + "," + v2,
		}, nil
	default:
		//value := stripSingleQuotes(strings.Join(tokens[2:], " "))
		value := stripSingleQuotes(tokens[2])
		field = strings.TrimSpace(field)
		field = strings.Trim(field, "(")
		//fmt.Printf("Filters: %s, field: %s, cond: %s, value: %s\n", expr, field, cond, value)
		filters := Dict{"field": field, "cond": cond, "value": value}
		if len(tokens) > 3 {
			// If there are more than 3 tokens, it means the value contains spaces.
			// (user_id eq 1 or user_id eq 16)
			// split the on "or" operator and "and" operator and and glue_cond
			ptrs := strings.Split(expr, " or ")
			if len(ptrs) > 1 {
				// fmt.Println("PARTS:", ptrs)
				tokens := strings.Fields(ptrs[1])
				if len(tokens) >= 3 {
					_field := tokens[0]
					_op := strings.ToLower(tokens[1])
					_cond, _ := odataOpToCond[_op]
					filters["glue_cond"] = "OR"
					filters["field2"] = _field
					filters["cond2"] = _cond
					filters["value2"] = stripSingleQuotes(tokens[2])
					filters["value2"] = strings.Trim(filters["value2"].(string), ")")
					// fmt.Println("FILTERS:", filters)
				}
			}
			ptrs = strings.Split(expr, " and ")
			if len(ptrs) > 1 {
				// fmt.Println("PARTS:", ptrs)
				tokens := strings.Fields(ptrs[1])
				if len(tokens) >= 3 {
					_field := tokens[0]
					_op := strings.ToLower(tokens[1])
					_cond, _ := odataOpToCond[_op]
					filters["glue_cond"] = "AND"
					filters["field2"] = _field
					filters["cond2"] = _cond
					filters["value2"] = stripSingleQuotes(tokens[2])
					filters["value2"] = strings.Trim(filters["value2"].(string), ")")
					// fmt.Println("FILTERS:", filters)
				}
			}
		}
		return filters, nil
	}
}
func splitOnAnd(expr string) []string {
	parts := strings.Split(expr, " and ")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
func toAnySlice[T any](in []T) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}
func convertOrderBy(expr string) ([]any, error) {
	parts := strings.Split(expr, ",")
	out := make([]any, 0, len(parts))
	for _, p := range parts {
		fields := strings.Fields(strings.TrimSpace(p))
		if len(fields) == 0 {
			continue
		}
		item := Dict{
			"field": fields[0],
			"order": "ASC",
		}
		if len(fields) > 1 {
			order := strings.ToUpper(fields[1])
			if order != "ASC" && order != "DESC" {
				return nil, fmt.Errorf("invalid order: %s", fields[1])
			}
			item["order"] = order
		}
		out = append(out, item)
	}
	return out, nil
}
func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
func sqlToEdmType(sqlType string) string {
	t := strings.ToUpper(sqlType)
	switch {
	case strings.Contains(t, "INT"):
		return "Edm.Int32"
	case strings.Contains(t, "BIGINT"):
		return "Edm.Int64"
	case strings.Contains(t, "BOOLEAN"):
		return "Edm.Boolean"
	case strings.Contains(t, "DATETIME"), strings.Contains(t, "TIMESTAMP"):
		return "Edm.DateTimeOffset"
	case strings.Contains(t, "DATE"):
		return "Edm.Date"
	case strings.Contains(t, "DECIMAL"), strings.Contains(t, "NUMERIC"):
		return "Edm.Decimal"
	case strings.Contains(t, "FLOAT"), strings.Contains(t, "DOUBLE"):
		return "Edm.Double"
	default:
		return "Edm.String"
	}
}
func baseURL(r *http.Request) string {
	if os.Getenv("ODATA_BASE_URL") != "" {
		return os.Getenv("ODATA_BASE_URL")
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
func BuildODataMetadata(rows []Dict, burl, db string) (string, error) {
	type Column struct {
		Name     string
		Type     string
		Nullable bool
		IsPK     bool
	}
	type Entity struct {
		Name    string
		Columns []Column
		PKs     []string
	}
	schemas := map[string]map[string]*Entity{}
	for _, r := range rows {
		if r["excluded"] == true {
			continue
		}
		db := r["db"].(string)
		table := r["table"].(string)
		field := r["field"].(string)
		sqlType := r["type"].(string)
		nullable := r["nullable"] != false
		isPK := r["pk"] == true || r["pk"] == 1
		if schemas[db] == nil {
			schemas[db] = map[string]*Entity{}
		}
		if schemas[db][table] == nil {
			schemas[db][table] = &Entity{Name: table}
		}
		col := Column{
			Name:     field,
			Type:     sqlToEdmType(sqlType),
			Nullable: nullable,
			IsPK:     isPK,
		}
		e := schemas[db][table]
		e.Columns = append(e.Columns, col)
		if isPK {
			col.Nullable = false
			e.PKs = append(e.PKs, field)
		}
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>`)
	/*b.WriteString(fmt.Sprintf(`
	<edmx:Edmx Version="4.0"
		xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx"
		xmlns="http://docs.oasis-open.org/odata/ns/edm"
	    xmlns:atom="http://www.w3.org/2005/Atom"
	    xmlns:m="http://docs.oasis-open.org/odata/ns/metadata"
		xml:base="%s/odata/%s/"
	    m:context="%s/odata/admin/$metadata"
	 >
	 <edmx:DataServices>`, burl, db, burl))*/
	b.WriteString(`<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx">
 	<edmx:DataServices>`)
	for db, tables := range schemas {
		b.WriteString(fmt.Sprintf(`<Schema Namespace="%s" xmlns="http://docs.oasis-open.org/odata/ns/edm">`, db))
		for _, e := range tables {
			b.WriteString(fmt.Sprintf(`<EntityType Name="%s">`, e.Name))
			if len(e.PKs) > 0 {
				b.WriteString(`<Key>`)
				for _, pk := range e.PKs {
					b.WriteString(fmt.Sprintf(`<PropertyRef Name="%s" />`, pk)) // Type="Edm.Int32" Nullable="false"
				}
				b.WriteString(`</Key>`)
			}
			for _, c := range e.Columns {
				if c.IsPK {
					c.Nullable = false
				}
				b.WriteString(fmt.Sprintf(
					`<Property Name="%s" Type="%s" Nullable="%t"/>`,
					c.Name, c.Type, c.Nullable,
				))
			}
			b.WriteString(`</EntityType>`)
		}
		b.WriteString(`<EntityContainer Name="Container">`)
		for _, e := range tables {
			b.WriteString(fmt.Sprintf(
				`<EntitySet Name="%s" EntityType="%s.%s"/>`,
				e.Name, db, e.Name,
			))
		}
		b.WriteString(`</EntityContainer>`)
		b.WriteString(`</Schema>`)
	}
	b.WriteString(`
 </edmx:DataServices>
</edmx:Edmx>`)
	return b.String(), nil
}
func BuildODataServiceDocument(rows []Dict, burl, db string) (string, error) {
	type EntitySet struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
		URL  string `json:"url"`
	}
	seen := make(map[string]bool)
	value := make([]EntitySet, 0)
	for _, r := range rows {
		if r["excluded"] == true {
			continue
		}
		table, ok := r["table"].(string)
		if !ok || table == "" {
			continue
		}
		// A table has many rows because each row represents a column,
		// so make sure each EntitySet is only added once.
		if seen[table] {
			continue
		}
		seen[table] = true
		value = append(value, EntitySet{
			Name: table,
			Kind: "EntitySet",
			URL:  table,
		})
	}
	response := struct {
		Context string      `json:"@odata.context"`
		Value   []EntitySet `json:"value"`
	}{
		Context: fmt.Sprintf("%s/odata/%s/$metadata", strings.TrimRight(burl, "/"), db),
		Value:   value,
	}
	data, err := json.Marshal(response)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
func BuildODataServiceDocumentXML(rows []Dict, burl, db string) (string, error) {
	type Collection struct {
		Href  string `xml:"href,attr"`
		Title string `xml:"atom:title"`
	}
	type Workspace struct {
		Title       string       `xml:"atom:title"`
		Collections []Collection `xml:"collection"`
	}
	type Service struct {
		XMLName   string    `xml:"service"`
		Xmlns     string    `xml:"xmlns,attr"`
		AtomNS    string    `xml:"xmlns:atom,attr"`
		MNS       string    `xml:"xmlns:m,attr"`
		Base      string    `xml:"xml:base,attr"`
		Context   string    `xml:"m:context,attr"`
		Workspace Workspace `xml:"workspace"`
	}
	seen := make(map[string]bool)
	collections := make([]Collection, 0)
	for _, r := range rows {
		if r["excluded"] == true {
			continue
		}
		table, ok := r["table"].(string)
		if !ok || table == "" {
			continue
		}
		// Each table appears once for every column in table_schema,
		// so prevent duplicate collections.
		if seen[table] {
			continue
		}
		seen[table] = true
		collections = append(collections, Collection{Href: table, Title: table})
	}
	base := fmt.Sprintf(
		"%s/odata/%s/",
		strings.TrimRight(burl, "/"),
		db,
	)
	context := base + "$metadata"
	service := Service{
		Xmlns:   "http://www.w3.org/2007/app",
		AtomNS:  "http://www.w3.org/2005/Atom",
		MNS:     "http://docs.oasis-open.org/odata/ns/metadata",
		Base:    base,
		Context: context,
		Workspace: Workspace{
			Title:       "Default",
			Collections: collections,
		},
	}
	output, err := xml.MarshalIndent(service, "", "  ")
	if err != nil {
		return "", err
	}
	return xml.Header + string(output), nil
}
func BuildODataMetadataJSON(rows []Dict, burl, db string) (Dict, error) {
	type Entity struct {
		Props Dict
		Keys  []string
	}
	model := Dict{
		"@odata.context": "$metadata",
	}
	namespaces := map[string]map[string]*Entity{}
	for _, r := range rows {
		if r["excluded"] == true {
			continue
		}
		db := r["db"].(string)
		table := r["table"].(string)
		field := r["field"].(string)
		sqlType := r["type"].(string)
		nullable := r["nullable"] != false
		isPK := r["pk"] == true || r["pk"] == 1
		if namespaces[db] == nil {
			namespaces[db] = map[string]*Entity{}
		}
		if namespaces[db][table] == nil {
			namespaces[db][table] = &Entity{
				Props: Dict{
					"$Kind": "EntityType",
				},
			}
		}
		prop := Dict{
			"$Type": sqlToEdmType(sqlType),
		}
		if !nullable {
			prop["$Nullable"] = false
		}
		namespaces[db][table].Props[field] = prop
		if isPK {
			namespaces[db][table].Keys = append(
				namespaces[db][table].Keys,
				field,
			)
		}
	}
	for db, tables := range namespaces {
		ns := Dict{}
		// entity types
		for name, e := range tables {
			if len(e.Keys) > 0 {
				e.Props["$Key"] = e.Keys
			}
			ns[name] = e.Props
		}
		// entity container
		container := Dict{
			"$Kind": "EntityContainer",
		}
		for name := range tables {
			container[name] = Dict{
				"$Collection": true,
				"$Type":       db + "." + name,
			}
		}
		ns["Container"] = container
		model[db] = ns
	}
	return model, nil
}
func (app *application) get_tables(r *http.Request, db string) ([]string, []any, error) {
	_app, err := app.getAppByDB(db)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get app for db: %s, %s", db, err.Error())
	}
	if len(_app) == 0 {
		return nil, nil, fmt.Errorf("no app found for db: %s", db)
	}
	user := app.getAnonymous()
	userFromSess, err := app.getUser(r)
	if err == nil {
		user = userFromSess
	}
	//fmt.Println("USER:", userFromSess, err, user)
	lang := getLang(r)
	params := Dict{
		"lang": lang,
		"user": user,
		"host": getHost(r),
		"ip":   ClientIP(r),
		"loc":  app.getLocationFromRequest(r, Dict{}),
		"db":   _app["db"],
		"app":  _app,
		"data": Dict{
			"db": _app["db"],
		},
	}
	// tables := app.tables(params, []any{})
	tables := app.table_access(params, []any{})
	if !tables["success"].(bool) {
		return nil, nil, fmt.Errorf("failed to get tables for db %s: %s", db, tables["msg"])
	}
	// fmt.Println(tables)
	tbls := make([]string, 0)
	roles := []any{}
	// fmt.Printf("ROLES: %T, %v\n", tables["roles"], tables["roles"])
	if _roles, ok := tables["roles"].([]any); ok {
		roles = _roles
	}
	if _, ok := tables["data"]; ok {
		tables = tables["data"].(map[string]any)
		for key, permissions := range tables {
			// fmt.Println("TABLE:", key, "PERMISSIONS:", permissions)
			if app.toBool(permissions.(map[string]any)["read"]) {
				tbls = append(tbls, key)
			}
		}
	}
	if len(tbls) == 0 {
		// return nil, nil, fmt.Errorf("no tables found for db %s", db)
		tbls = []string{"no-access-to-any-table"}
	}
	return tbls, roles, nil
}

func (app *application) getAppByDB(db string) (Dict, error) {
	sql := `select * from app where (lower(app) = ? or lower(db) = ?) and excluded = false`
	_app, err := app.AdminGetRowByFilter(sql, []any{strings.ToLower(db), strings.ToLower(db)})
	if err != nil {
		return nil, err
	}
	return _app, nil
}

func (app *application) odata_api_service_document(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("ENABLE_ODATA") != "true" {
		http.Error(w, "OData API is disabled", http.StatusNotFound)
		return
	}
	db := r.PathValue("db")
	tables, roles, err := app.get_tables(r, db)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "ServiceDocumentErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	queryParams := []any{strings.ToLower(db), tables}
	args := []any{strings.ToLower(db)}
	query := `select * from table_schema where lower(db) = ? and excluded = false order by field_order`
	if !app.contains(roles, 1) {
		query = `select * from table_schema where lower(db) = ? and "tables" in (?) and excluded = false order by field_order`
		query, args, err = sqlx.In(query, queryParams...)
		if err != nil {
			println("Error geting the table query:", err.Error(), query, args, queryParams)
		}
	}
	//fmt.Println("QUERY:", roles, query, args)
	_table_schema, err := app.AdminGetRowsByFilter(query, args)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "ServiceDocumentErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	burl := baseURL(r)
	serviceDocument, err := BuildODataServiceDocument(_table_schema, burl, db)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "BuildServiceDocumentErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	w.Header().Set("OData-Version", "4.0")
	w.Header().Set(
		"Content-Type",
		"application/json;odata.metadata=minimal; charset=utf-8",
	)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(serviceDocument))
}
func (app *application) odata_api_service_document_xml(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("ENABLE_ODATA") != "true" {
		http.Error(w, "OData API is disabled", http.StatusNotFound)
		return
	}
	db := r.PathValue("db")
	tables, roles, err := app.get_tables(r, db)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "ServiceDocumentErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	queryParams := []any{strings.ToLower(db), tables}
	args := []any{strings.ToLower(db)}
	query := `select * from table_schema where lower(db) = ? and excluded = false order by field_order`
	if !app.contains(roles, 1) {
		query = `select * from table_schema where lower(db) = ? and "tables" in (?) and excluded = false order by field_order`
		query, args, err = sqlx.In(query, queryParams...)
		if err != nil {
			println("Error geting the table query:", err)
		}
		fmt.Println(query, args)
	}
	//fmt.Println("QUERY:", roles, query, args)
	_table_schema, err := app.AdminGetRowsByFilter(query, args)
	if err != nil {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "ServiceDocumentErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	burl := baseURL(r)
	serviceDocument, err := BuildODataServiceDocumentXML(_table_schema, burl, db)
	if err != nil {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "BuildServiceDocumentErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	w.Header().Set("OData-Version", "4.0")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(serviceDocument))
}
func (app *application) odata_api_metadata(w http.ResponseWriter, r *http.Request) {
	// fmt.Println("METADATA ONLY!")
	if os.Getenv("ENABLE_ODATA") != "true" {
		http.Error(w, "OData API is disabled", http.StatusNotFound)
		return
	}
	db := r.PathValue("db")
	w.Header().Set("OData-Version", "4.0")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	tables, roles, err := app.get_tables(r, db)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "ServiceDocumentErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	queryParams := []any{strings.ToLower(db), tables}
	args := []any{strings.ToLower(db)}
	query := `select * from table_schema where lower(db) = ? and excluded = false order by field_order`
	if !app.contains(roles, 1) {
		query = `select * from table_schema where lower(db) = ? and "tables" in (?) and excluded = false order by field_order`
		query, args, err = sqlx.In(query, queryParams...)
		if err != nil {
			println("Error geting the table query:", err)
		}
	}
	//fmt.Println("QUERY:", roles, query, args)
	_table_schema, err := app.AdminGetRowsByFilter(query, args)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "MetadataErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	burl := baseURL(r)
	xml, err := BuildODataMetadata(_table_schema, burl, db)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "BuildMetadataErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	//fmt.Println(xml)
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(xml))
	/*model, err := BuildODataMetadataJSON(_table_schema)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "BuildMetadataErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model)*/
}
func isXMLMetadataRequest(r *http.Request) bool {
	accept := r.Header.Get("Accept")
	return strings.Contains(accept, "application/xml") ||
		strings.Contains(accept, "application/atom+xml")
}
func (app *application) ODataRead(params Dict, odata_path string) Dict {
	// fmt.Println("USER:", params["user"])
	db, table, query, err := parsePath(odata_path)
	if err != nil {
		fmt.Println("Failed to parse OData path:", odata_path, err)
		return Dict{
			"success": false,
			"msg":     "Failed to parse OData path!",
		}
	}
	sql := `select * from app where (lower(app) = ? or lower(db) = ?) and excluded = false`
	_app, err := app.AdminGetRowByFilter(sql, []any{strings.ToLower(db), strings.ToLower(db)})
	if err != nil {
		return Dict{
			"success": false,
			"msg":     "Failed to fetch APP!",
		}
	}
	if len(_app) == 0 {
		return Dict{
			"success": false,
			"msg":     fmt.Sprintf("APP associated with db %s not found!", db),
		}
	}
	odata_params, err := ParseODataQuery(query)
	if err != nil {
		fmt.Println("ParseODataQuery:", err)
		return Dict{
			"success": false,
			"msg":     "Failed to parse OData query!",
		}
	}
	csParams, err := ODataToCentralParams(odata_params)
	if err != nil {
		fmt.Println("ODataToCentralParams:", err)
		return Dict{
			"success": false,
			"msg":     "Failed to convert OData parameters!",
		}
	}
	params["db"] = _app["db"]
	params["app"] = _app
	params["data"].(Dict)["db"] = _app["db"]
	params["data"].(Dict)["table"] = table
	for key, val := range csParams {
		params["data"].(Dict)[key] = val
	}
	return app.read(params)
}
func (app *application) OData2C7Read(params Dict, odata_path string) ([]Dict, error) {
	data := app.ODataRead(params, odata_path)
	if !data["success"].(bool) {
		return nil, fmt.Errorf("%s", data["msg"])
	}
	if _, ok := data["data"].([]Dict); !ok {
		return nil, fmt.Errorf("%s", data["msg"])
	}
	return data["data"].([]Dict), nil
}
func (app *application) read_odata(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("ENABLE_ODATA") != "true" {
		http.Error(w, "OData API is disabled", http.StatusNotFound)
		return
	}
	db := r.PathValue("db")
	table := r.PathValue("table")
	q := r.URL.Query()
	token := app.verifyToken(r)
	params := Dict{
		"lang": "en",
		"data": Dict{},
	}
	if token["success"].(bool) {
		params["user"] = *(contextGetAuthenticatedUser(r))
	} else {
		err := response.JSON(w, http.StatusOK, token)
		if err != nil {
			app.serverError(w, r, err)
		}
		return
	}
	data := app.ODataRead(params, fmt.Sprintf(`%s/%s/?%s`, db, table, q.Encode()))
	err := response.JSON(w, http.StatusOK, data)
	if err != nil {
		app.serverError(w, r, err)
	}
}
func (app *application) odata_api(w http.ResponseWriter, r *http.Request) {
	/*/ 1. Extract the credentials
	username, password, ok := r.BasicAuth()

	// 2. Check if the Basic Auth header was present
	if !ok {
		w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(w, "Unauthorized: Missing credentials", http.StatusUnauthorized)
		return
	}

	// 3. Process the credentials
	fmt.Printf("Found credentials - User: %s, Pass: %s\n", username, password)

	// Add your validation logic here (e.g., check database)
	if username == "admin" && password == "secret" {
		w.Write([]byte("Welcome to the secure endpoint!"))
	} else {
		http.Error(w, "Unauthorized: Invalid credentials", http.StatusUnauthorized)
	}*/
	if os.Getenv("ENABLE_ODATA") != "true" {
		http.Error(w, "OData API is disabled", http.StatusNotFound)
		return
	}
	db := r.PathValue("db")
	table := r.PathValue("table")
	w.Header().Set("OData-Version", "4.0")
	burl := baseURL(r)
	if table == "$metadata" {
		app.odata_api_metadata(w, r)
		return
	}
	/*else if isXMLMetadataRequest(r) {
		sql := `select * from "table_schema" where lower("db") = ? and "table" = ? and "excluded" = false`
		_table_schema, err := app.AdminGetRowsByFilter(sql, []any{strings.ToLower(db), table})
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_res := Dict{
				"error": Dict{
					"code":    "GeneralError",
					"message": "MetadataErr: " + err.Error(),
				},
			}
			json.NewEncoder(w).Encode(_res)
			return
		}
		xml, err := BuildODataMetadata(_table_schema, burl, db)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_res := Dict{
				"error": Dict{
					"code":    "GeneralError",
					"message": "BuildTableMetadataErr: " + err.Error(),
				},
			}
			json.NewEncoder(w).Encode(_res)
			return
		}
		w.Header().Set("Content-Type", "application/xml;charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(xml))
		return
	}*/
	sql := `select * from app where (lower(app) = ? or lower(db) = ?) and excluded = false`
	_app, err := app.AdminGetRowByFilter(sql, []any{strings.ToLower(db), strings.ToLower(db)})
	if err != nil {
		// w.WriteHeader(http.StatusBadRequest)
		w.WriteHeader(http.StatusOK)
		_res := Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "AppErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(_res)
		return
	}
	db = _app["db"].(string)
	//fmt.Println(_app)
	q := r.URL.Query()
	odata_params, err := ParseODataQuery(q)
	response := Dict{
		"error": Dict{
			"code":    "BadRequest",
			"message": "Invalid filter expression",
			"target":  "filter",
			"details": []Dict{
				{
					"code":    "SyntaxError",
					"message": "Expected 'eq' or 'ne' operator",
					"target":  "$filter",
				},
			},
			"innererror": Dict{
				"trace":   "...",
				"context": "...",
			},
		},
	}
	w.Header().Set("Content-Type", "application/json;odata.metadata=minimal")
	w.WriteHeader(http.StatusOK)
	if err != nil {
		// w.WriteHeader(http.StatusBadRequest)
		w.WriteHeader(http.StatusOK)
		response = Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "ParseODataQueryErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(response)
		return
	}
	csParams, err := ODataToCentralParams(odata_params)
	if err != nil {
		// w.WriteHeader(http.StatusBadRequest)
		w.WriteHeader(http.StatusOK)
		response = Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": "ODataToCentralSetParamsErr: " + err.Error(),
			},
		}
		json.NewEncoder(w).Encode(response)
		return
	}
	token := app.verifyToken(r)
	//fmt.Println(params["user"].(Dict)["username"].(string), "->", app.toInt(params["user"].(Dict)["user_id"]), "->", app.toInt(params["user"].(Dict)["role_id"]))
	var data Dict
	params := Dict{
		"lang": "en",
		"app":  _app,
		"data": Dict{
			"db":    db,
			"table": table,
			//"odata_params": odata_params,
			//"cs_params":    csParams,
		},
	}
	for key, val := range csParams {
		//fmt.Println(key, val)
		params["data"].(Dict)[key] = val
	}
	_ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		fmt.Println(err.Error())
	}
	_log := Dict{
		"action": fmt.Sprintf("OData %s/%s", db, table),
		"req_ip": _ip,
		"res_at": time.Now(),
	}
	if token["success"].(bool) {
		params["user"] = *(contextGetAuthenticatedUser(r))
		_log["user_id"] = params["user"].(Dict)["user_id"]
	}
	//fmt.Println(params["user"])
	if !token["success"].(bool) {
		//w.WriteHeader(http.StatusUnauthorized) //StatusForbidden)
		w.Header().Set("Content-Type", "application/json;odata.metadata=minimal")
		w.WriteHeader(http.StatusOK)
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		//w.WriteHeader(http.StatusUnauthorized)
		response = Dict{
			"error": Dict{
				"code":    "InvalidToken",
				"message": token["msg"],
			},
		}
		json.NewEncoder(w).Encode(response)
		return
	} else {
		data = app.read(params)
	}
	// LOGS
	actions_not_to_log := app.sliceStrs2SliceInterfaces(strings.Split(app.config.actions_not_to_log, ","))
	if !app.contains(actions_not_to_log, "odata") {
		_log["res_type"] = "success"
		if _, ok := data["success"]; !ok {
			_log["res_type"] = "error"
		} else if _, ok := data["success"].(bool); !ok {
			_log["res_type"] = "error"
		} else if success, ok := data["success"].(bool); ok {
			if success {
				_log["res_type"] = "success"
			}
		}
		_log["res_msg"] = data["msg"]
		_log["row_id"] = data["inserted_primary_key"]
		_log["table"] = params["data"].(Dict)["table"]
		_log["db"] = ""
		if _, ok := params["data"].(Dict)["database"]; ok {
			_log["db"] = params["data"].(Dict)["database"]
		} else if _, ok := params["data"].(Dict)["db"]; ok {
			_log["db"] = params["data"].(Dict)["db"]
		} else if _, ok := params["app"]; !ok {
		} else if _, ok := params["app"].(Dict)["db"]; ok {
			_log["db"] = params["app"].(Dict)["db"]
		}
		if _, ok := params["app"]; !ok {
		} else if _, ok := params["app"].(Dict)["app_id"]; ok {
			_log["app_id"] = params["app"].(Dict)["app_id"]
		}
		_log["excluded"] = false
		//fmt.Println(_log)
		_log_params := Dict{
			"data": Dict{
				"data":  _log,
				"table": "user_log",
				"db":    app.config.db.dsn,
			},
			"app": Dict{
				"app_id": any(1.0),
				"db":     filepath.Base(app.config.db.dsn),
			},
			"user": Dict{
				"user_id": any(1.0),
				"role_id": any(1.0),
			},
		}
		res := app.create_update(_log_params)
		if _, ok := res["success"]; !ok {
			fmt.Println("Err processing logs:", res)
		} else if _, ok := res["success"].(bool); !ok {
			fmt.Println("Err processing logs:", res["msg"])
		} else if !res["success"].(bool) {
			fmt.Println("Err processing logs:", res["msg"])
		}
	}
	if !data["success"].(bool) {
		//w.WriteHeader(http.StatusBadRequest)
		w.WriteHeader(http.StatusOK)
		response = Dict{
			"error": Dict{
				"code":    "GeneralError",
				"message": data["msg"],
				//"params":  params,
			},
		}
		json.NewEncoder(w).Encode(response)
		return
	}
	response = Dict{
		"@odata.context": fmt.Sprintf("%s/odata/%s/$metadata#%s", burl, db, table), //"http://" + r.Host + strings.TrimSuffix(r.URL.Path, r.URL.RawQuery),
		"@odata.count":   data["total"],                                            // optional: total count (when $count=true or $inlinecount)
		"value":          data["data"],
		//"params":         params,
		//"@odata.nextLink": "http://" + r.Host + strings.TrimSuffix(r.URL.Path, r.URL.RawQuery), // optional: for paging
	}
	//w.Header().Set("Content-Type", "application/json; charset=utf-8")
	//application/json;odata.metadata=minimal
	json.NewEncoder(w).Encode(response)
}

/**
INSTALL erpl_odata FROM community;
LOAD erpl_odata;

-- Usefull for debugging
SET erpl_trace_enabled = TRUE;
SET erpl_trace_level = 'DEBUG';

-- Create Secret
CREATE SECRET api_auth (
  TYPE http_bearer,
  TOKEN '...',
  SCOPE 'http://localhost:4444/'
);

FROM HTTP_GET('http://localhost:4444/odata/ADMIN/app');

FROM ODATA_READ('http://localhost:4444/odata/ADMIN/app?$filter=app_id gt 1');

ATTACH IF NOT EXISTS 'http://localhost:4444/odata/ADMIN' AS admin (TYPE odata);
SELECT app_id, app, db, excluded FROM admin.app WHERE app_id = 1;
**/
