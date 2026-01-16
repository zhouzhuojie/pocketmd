package pocketmd

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
)

func TestIsCollectionAllowed(t *testing.T) {
	tests := []struct {
		name           string
		collectionName string
		configs        []CollectionConfig
		want           bool
	}{
		{
			name:           "Empty config denies all",
			collectionName: "posts",
			configs:        []CollectionConfig{},
			want:           false,
		},
		{
			name:           "Exact match allowed",
			collectionName: "posts",
			configs:        []CollectionConfig{{Name: "posts"}},
			want:           true,
		},
		{
			name:           "Exact match denied",
			collectionName: "users",
			configs:        []CollectionConfig{{Name: "posts"}},
			want:           false,
		},
		{
			name:           "Wildcard match allowed",
			collectionName: "public_posts",
			configs:        []CollectionConfig{{Name: "public_*"}},
			want:           true,
		},
		{
			name:           "Wildcard match denied",
			collectionName: "private_posts",
			configs:        []CollectionConfig{{Name: "public_*"}},
			want:           false,
		},
		{
			name:           "Universal wildcard match",
			collectionName: "any_collection",
			configs:        []CollectionConfig{{Name: "*"}},
			want:           true,
		},
		{
			name:           "Multiple configs match",
			collectionName: "posts",
			configs:        []CollectionConfig{{Name: "users"}, {Name: "posts"}},
			want:           true,
		},
		{
			name:           "Mixed patterns",
			collectionName: "sys_log",
			configs:        []CollectionConfig{{Name: "posts"}, {Name: "sys_*"}},
			want:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isCollectionAllowed(tt.collectionName, tt.configs); got != tt.want {
				t.Errorf("isCollectionAllowed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetColumnsForCollection(t *testing.T) {
	// Setup mock collection
	collection := core.NewBaseCollection("posts")
	collection.Fields.Add(
		&core.TextField{Name: "title"},
		&core.TextField{Name: "author"},
		&core.NumberField{Name: "views"},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	// Base collection has Id field implicitly handled by PocketBase but not in Fields list usually?
	// Actually core.NewBaseCollection initializes Fields.
	// We need to check how getColumnsForCollection handles "id".
	// It appends "id" manually.

	tests := []struct {
		name       string
		collection *core.Collection
		configs    []CollectionConfig
		wantCols   []string // nil implies default
	}{
		{
			name:       "No config uses default",
			collection: collection,
			configs:    []CollectionConfig{},
			wantCols:   []string{"id", "title", "author", "views", "created", "updated"},
		},
		{
			name:       "Exact match custom columns",
			collection: collection,
			configs: []CollectionConfig{
				{Name: "posts", Columns: []string{"title", "views"}},
			},
			wantCols: []string{"title", "views"},
		},
		{
			name:       "Wildcard match custom columns",
			collection: collection,
			configs: []CollectionConfig{
				{Name: "pos*", Columns: []string{"author"}},
			},
			wantCols: []string{"author"},
		},
		{
			name:       "Exact takes precedence over wildcard (if ordered first)",
			collection: collection,
			configs: []CollectionConfig{
				{Name: "posts", Columns: []string{"title"}},
				{Name: "pos*", Columns: []string{"author"}},
			},
			wantCols: []string{"title"},
		},
		{
			name:       "Wildcard takes precedence if ordered first",
			collection: collection,
			configs: []CollectionConfig{
				{Name: "pos*", Columns: []string{"author"}},
				{Name: "posts", Columns: []string{"title"}},
			},
			wantCols: []string{"author"},
		},
		{
			name:       "Unrelated config ignored",
			collection: collection,
			configs: []CollectionConfig{
				{Name: "users", Columns: []string{"email"}},
			},
			wantCols: []string{"id", "title", "author", "views", "created", "updated"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := Options{Collections: tt.configs}
			got := getColumnsForCollection(tt.collection, opts)
			
			if len(got) != len(tt.wantCols) {
				t.Errorf("getColumnsForCollection() length = %v, want %v", len(got), len(tt.wantCols))
				return
			}
			for i, col := range got {
				if col != tt.wantCols[i] {
					t.Errorf("getColumnsForCollection()[%d] = %v, want %v", i, col, tt.wantCols[i])
				}
			}
		})
	}
}

// Helper to update collection name for tests
func setCollectionName(c *core.Collection, name string) *core.Collection {
	// core.Collection struct fields are public
	c.Name = name
	return c
}

func TestGetColumnsForCollectionWildcard(t *testing.T) {
	// Specific test for the new wildcard column behavior with different collection names
	col1 := core.NewBaseCollection("public_posts")
	col1.Fields.Add(&core.TextField{Name: "title"})
	
	col2 := core.NewBaseCollection("public_users")
	col2.Fields.Add(&core.TextField{Name: "name"})

	opts := Options{
		Collections: []CollectionConfig{
			{Name: "public_*", Columns: []string{"id", "custom"}},
		},
	}

	// For public_posts
	got1 := getColumnsForCollection(col1, opts)
	if len(got1) != 2 || got1[1] != "custom" {
		t.Errorf("Expected wildcard config to apply to public_posts, got %v", got1)
	}

	// For public_users
	got2 := getColumnsForCollection(col2, opts)
	if len(got2) != 2 || got2[1] != "custom" {
		t.Errorf("Expected wildcard config to apply to public_users, got %v", got2)
	}
}
