package test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/pocketbase/pocketbase/core"

	"github.com/zhouzhuojie/pocketmd/render"
)

// Helper to parse HTML strings into a goquery document
func parseHTML(t *testing.T, html string) *goquery.Document {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("Failed to parse HTML: %v", err)
	}
	return doc
}

func TestMarkdownFormat(t *testing.T) {
	columns := []string{"id", "title", "status"}
	md := render.Markdown(nil, columns, render.ServerParams{})

	if !strings.Contains(md, "| id | title | status |") {
		t.Errorf("Expected header row, got: %s", md)
	}
	if !strings.Contains(md, "|---|---|---|") {
		t.Errorf("Expected separator row, got: %s", md)
	}
}

func TestHTMLContainsTable(t *testing.T) {
	html := render.TablePage("test", nil, []string{"id", "name"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	if doc.Find("table#data").Length() == 0 {
		t.Error("Expected table element with id 'data'")
	}
	if doc.Find("th[data-col='id']").Length() == 0 {
		t.Error("Expected id column header (th with data-col='id')")
	}
	// Check for th-content class inside the th
	if doc.Find("th[data-col='id'] .th-content").Length() == 0 {
		t.Error("Expected th-content div inside header")
	}
	if doc.Find("th[data-col='name']").Length() == 0 {
		t.Error("Expected name column header")
	}
}

func TestHTMLTuiStyling(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Check for container
	if doc.Find(".app-container").Length() == 0 {
		t.Error("Expected element with class 'app-container'")
	}

	// Check for filter input
	if doc.Find("#filter-input").Length() == 0 {
		t.Error("Expected filter input element")
	}

	// Check for syntax dropdown
	if doc.Find(".syntax-dropdown").Length() == 0 {
		t.Error("Expected syntax dropdown element")
	}

	// Check for syntax toggle button
	if doc.Find("#syntax-toggle").Length() == 0 {
		t.Error("Expected syntax toggle button")
	}

	// Check that old examples section is NOT present
	if doc.Find(".examples-title").Length() > 0 || doc.Find(".example-item").Length() > 0 {
		t.Error("Should not have hardcoded example items")
	}
}

func TestHTMLFilterTooltip(t *testing.T) {
	// Create collection with multiple field types to enable grouping examples
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(
		&core.TextField{Name: "title"},
		&core.NumberField{Name: "views"},
	)

	html := render.TablePage("posts", nil, []string{"id", "title", "views"}, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	// Check for dropdown header
	if !strings.Contains(doc.Find("#syntax-toggle").Text(), "Syntax Guide") {
		t.Error("Expected 'Syntax Guide' text in dropdown toggle")
	}

	// Check for grouping examples section (now COMPLEX)
	foundComplex := false
	doc.Find(".syntax-label").Each(func(i int, s *goquery.Selection) {
		if s.Text() == "COMPLEX" {
			foundComplex = true
		}
	})
	if !foundComplex {
		t.Error("Expected COMPLEX section in dropdown")
	}

	// Check for presence of complex filter buttons
	// We check if there are buttons that look like complex filters
	complexButtons := doc.Find(".syntax-group:has(.syntax-label:contains('COMPLEX')) .syntax-btn")
	if complexButtons.Length() < 2 {
		t.Error("Expected at least 2 complex filter examples")
	}
}

func TestHTMLFilterTooltipWithFields(t *testing.T) {
	// Create collection with different field types
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(
		&core.TextField{Name: "title"},
		&core.NumberField{Name: "views"},
		&core.SelectField{Name: "status", Values: []string{"active", "pending", "archived"}},
	)

	html := render.TablePage("posts", nil, []string{"id", "title", "views", "status"}, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	// Helper to find button with specific data-filter
	hasFilter := func(filter string) bool {
		found := false
		doc.Find("button.syntax-btn").Each(func(i int, s *goquery.Selection) {
			if val, exists := s.Attr("data-filter"); exists && val == filter {
				found = true
			}
		})
		return found
	}

	// Should contain field-specific examples
	if !hasFilter("title ~ 'pattern'") {
		t.Error("Expected text field example: title ~ 'pattern'")
	}
	// Note: View.templ hardcodes > 10 for number examples
	if !hasFilter("views > 10") {
		t.Error("Expected number field example: views > 10")
	}
	if !hasFilter("status = 'active'") {
		t.Error("Expected select field example: status = 'active'")
	}

	// Check for group labels (text, number, select)
	// We can check if labels exist that contain the field name and type
	// Label format in templ: { f.GetName() } ({ f.Type() })
	labels := doc.Find(".syntax-label").Map(func(i int, s *goquery.Selection) string {
		return s.Text()
	})

	hasLabel := func(target string) bool {
		for _, l := range labels {
			if strings.Contains(l, target) {
				return true
			}
		}
		return false
	}

	if !hasLabel("title (text)") {
		t.Error("Expected label for 'title (text)'")
	}
	if !hasLabel("views (number)") {
		t.Error("Expected label for 'views (number)'")
	}
	if !hasLabel("status (select)") {
		t.Error("Expected label for 'status (select)'")
	}
}

func TestHTMLFilterSection(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Check for filter group
	if doc.Find(".input-group.filter-group").Length() == 0 {
		t.Error("Expected element with classes 'input-group' and 'filter-group'")
	}

	// Check that filter label doesn't have verbose text
	if strings.Contains(doc.Text(), "PocketBase syntax") {
		t.Error("Should not have verbose PocketBase syntax text")
	}
}

func TestLandingPage(t *testing.T) {
	collections := []string{"users", "posts"}
	html := render.LandingPage(collections, "/pocketmd")
	doc := parseHTML(t, html)

	if !strings.Contains(doc.Find("h1").Text(), "PocketMD") {
		t.Error("Expected PocketMD title in h1")
	}

	// Check links
	userLink := doc.Find("a[href='/pocketmd/users']")
	if userLink.Length() == 0 {
		t.Error("Expected link to /pocketmd/users")
	}
	if !strings.Contains(userLink.Text(), "users") {
		t.Error("Expected user link to contain text 'users'")
	}

	postLink := doc.Find("a[href='/pocketmd/posts']")
	if postLink.Length() == 0 {
		t.Error("Expected link to /pocketmd/posts")
	}
}

func TestLandingPageMarkdown(t *testing.T) {
	collections := []string{"users", "posts"}
	prefix := "/pocketmd"
	md := render.LandingMarkdown(collections, prefix)

	// Check header
	if !strings.Contains(md, "# PocketMD") {
		t.Error("Expected # PocketMD header")
	}

	// Check collections list
	if !strings.Contains(md, "- [users](/pocketmd/users)") {
		t.Error("Expected markdown link for users")
	}
	if !strings.Contains(md, "- [posts](/pocketmd/posts)") {
		t.Error("Expected markdown link for posts")
	}

	// Check documentation section
	if !strings.Contains(md, "## API Documentation for AI Agents") {
		t.Error("Expected documentation header")
	}
	if !strings.Contains(md, "query parameters") {
		t.Error("Expected mention of query parameters")
	}
	// Check for specific params
	expectedParams := []string{"search", "filter", "sort", "page", "per_page"}
	for _, p := range expectedParams {
		if !strings.Contains(md, "`"+p+"`") {
			t.Errorf("Expected documentation for parameter: %s", p)
		}
	}
}

func TestMarkdownQueryParams(t *testing.T) {
	params := render.ServerParams{
		Search:  "test",
		Filter:  "views>100",
		Sort:    "-created",
		Page:    2,
		PerPage: 25,
	}
	columns := []string{"id", "title"}
	md := render.Markdown(nil, columns, params)

	expected := "<!-- Server-side params: search=test filter=views>100 sort=-created per_page=25 page=2 -->"
	if !strings.Contains(md, expected) {
		t.Errorf("Expected markdown to contain params comment:\nExpected: %s\nGot: %s", expected, md)
	}

	// Verify emptiness check works too
	emptyParams := render.ServerParams{Page: 1, PerPage: 50} // Defaults should not show
	mdEmpty := render.Markdown(nil, columns, emptyParams)
	if strings.Contains(mdEmpty, "<!-- Server-side params:") {
		t.Error("Should not show params comment for default values")
	}
}

func TestStaticCSS(t *testing.T) {
	content, contentType, err := render.Static(render.StyleHash)
	if err != nil {
		t.Fatalf("Failed to load style.css: %v", err)
	}
	if contentType != "text/css; charset=utf-8" {
		t.Errorf("Expected CSS content type, got: %s", contentType)
	}
	if !strings.Contains(content, ":root") {
		t.Error("Expected CSS variables")
	}
}

func TestStaticJS(t *testing.T) {
	content, contentType, err := render.Static(render.TableJSHash)
	if err != nil {
		t.Fatalf("Failed to load table.js: %v", err)
	}
	if contentType != "application/javascript; charset=utf-8" {
		t.Errorf("Expected JS content type, got: %s", contentType)
	}
	if !strings.Contains(content, "handleRealtimeUpdate") {
		t.Error("Expected handleRealtimeUpdate function for Datastar SSE")
	}
}

func TestHashedAssets(t *testing.T) {
	// Verify that hashed asset names are properly generated
	if !strings.HasPrefix(render.StyleHash, "style.") || !strings.HasSuffix(render.StyleHash, ".css") {
		t.Errorf("StyleHash should be style.*.css, got: %s", render.StyleHash)
	}
	if !strings.HasPrefix(render.TableJSHash, "table.") || !strings.HasSuffix(render.TableJSHash, ".js") {
		t.Errorf("TableJSHash should be table.*.js, got: %s", render.TableJSHash)
	}
	if !strings.HasPrefix(render.TanstackHash, "tanstack-table.esm.") || !strings.HasSuffix(render.TanstackHash, ".js") {
		t.Errorf("TanstackHash should be tanstack-table.esm.*.js, got: %s", render.TanstackHash)
	}
}

func TestHTMLWithHashedAssets(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Verify that hashed asset URLs are used in link/script tags
	if doc.Find("link[href*='"+render.StyleHash+"']").Length() == 0 {
		t.Errorf("Expected link tag with hashed style: %s", render.StyleHash)
	}
	if doc.Find("script[src*='"+render.TableJSHash+"']").Length() == 0 {
		t.Errorf("Expected script tag with hashed table.js: %s", render.TableJSHash)
	}
	if doc.Find("script[src*='"+render.TanstackHash+"']").Length() == 0 {
		t.Errorf("Expected script tag with hashed tanstack-table: %s", render.TanstackHash)
	}
}

func TestHTMLWithRecords(t *testing.T) {
	// Create mock records
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(
		&core.TextField{Name: "title"},
		&core.TextField{Name: "author"},
		&core.NumberField{Name: "views"},
	)

	records := []*core.Record{
		core.NewRecord(collection),
		core.NewRecord(collection),
	}
	records[0].Set("title", "Hello World")
	records[0].Set("author", "user1")
	records[0].Set("views", 100)
	records[1].Set("title", "Test Post")
	records[1].Set("author", "user2")
	records[1].Set("views", 200)

	columns := []string{"id", "title", "author", "views"}
	html := render.TablePage("posts", records, columns, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	// Check row count (2 records)
	if doc.Find("tbody tr").Length() != 2 {
		t.Error("Expected 2 rows in tbody")
	}

	// Check content
	if !strings.Contains(doc.Find("tbody").Text(), "Hello World") {
		t.Error("Expected first record title")
	}
	if !strings.Contains(doc.Find("tbody").Text(), "Test Post") {
		t.Error("Expected second record title")
	}
}

func TestHTMLWithFilter(t *testing.T) {
	params := render.ServerParams{
		Filter:  "views > 100",
		PerPage: 50,
		Page:    1,
	}
	html := render.TablePage("posts", nil, []string{"id", "title", "views"}, "/pocketmd", "", params, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Check that filter input has value
	val, exists := doc.Find("#filter-input").Attr("value")
	if !exists || val != "views > 100" {
		t.Errorf("Expected filter input value 'views > 100', got '%s'", val)
	}
}

func TestHTMLWithEmptyRecords(t *testing.T) {
	columns := []string{"id", "title", "views"}
	html := render.TablePage("posts", nil, columns, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	if doc.Find("table#data").Length() == 0 {
		t.Error("Expected table element")
	}
	if doc.Find("thead").Length() == 0 {
		t.Error("Expected thead element")
	}
	if doc.Find("tbody").Length() == 0 {
		t.Error("Expected tbody element")
	}
	// Should have headers
	if doc.Find("th[data-col='id']").Length() == 0 {
		t.Error("Expected id column header")
	}
}

func TestHTMLWithSpecialCharacters(t *testing.T) {
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(&core.TextField{Name: "title"})

	records := []*core.Record{
		core.NewRecord(collection),
	}
	records[0].Set("title", "Test <script>alert('xss')</script>")

	columns := []string{"id", "title"}
	html := render.TablePage("posts", records, columns, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	// GoQuery .Text() returns the text content, stripped of tags.
	// If the script was inserted as raw HTML, .Text() would just be content.
	// However, we want to ensure the cell *structure* doesn't contain a script tag.

	cell := doc.Find("tbody tr td").Eq(1) // 2nd column is title
	if cell.Find("script").Length() > 0 {
		t.Error("Script tag should not act as an element (should be escaped)")
	}

	// The text content should include the characters of the script tag
	text := cell.Text()
	if !strings.Contains(text, "<script>") {
		t.Error("Expected text content to show the escaped script tags")
	}
}

func TestHTMLWithQuotes(t *testing.T) {
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(&core.TextField{Name: "title"})

	records := []*core.Record{
		core.NewRecord(collection),
	}
	records[0].Set("title", `Test with "quotes" and 'single quotes'`)

	columns := []string{"id", "title"}
	html := render.TablePage("posts", records, columns, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	if !strings.Contains(doc.Text(), `Test with "quotes" and 'single quotes'`) {
		t.Error("Expected content with quotes to be rendered")
	}
}

func TestHTMLWithLongText(t *testing.T) {
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(&core.TextField{Name: "content"})

	records := []*core.Record{
		core.NewRecord(collection),
	}
	longText := ""
	for range 500 {
		longText += "abcdefghij"
	}
	records[0].Set("content", longText)

	columns := []string{"id", "content"}
	html := render.TablePage("posts", records, columns, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	// Long text is now wrapped in .cell-content with truncated span inside
	span := doc.Find("tbody tr td .cell-content span[title]")
	if span.Length() == 0 {
		t.Error("Expected span with title attribute for long text")
	}
	titleVal, _ := span.Attr("title")
	if !strings.HasPrefix(titleVal, "abcdefghij") {
		t.Error("Expected full text in title attribute, got: " + titleVal[:50])
	}

	// Displayed text should be shorter
	if len(span.Text()) >= len(longText) {
		t.Error("Expected text to be truncated")
	}
}

func TestHTMLWithNumbers(t *testing.T) {
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(
		&core.NumberField{Name: "views"},
		&core.NumberField{Name: "price"},
	)

	records := []*core.Record{
		core.NewRecord(collection),
	}
	records[0].Set("views", 12345)
	records[0].Set("price", 99.99)

	columns := []string{"id", "views", "price"}
	html := render.TablePage("posts", records, columns, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	if doc.Find(".type-number").Length() < 1 { // Assuming numbers get a class, strictly speaking view.templ uses it for float
		// Check text usage
		text := doc.Find("tbody").Text()
		if !strings.Contains(text, "12345") {
			t.Error("Expected integer value 12345")
		}
		if !strings.Contains(text, "99.99") {
			t.Error("Expected decimal value 99.99")
		}
	}
}

func TestHTMLWithBoolean(t *testing.T) {
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(&core.BoolField{Name: "active"})

	records := []*core.Record{
		core.NewRecord(collection),
		core.NewRecord(collection),
	}
	records[0].Set("active", true)
	records[1].Set("active", false)

	columns := []string{"id", "active"}
	html := render.TablePage("posts", records, columns, "/pocketmd", "", render.ServerParams{}, collection.Fields, render.SEOData{})
	doc := parseHTML(t, html)

	// Boolean values are wrapped in .cell-content with type-bool-* classes
	trueCell := doc.Find("tbody tr").Eq(0).Find(".cell-content .type-bool-true")
	if trueCell.Length() == 0 || !strings.Contains(trueCell.Text(), "TRUE") {
		t.Error("Expected TRUE text in first row")
	}
	falseCell := doc.Find("tbody tr").Eq(1).Find(".cell-content .type-bool-false")
	if falseCell.Length() == 0 || !strings.Contains(falseCell.Text(), "FALSE") {
		t.Error("Expected FALSE text in second row")
	}
}

func TestMarkdownWithEmptyData(t *testing.T) {
	md := render.Markdown(nil, []string{"id", "title", "status"}, render.ServerParams{})

	if !strings.Contains(md, "| id | title | status |") {
		t.Error("Expected markdown header row")
	}
	if !strings.Contains(md, "|---|---|---|") {
		t.Error("Expected markdown separator row")
	}
}

func TestMarkdownWithRecords(t *testing.T) {
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(&core.TextField{Name: "title"})

	records := []*core.Record{
		core.NewRecord(collection),
		core.NewRecord(collection),
	}
	records[0].Set("title", "First Post")
	records[1].Set("title", "Second Post")

	md := render.Markdown(records, []string{"id", "title"}, render.ServerParams{})

	if !strings.Contains(md, "First Post") {
		t.Error("Expected first record in markdown")
	}
	if !strings.Contains(md, "Second Post") {
		t.Error("Expected second record in markdown")
	}
}

func TestServerParamsPagination(t *testing.T) {
	tests := []struct {
		name     string
		params   render.ServerParams
		expected string
		selector string
	}{
		{
			name:     "first page",
			params:   render.ServerParams{Page: 1, PerPage: 50},
			expected: "1",
			selector: ".page-info",
		},
		{
			name:     "custom per page",
			params:   render.ServerParams{Page: 1, PerPage: 100},
			expected: "100",
			selector: "#per-page-select option[selected]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := render.TablePage("posts", nil, []string{"id"}, "/pocketmd", "", tt.params, nil, render.SEOData{})
			doc := parseHTML(t, html)

			actual := doc.Find(tt.selector).Text()
			if strings.TrimSpace(actual) != tt.expected {
				t.Errorf("Expected %s to contain %q, got %q", tt.selector, tt.expected, actual)
			}
		})
	}
}

// === Datastar Migration Tests ===
// These tests verify Datastar attributes are present in the rendered HTML

func TestDatastarScriptIncluded(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Datastar script should be included
	script := doc.Find("script[src*='datastar']")
	if script.Length() == 0 {
		t.Error("Expected Datastar script to be included in HTML output")
	}
}

func TestDatastarDataStore(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// data-store attribute should be present for state management
	store := doc.Find("[data-store]")
	if store.Length() == 0 {
		t.Error("Expected data-store attribute for Datastar state management")
	}
}

func TestDatastarCopyButtonWithDataOnClick(t *testing.T) {
	// Create mock records with ID field
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(&core.TextField{Name: "title"})

	records := []*core.Record{
		core.NewRecord(collection),
	}
	records[0].Set("id", "test_id_123")
	records[0].Set("title", "Test Post")

	html := render.TablePage("posts", records, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Copy buttons should have data-on:click attribute
	copyBtns := doc.Find(".cell-copy-btn, .inline-copy-btn")
	if copyBtns.Length() == 0 {
		t.Error("Expected copy buttons in table")
	}

	found := false
	copyBtns.Each(func(i int, s *goquery.Selection) {
		if _, exists := s.Attr("data-on:click"); exists {
			found = true
		}
	})

	if !found {
		t.Error("Expected copy buttons to have data-on:click attribute for Datastar")
	}
}

func TestDatastarSearchWithDataOnInput(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Search input should have data-model (Datastar binding) or data-on:input/data-on:keyup
	searchInput := doc.Find("#global-search")
	if searchInput.Length() == 0 {
		t.Error("Expected global search input")
	}

	hasDatastarBinding := false
	hasDatastarEvent := false
	searchInput.Each(func(i int, s *goquery.Selection) {
		if _, exists := s.Attr("data-model"); exists {
			hasDatastarBinding = true
		}
		if _, exists := s.Attr("data-on:input"); exists {
			hasDatastarEvent = true
		}
		if _, exists := s.Attr("data-on:keyup"); exists {
			hasDatastarEvent = true
		}
	})

	if !hasDatastarBinding && !hasDatastarEvent {
		t.Error("Expected search input to have data-model, data-on:input, or data-on:keyup for Datastar")
	}
}

func TestDatastarPaginationWithDataOnClick(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{Page: 2}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Pagination buttons should have data-on:click
	paginationBtns := doc.Find("#prev-btn, #next-btn")
	if paginationBtns.Length() == 0 {
		t.Error("Expected pagination buttons")
	}

	found := false
	paginationBtns.Each(func(i int, s *goquery.Selection) {
		if _, exists := s.Attr("data-on:click"); exists {
			found = true
		}
	})

	if !found {
		t.Error("Expected pagination buttons to have data-on:click for Datastar")
	}
}

func TestDatastarSSEContainer(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Container for SSE events should exist
	sseContainer := doc.Find("[data-sse], [data-sse-closer]")
	if sseContainer.Length() == 0 {
		t.Error("Expected data-sse or data-sse-closer attribute for real-time updates")
	}
}

func TestDatastarSSEIncludesParams(t *testing.T) {
	params := render.ServerParams{
		Search:  "topicA",
		Filter:  "views > 10",
		Sort:    "-updated",
		Page:    2,
		PerPage: 100,
	}
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", params, nil, render.SEOData{})
	doc := parseHTML(t, html)

	live := doc.Find("#live-indicator")
	if live.Length() == 0 {
		t.Fatal("Expected live indicator element")
	}
	sseURL, exists := live.Attr("data-sse")
	if !exists {
		t.Fatal("Expected data-sse attribute")
	}

	if !strings.Contains(sseURL, "search="+url.QueryEscape(params.Search)) {
		t.Error("Expected data-sse to include search param")
	}
	if !strings.Contains(sseURL, "filter="+url.QueryEscape(params.Filter)) {
		t.Error("Expected data-sse to include filter param")
	}
	if !strings.Contains(sseURL, "sort="+url.QueryEscape(params.Sort)) {
		t.Error("Expected data-sse to include sort param")
	}
	if !strings.Contains(sseURL, "page=2") {
		t.Error("Expected data-sse to include page param")
	}
	if !strings.Contains(sseURL, "per_page=100") {
		t.Error("Expected data-sse to include per_page param")
	}
}

func TestDatastarNoInlineOnclick(t *testing.T) {
	html := render.TablePage("posts", nil, []string{"id", "title"}, "/pocketmd", "", render.ServerParams{}, nil, render.SEOData{})
	doc := parseHTML(t, html)

	// Verify no inline onclick handlers (should be replaced by data-on:click)
	hasOnclick := false
	doc.Find("tbody button").Each(func(i int, s *goquery.Selection) {
		if _, exists := s.Attr("onclick"); exists {
			hasOnclick = true
		}
	})

	if hasOnclick {
		t.Error("Found inline onclick handlers - should be using data-on:click for Datastar")
	}
}
