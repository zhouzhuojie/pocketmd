package pocketmd

import (
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

// Options configures the pocketmd plugin.
type Options struct {
	Prefix      string             // Route prefix, default "/pocketmd"
	Theme       string             // Custom CSS to inject (optional)
	Collections []CollectionConfig // Collection whitelist (required). Supports patterns (e.g. "posts", "public_*").
	// SEO Configuration
	SiteTitle       string // Site title for meta tags
	SiteDescription string // Site description for meta tags
	SiteKeywords    string // Site keywords for meta tags
	OGImage         string // Open Graph image URL
}

// CollectionConfig defines settings for a specific collection.
type CollectionConfig struct {
	Name    string   // Collection name (or pattern)
	Columns []string // Columns to display (nil = all columns)
}

// isCollectionAllowed checks if a collection name matches the whitelist.
// Patterns support prefix matching with * suffix (e.g., "public_*" matches "public_posts").
// A single "*" allows all collections.
func isCollectionAllowed(name string, configs []CollectionConfig) bool {
	if len(configs) == 0 {
		return false
	}
	for _, config := range configs {
		pattern := config.Name
		if pattern == "*" || pattern == name {
			return true
		}
		if strings.HasSuffix(pattern, "*") && strings.HasPrefix(name, strings.TrimSuffix(pattern, "*")) {
			return true
		}
	}
	return false
}

// Register adds pocketmd routes to a PocketBase app.
func Register(app *pocketbase.PocketBase, opts Options) {
	if opts.Prefix == "" {
		opts.Prefix = "/pocketmd"
	}

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		registerRoutes(e, app, opts)
		return e.Next()
	})
}
