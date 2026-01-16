package main

import (
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/zhouzhuojie/pocketmd"
)

func main() {
	app := pocketbase.New()

	// Register pocketmd with custom theme
	pocketmd.Register(app, pocketmd.Options{
		Prefix:             "/tables",
		AllowedCollections: []string{"*"}, // Use "*" to allow all collections (not recommended for production)
		Theme: `
			:root {
				--bg: #0f172a;
				--bg-secondary: #1e293b;
				--text: #f1f5f9;
				--text-muted: #94a3b8;
				--border: #334155;
				--accent: #38bdf8;
				--row-hover: #1e293b;
			}
		`,
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
