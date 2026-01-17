package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/zhouzhuojie/pocketmd"
)

// DemoPlugin demonstrates how to create a plugin that uses bindServerFunc
// without interfering with existing PocketBase server functions.
//
// KEY PRINCIPLE: Always call e.Next() to allow the middleware chain to continue!
// If you don't call e.Next(), subsequent handlers (including pocketmd) won't run.
type DemoPlugin struct {
	prefix string
}

func NewDemoPlugin(prefix string) *DemoPlugin {
	return &DemoPlugin{prefix: prefix}
}

// Register adds the demo plugin routes to the PocketBase app.
// This pattern shows how to properly chain multiple bindServerFunc handlers.
func (p *DemoPlugin) Register(app *pocketbase.PocketBase) {
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		// Register our routes FIRST
		p.registerRoutes(e)

		// CRITICAL: Call e.Next() to pass control to the next handler in the chain.
		// This allows pocketmd and other plugins to also handle requests.
		// Without this, the chain stops here and pocketmd routes won't work!
		return e.Next()
	})
}

func (p *DemoPlugin) registerRoutes(e *core.ServeEvent) {
	prefix := strings.TrimSuffix(p.prefix, "/")

	// Add a custom health check endpoint
	e.Router.GET(prefix+"/health", func(re *core.RequestEvent) error {
		return re.JSON(http.StatusOK, map[string]interface{}{
			"status":  "healthy",
			"service": "demo-plugin",
		})
	})

	// Add a custom info endpoint
	e.Router.GET(prefix+"/info", func(re *core.RequestEvent) error {
		return re.String(http.StatusOK, fmt.Sprintf("Demo Plugin v1.0 - Prefix: %s", p.prefix))
	})

	fmt.Printf("✓ DemoPlugin registered routes at %s\n", prefix)
}

func main() {
	app := pocketbase.New()

	// Plugin 1: Our demo plugin (registered FIRST)
	demoPlugin := NewDemoPlugin("/api/demo")
	demoPlugin.Register(app)

	// Plugin 2: PocketMD (registered SECOND)
	// This works because both plugins call e.Next()!
	pocketmd.Register(app, pocketmd.Options{
		Prefix: "/pocketmd",
		Collections: []pocketmd.CollectionConfig{
			{Name: "*"},
		},
	})

	fmt.Println("\n🚀 Server starting with multiple plugins...")
	fmt.Println("   - Demo plugin: /api/demo/health, /api/demo/info")
	fmt.Println("   - PocketMD: /pocketmd/{collection}")
	fmt.Println("\n   Both plugins work because each calls e.Next()!\n")

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
