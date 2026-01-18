package render

import (
	"context"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

// SEOData contains SEO-related metadata for pages
type SEOData struct {
	Title        string
	Description  string
	Keywords     string
	OGImage      string
	CanonicalURL string
}

// TablePage generates an interactive HTML table view using Templ.
func TablePage(collection string, records []*core.Record, columns []string, prefix, customCSS string, params ServerParams, fields []core.Field, seo SEOData) string {
	if seo.Title == "" {
		seo.Title = collection + " - PocketMD"
	}
	component := TableView(collection, records, columns, prefix, customCSS, params, fields, seo)

	var sb strings.Builder
	if err := component.Render(context.Background(), &sb); err != nil {
		// Fallback or error handling
		return "Error rendering template: " + err.Error()
	}
	return sb.String()
}

// TableRowHTML renders a single table row as HTML for realtime updates.
func TableRowHTML(record *core.Record, columns []string) string {
	component := TableRow(record, columns)

	var sb strings.Builder
	if err := component.Render(context.Background(), &sb); err != nil {
		return "Error rendering template: " + err.Error()
	}
	return sb.String()
}

// LandingPage generates a simple landing page listing collections using Templ.
func LandingPage(collections []string, prefix string) string {
	component := LandingView(collections, prefix)

	var sb strings.Builder
	if err := component.Render(context.Background(), &sb); err != nil {
		return "Error rendering template: " + err.Error()
	}
	return sb.String()
}
