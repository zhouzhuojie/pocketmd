package pocketmd

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/zhouzhuojie/pocketmd/render"
)

func registerRoutes(e *core.ServeEvent, app *pocketbase.PocketBase, opts Options) {
	prefix := strings.TrimSuffix(opts.Prefix, "/")

	// Landing page
	if opts.EnableLanding {
		e.Router.GET(prefix, func(re *core.RequestEvent) error {
			return serveLanding(re, app, opts)
		})
		e.Router.GET(prefix+"/", func(re *core.RequestEvent) error {
			return serveLanding(re, app, opts)
		})
	}

	// Static assets
	e.Router.GET(prefix+"/static/{file}", func(re *core.RequestEvent) error {
		return serveStatic(re)
	})

	// Collection view
	e.Router.GET(prefix+"/{collection}", func(re *core.RequestEvent) error {
		return serveCollection(re, app, opts)
	})

	// Single record view
	e.Router.GET(prefix+"/{collection}/{id}", func(re *core.RequestEvent) error {
		return serveSingleRecord(re, app, opts)
	})

	// Favicon
	e.Router.GET("/favicon.ico", func(re *core.RequestEvent) error {
		return serveFavicon(re, opts.Prefix)
	})
}

func serveFavicon(re *core.RequestEvent, prefix string) error {
	// Re-use serveStatic logic but point to specific file
	// Or just serve the static file directly
	content, contentType, err := render.Static("favicon.ico")
	if err != nil {
		return re.NotFoundError("Favicon not found", err)
	}
	re.Response.Header().Set("Content-Type", contentType)
	re.Response.Header().Set("Cache-Control", "public, max-age=31536000")
	return re.String(http.StatusOK, content)
}

func serveLanding(re *core.RequestEvent, app *pocketbase.PocketBase, opts Options) error {
	collections, err := app.FindAllCollections()
	if err != nil {
		return re.InternalServerError("Failed to load collections", err)
	}

	var names []string
	for _, c := range collections {
		if c.System {
			continue
		}
		// Check whitelist
		if !isCollectionAllowed(c.Name, opts.AllowedCollections) {
			continue
		}
		names = append(names, c.Name)
	}

	// Content negotiation
	accept := re.Request.Header.Get("Accept")
	if strings.Contains(accept, "application/json") {
		return re.JSON(http.StatusOK, names)
	}
	if strings.Contains(accept, "text/markdown") {
		md := render.LandingMarkdown(names, opts.Prefix)
		re.Response.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		return re.String(http.StatusOK, md)
	}

	return re.HTML(http.StatusOK, render.LandingPage(names, opts.Prefix))
}

// getTextFields returns field names that are text-like (suitable for global search)
func getTextFields(fields []core.Field) []string {
	var textFields []string
	for _, f := range fields {
		switch f.Type() {
		case "text", "email", "url", "select":
			textFields = append(textFields, f.GetName())
		}
	}
	return textFields
}

func serveCollection(re *core.RequestEvent, app *pocketbase.PocketBase, opts Options) error {
	collectionName := re.Request.PathValue("collection")

	collection, err := app.FindCollectionByNameOrId(collectionName)
	if err != nil {
		return re.NotFoundError("Collection not found", err)
	}

	// Check collection whitelist
	if !isCollectionAllowed(collection.Name, opts.AllowedCollections) {
		return re.ForbiddenError("Collection not allowed", nil)
	}

	requestInfo, err := re.RequestInfo()
	if err != nil {
		return re.BadRequestError("Invalid request", err)
	}

	// Parse query params and build filter
	params := parseQueryParams(re)
	filterExpr := buildFilterExpr(params.Search, params.Filter, collection)

	// Fetch records using PocketBase filter.
	// Note: PocketBase's FindRecordsByFilter respects the request's auth context
	// and will only return records that the user has permission to access via
	// the collection's listRule. We also perform explicit access verification
	// below as a belt-and-suspenders approach to ensure proper access control.
	records, err := app.FindRecordsByFilter(
		collectionName,
		filterExpr,
		params.Sort,
		params.PerPage,
		(params.Page-1)*params.PerPage,
	)

	if err != nil {
		// Verify if it is a filter error
		if strings.Contains(err.Error(), "invalid filter expression") || strings.Contains(err.Error(), "syntax error") {
			params.Error = "Invalid filter syntax. Check guide."
			// We can proceed with empty records or try to fetch without filter?
			// Better to show empty table with error.
			records = []*core.Record{}
		} else {
			return re.InternalServerError("Failed to fetch records", err)
		}
	}

	// Filter records by access permission
	var accessibleRecords []*core.Record
	for _, record := range records {
		canAccess, _ := app.CanAccessRecord(record, requestInfo, collection.ListRule)
		if canAccess {
			accessibleRecords = append(accessibleRecords, record)
		}
	}

	// Get column config
	columns := getColumnsForCollection(collection, opts)

	// Build SEO data
	seo := render.SEOData{
		Title:        getCollectionTitle(collection, opts) + " - PocketMD",
		Description:  getCollectionDescription(collection, opts),
		Keywords:     opts.SiteKeywords,
		OGImage:      opts.OGImage,
		CanonicalURL: re.Request.URL.String(),
	}

	// Content negotiation
	accept := re.Request.Header.Get("Accept")
	if strings.Contains(accept, "application/json") {
		items := make([]map[string]interface{}, 0, len(accessibleRecords))
		for _, record := range accessibleRecords {
			item := make(map[string]interface{}, len(columns))
			for _, col := range columns {
				if col == "id" {
					item["id"] = record.Id
					continue
				}
				item[col] = record.Get(col)
			}
			items = append(items, item)
		}

		payload := map[string]interface{}{
			"collection": collectionName,
			"items":      items,
			"page":       params.Page,
			"perPage":    params.PerPage,
			"totalItems": len(items),
			"sort":       params.Sort,
			"search":     params.Search,
			"filter":     params.Filter,
			"error":      params.Error,
		}
		return re.JSON(http.StatusOK, payload)
	}
	if strings.Contains(accept, "text/markdown") {
		md := render.Markdown(accessibleRecords, columns, params)
		re.Response.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		return re.String(http.StatusOK, md)
	}

	html := render.TablePage(collectionName, accessibleRecords, columns, opts.Prefix, opts.Theme, params, collection.Fields, seo)
	return re.HTML(http.StatusOK, html)
}

