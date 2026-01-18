package pocketmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"

	"github.com/zhouzhuojie/pocketmd/render"
)

func registerRoutes(e *core.ServeEvent, app *pocketbase.PocketBase, opts Options) {
	prefix := strings.TrimSuffix(opts.Prefix, "/")

	// Landing page
	e.Router.GET(prefix, func(re *core.RequestEvent) error {
		return serveLanding(re, app, opts)
	})
	e.Router.GET(prefix+"/", func(re *core.RequestEvent) error {
		return serveLanding(re, app, opts)
	})

	// Static assets
	e.Router.GET(prefix+"/static/{file}", func(re *core.RequestEvent) error {
		return serveStatic(re)
	})

	// SSE endpoint for Datastar real-time updates
	e.Router.GET(prefix+"/api/realtime", func(re *core.RequestEvent) error {
		return serveSSE(re, app, opts)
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
		if !isCollectionAllowed(c.Name, opts.Collections) {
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
	if !isCollectionAllowed(collection.Name, opts.Collections) {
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
		// Exact match
		if cc.Name == collection.Name && len(cc.Columns) > 0 {
			return cc.Columns
		}
		// Pattern match
		if strings.HasSuffix(cc.Name, "*") {
			prefix := strings.TrimSuffix(cc.Name, "*")
			if strings.HasPrefix(collection.Name, prefix) && len(cc.Columns) > 0 {
				return cc.Columns
			}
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
	return collection.Name
}

func getCollectionDescription(collection *core.Collection, opts Options) string {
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
	if !isCollectionAllowed(collection.Name, opts.Collections) {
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

func isInvalidFilterErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "invalid filter expression") || strings.Contains(msg, "syntax error")
}

// serveSSE handles Server-Sent Events for Datastar real-time updates
func serveSSE(re *core.RequestEvent, app *pocketbase.PocketBase, opts Options) error {
	collectionName := re.Request.URL.Query().Get("collection")
	if collectionName == "" {
		return re.String(http.StatusBadRequest, "collection parameter required")
	}

	collection, err := app.FindCollectionByNameOrId(collectionName)
	if err != nil {
		return re.NotFoundError("Collection not found", err)
	}

	// Check collection whitelist
	if !isCollectionAllowed(collection.Name, opts.Collections) {
		return re.ForbiddenError("Collection not allowed", nil)
	}

	requestInfo, err := re.RequestInfo()
	if err != nil {
		return re.BadRequestError("Invalid request", err)
	}
	if collection.ListRule == nil && !requestInfo.HasSuperuserAuth() {
		return re.ForbiddenError("Access denied", nil)
	}

	params := parseQueryParams(re)
	filterExpr := buildFilterExpr(params.Search, params.Filter, collection)

	columns := getColumnsForCollection(collection, opts)

	invalidFilter := false
	if filterExpr != "" {
		if _, err := app.FindRecordsByFilter(collectionName, filterExpr, "", 1, 0); err != nil {
			if isInvalidFilterErr(err) {
				invalidFilter = true
			} else {
				return re.InternalServerError("Failed to validate filter", err)
			}
		}
	}

	recordMatchesFilter := func(recordId string) (bool, error) {
		if filterExpr == "" {
			return true, nil
		}
		if invalidFilter {
			return false, nil
		}
		escapedId := strings.ReplaceAll(recordId, "'", "\\'")
		combined := "(" + filterExpr + ") && id = '" + escapedId + "'"
		records, err := app.FindRecordsByFilter(collectionName, combined, "", 1, 0)
		if err != nil {
			if isInvalidFilterErr(err) {
				invalidFilter = true
				return false, nil
			}
			return false, err
		}
		return len(records) > 0, nil
	}

	formatElementsLines := func(html string) []string {
		normalized := strings.ReplaceAll(html, "\r\n", "\n")
		lines := strings.Split(normalized, "\n")
		out := make([]string, 0, len(lines))
		for _, line := range lines {
			out = append(out, "elements "+line)
		}
		return out
	}

	writeSSE := func(eventName string, dataLines []string) {
		_, _ = fmt.Fprintf(re.Response, "event: %s\n", eventName)
		for _, line := range dataLines {
			_, _ = fmt.Fprintf(re.Response, "data: %s\n", line)
		}
		_, _ = fmt.Fprint(re.Response, "\n")
		re.Response.(http.Flusher).Flush()
	}

	addClassToTag := func(html, tag, className string) string {
		open := "<" + tag
		var out strings.Builder
		i := 0
		for {
			idx := strings.Index(html[i:], open)
			if idx == -1 {
				out.WriteString(html[i:])
				break
			}
			idx += i
			out.WriteString(html[i:idx])
			end := strings.Index(html[idx:], ">")
			if end == -1 {
				out.WriteString(html[idx:])
				break
			}
			end += idx
			tagText := html[idx:end]
			if strings.Contains(tagText, `class="`) {
				tagText = strings.Replace(tagText, `class="`, `class="`+className+" ", 1)
			} else {
				tagText = tagText + ` class="` + className + `"`
			}
			out.WriteString(tagText)
			out.WriteByte('>')
			i = end + 1
		}
		return out.String()
	}

	applyRowAnimations := func(html string) string {
		html = addClassToTag(html, "tr", "row-updated")
		html = addClassToTag(html, "td", "cell-updated")
		return html
	}

	// Set SSE headers
	re.Response.Header().Set("Content-Type", "text/event-stream")
	re.Response.Header().Set("Cache-Control", "no-cache")
	re.Response.Header().Set("Connection", "keep-alive")
	re.Response.Header().Set("Access-Control-Allow-Origin", "*")

	// Create a channel to receive realtime events from PocketBase
	type RecordEvent struct {
		Action string
		Record *core.Record
	}
	events := make(chan RecordEvent, 100)

	enqueueEvent := func(action string, record *core.Record) {
		if record == nil {
			return
		}
		select {
		case events <- RecordEvent{Action: action, Record: record}:
		default:
			// Drop if the client can't keep up to avoid blocking writes.
		}
	}

	hookTags := []string{collection.Name, collection.Id}
	unsubCreate := app.OnRecordCreateRequest(hookTags...).BindFunc(func(e *core.RecordRequestEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		if canAccess, _ := app.CanAccessRecord(e.Record, requestInfo, collection.ListRule); canAccess {
			enqueueEvent("create", e.Record)
		}
		return nil
	})

	unsubUpdate := app.OnRecordUpdateRequest(hookTags...).BindFunc(func(e *core.RecordRequestEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		if canAccess, _ := app.CanAccessRecord(e.Record, requestInfo, collection.ListRule); canAccess {
			enqueueEvent("update", e.Record)
		}
		return nil
	})

	unsubDelete := app.OnRecordDeleteRequest(hookTags...).BindFunc(func(e *core.RecordRequestEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		if canAccess, _ := app.CanAccessRecord(e.Record, requestInfo, collection.ListRule); canAccess {
			enqueueEvent("delete", e.Record)
		}
		return nil
	})

	// Cleanup handlers when connection closes
	defer func() {
		app.OnRecordCreateRequest().Unbind(unsubCreate)
		app.OnRecordUpdateRequest().Unbind(unsubUpdate)
		app.OnRecordDeleteRequest().Unbind(unsubDelete)
	}()

	// Send initial connection event with Datastar format
	clientId := fmt.Sprintf("datastar-%d", time.Now().UnixNano())
	connectEvent := map[string]interface{}{
		"clientId":   clientId,
		"collection": collectionName,
		"payload":    "datastar",
	}
	connectJson, _ := json.Marshal(connectEvent)
	_, _ = fmt.Fprintf(re.Response, "event: PB_CONNECT\ndata: %s\n\n", connectJson)
	re.Response.(http.Flusher).Flush()

	// Keep connection open and send events
	ctx := re.Request.Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-events:
			if !ok {
				return nil
			}

			if invalidFilter {
				continue
			}

			if event.Action != "delete" {
				matches, err := recordMatchesFilter(event.Record.Id)
				if err != nil {
					continue
				}
				if !matches && event.Action != "create" {
					event.Action = "delete"
				} else if !matches {
					continue
				}
			}

			selector := `tr[data-id="` + event.Record.Id + `"]`

			if event.Action == "delete" {
				writeSSE("datastar-patch-elements", []string{
					"selector " + selector,
					"mode remove",
				})
				continue
			}

			rowHTML := applyRowAnimations(render.TableRowHTML(event.Record, columns))

			if event.Action == "create" {
				lines := []string{
					"selector tbody",
					"mode prepend",
				}
				lines = append(lines, formatElementsLines(rowHTML)...)
				writeSSE("datastar-patch-elements", lines)
				continue
			}

			lines := []string{
				"selector " + selector,
				"mode outer",
			}
			lines = append(lines, formatElementsLines(rowHTML)...)
			writeSSE("datastar-patch-elements", lines)
		}
	}
}
