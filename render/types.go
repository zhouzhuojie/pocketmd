package render

import "github.com/pocketbase/pocketbase/core"

// ServerParams holds the server-side query parameters applied to the view.
type ServerParams struct {
	Filter  string
	Search  string
	Sort    string
	PerPage int
	Page    int
	Error   string
}

func searchableFields(fields []core.Field) []string {
	var names []string
	for _, f := range fields {
		switch f.Type() {
		case "text", "email", "url", "select":
			names = append(names, f.GetName())
		}
	}
	return names
}