func getColumnsForCollection(collection *core.Collection, opts Options) []string {
	// Check if specific columns are configured
	for _, cc := range opts.Collections {
		if cc.Name == collection.Name && len(cc.Columns) > 0 {
			return cc.Columns
		}
	}

	// Default: use all fields from schema plus system fields
	var columns []string
	columns = append(columns, "id")
	for _, field := range collection.Fields {
		name := field.GetName()
		// Avoid duplicate columns (e.g., if "id" is also in schema)
		if name != "id" && name != "created" && name != "updated" {
			columns = append(columns, name)
		}
	}
	// Add system timestamp fields at the end
	columns = append(columns, "created", "updated")
	return columns
}

func getCollectionTitle(collection *core.Collection, opts Options) string {
	for _, cc := range opts.Collections {
		if cc.Name == collection.Name && cc.Title != "" {
			return cc.Title
		}
	}
	return collection.Name
}

func getCollectionDescription(collection *core.Collection, opts Options) string {
	for _, cc := range opts.Collections {
		if cc.Name == collection.Name && cc.Description != "" {
			return cc.Description
		}
	}
	if opts.SiteDescription != "" {
		return opts.SiteDescription
	}
	return "Browse " + collection.Name + " collection via PocketMD"
}

func serveSingleRecord(re *core.RequestEvent, app *pocketbase.PocketBase, opts Options) error {
	collectionName := re.Request.PathValue("collection")
	recordId := re.Request.PathValue("id")

	collection, err := app.FindCollectionByNameOrId(collectionName)
	if err != nil {
		return re.NotFoundError("Collection not found", err)
	}

	// Check collection whitelist
	if !isCollectionAllowed(collection.Name, opts.AllowedCollections) {
		return re.ForbiddenError("Collection not allowed", nil)
	}

	record, err := app.FindRecordById(collectionName, recordId)
	if err != nil {
		return re.NotFoundError("Record not found", err)
	}

	// Check access permission
	requestInfo, err := re.RequestInfo()
	if err != nil {
		return re.BadRequestError("Invalid request", err)
	}

	canAccess, _ := app.CanAccessRecord(record, requestInfo, collection.ViewRule)
	if !canAccess {
		return re.ForbiddenError("Access denied", nil)
	}

	// Get column config
	columns := getColumnsForCollection(collection, opts)

	// Content negotiation
	accept := re.Request.Header.Get("Accept")
	if strings.Contains(accept, "application/json") {
		// Return as JSON
		data := make(map[string]interface{})
		data["id"] = record.Id
		for _, col := range columns {
			if col != "id" {
				data[col] = record.Get(col)
			}
		}
		return re.JSON(http.StatusOK, data)
	}

	// Default: return markdown
	md := render.SingleRecordMarkdown(record, columns)
	re.Response.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	return re.String(http.StatusOK, md)
}

func serveStatic(re *core.RequestEvent) error {
	file := re.Request.PathValue("file")

	content, contentType, err := render.Static(file)
	if err != nil {
		return re.NotFoundError("File not found", err)
	}

	re.Response.Header().Set("Content-Type", contentType)
	re.Response.Header().Set("Cache-Control", "public, max-age=31536000")
	return re.String(http.StatusOK, content)
}

func parseQueryParams(re *core.RequestEvent) render.ServerParams {
	queryParams := re.Request.URL.Query()

	page := 1
	if p := queryParams.Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			page = n
		}
	}

	perPage := 50
	if p := queryParams.Get("per_page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n <= 500 {
			perPage = n
		}
	}

	sort := queryParams.Get("sort")
	if sort == "" {
		sort = "-updated"
	}

	return render.ServerParams{
		Search:  queryParams.Get("search"),
		Filter:  queryParams.Get("filter"),
		Sort:    sort,
		Page:    page,
		PerPage: perPage,
	}
}

func buildFilterExpr(search, filter string, collection *core.Collection) string {
	var parts []string

	if search != "" {
		textFields := getTextFields(collection.Fields)
		var searchParts []string
		escapedSearch := strings.ReplaceAll(search, "\"", "\\\"")
		for _, field := range textFields {
			searchParts = append(searchParts, field+" ~ \""+escapedSearch+"\"")
		}
		if len(searchParts) > 0 {
			parts = append(parts, "("+strings.Join(searchParts, " || ")+")")
		}
	}

	if filter != "" {
		parts = append(parts, "("+filter+")")
	}

	return strings.Join(parts, " && ")
}
