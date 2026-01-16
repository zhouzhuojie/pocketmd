package render

import "github.com/pocketbase/pocketbase/core"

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
