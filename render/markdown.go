package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

// Markdown generates a markdown table from records.
func Markdown(records []*core.Record, columns []string, params ServerParams) string {
	if len(columns) == 0 {
		return ""
	}

	var sb strings.Builder

	// Add server-side params as comment if present
	if params.Filter != "" || params.Search != "" || params.Sort != "" || params.PerPage != 50 || params.Page != 1 {
		sb.WriteString("<!-- Server-side params:")
		appendParam(&sb, "search", params.Search)
		appendParam(&sb, "filter", params.Filter)
		appendParam(&sb, "sort", params.Sort)
		if params.PerPage != 50 {
			appendIntParam(&sb, "per_page", params.PerPage)
		}
		if params.Page != 1 {
			appendIntParam(&sb, "page", params.Page)
		}
		sb.WriteString(" -->\n")
	}

	// Header row
	sb.WriteString("|")
	for _, col := range columns {
		sb.WriteString(" ")
		sb.WriteString(col)
		sb.WriteString(" |")
	}
	sb.WriteString("\n")

	// Separator row
	sb.WriteString("|")
	for range columns {
		sb.WriteString("---|")
	}
	sb.WriteString("\n")

	// Data rows
	for _, record := range records {
		sb.WriteString("|")
		for _, col := range columns {
			sb.WriteString(" ")
			sb.WriteString(formatValue(record, col))
			sb.WriteString(" |")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func appendParam(sb *strings.Builder, key, value string) {
	if value == "" {
		return
	}
	sb.WriteString(" ")
	sb.WriteString(key)
	sb.WriteString("=")
	sb.WriteString(value)
}

func appendIntParam(sb *strings.Builder, key string, value int) {
	sb.WriteString(" ")
	sb.WriteString(key)
	sb.WriteString("=")
	sb.WriteString(strconv.Itoa(value))
}

func formatValue(record *core.Record, column string) string {
	if column == "id" {
		return record.Id
	}

	val := record.Get(column)
	if val == nil {
		return ""
	}

	str := fmt.Sprintf("%v", val)
	// Escape pipe characters for markdown
	str = strings.ReplaceAll(str, "|", "\\|")
	// Replace newlines with space
	str = strings.ReplaceAll(str, "\n", " ")
	str = strings.ReplaceAll(str, "\r", "")

	return str
}

// LandingMarkdown generates a markdown landing page with documentation.
func LandingMarkdown(collections []string, prefix string) string {
	var sb strings.Builder

	sb.WriteString("# PocketMD\n\n")
	sb.WriteString("Available collections:\n\n")

	for _, c := range collections {
		sb.WriteString(fmt.Sprintf("- [%s](%s/%s)\n", c, prefix, c))
	}

	sb.WriteString("\n## API Documentation for AI Agents\n\n")
	sb.WriteString("You can interact with the collection routes using the following query parameters:\n\n")
	sb.WriteString("- `search`: Global search across all text fields. Example: `?search=term`\n")
	sb.WriteString("- `filter`: Filter records using PocketBase syntax. Example: `?filter=views>100 && active=true`\n")
	sb.WriteString("- `sort`: Sort records. Use `-` for descending. Example: `?sort=-created`\n")
	sb.WriteString("- `page`: Page number (default 1). Example: `?page=2`\n")
	sb.WriteString("- `per_page`: Records per page (default 50). Example: `?per_page=100`\n")
	sb.WriteString("\nWhen requesting these routes, ensure you set `Accept: text/markdown` header to receive markdown formatted tables.\n")

	// Example usage
	exampleCollection := "posts"
	if len(collections) > 0 {
		exampleCollection = collections[0]
	}

	sb.WriteString("\n## Example Usage\n\n")
	sb.WriteString("### Get Collection as Markdown\n")
	sb.WriteString("```bash\n")
	sb.WriteString(fmt.Sprintf("curl -H \"Accept: text/markdown\" \"http://localhost:8090%s/%s\"\n", prefix, exampleCollection))
	sb.WriteString("```\n\n")

	sb.WriteString("### Get Collection as JSON\n")
	sb.WriteString("```bash\n")
	sb.WriteString(fmt.Sprintf("curl -H \"Accept: application/json\" \"http://localhost:8090%s/%s\"\n", prefix, exampleCollection))
	sb.WriteString("```\n")

	return sb.String()
}

// SingleRecordMarkdown generates markdown for a single record.
func SingleRecordMarkdown(record *core.Record, columns []string) string {
	if record == nil || len(columns) == 0 {
		return ""
	}

	var sb strings.Builder

	sb.WriteString("# Record: ")
	sb.WriteString(record.Id)
	sb.WriteString("\n\n")

	// Output as key-value pairs
	for _, col := range columns {
		sb.WriteString("**")
		sb.WriteString(col)
		sb.WriteString("**: ")
		sb.WriteString(formatValue(record, col))
		sb.WriteString("\n\n")
	}

	return sb.String()
}
