package render

import (
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
)

func TestSearchableFields(t *testing.T) {
	fields := []core.Field{
		&core.TextField{Name: "title"},
		&core.NumberField{Name: "views"},
		&core.EmailField{Name: "author"},
		&core.BoolField{Name: "verified"},
		&core.SelectField{Name: "class"},
	}

	got := searchableFields(fields)
	want := []string{"title", "author", "class"}

	if len(got) != len(want) {
		t.Fatalf("expected %d fields, got %d", len(want), len(got))
	}

	for i, name := range want {
		if got[i] != name {
			t.Fatalf("expected %q at index %d, got %q", name, i, got[i])
		}
	}
}

func TestTableRowHTML(t *testing.T) {
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(&core.TextField{Name: "title"})
	record := core.NewRecord(collection)
	record.Id = "rec_123"
	record.Set("title", "Hello")

	html := TableRowHTML(record, []string{"id", "title"})
	if !strings.Contains(html, `data-id="rec_123"`) {
		t.Fatalf("expected row to contain data-id, got: %s", html)
	}
	if !strings.Contains(html, `data-col="title"`) {
		t.Fatalf("expected row to contain title column, got: %s", html)
	}
}

func TestStaticContentType(t *testing.T) {
	_, contentType, err := Static("style.css")
	if err != nil {
		t.Fatalf("expected style.css to be embedded: %v", err)
	}
	if contentType != "text/css; charset=utf-8" {
		t.Fatalf("expected css content-type, got %s", contentType)
	}
}
