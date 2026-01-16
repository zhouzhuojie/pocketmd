package main

import (
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/zhouzhuojie/pocketmd"
)

func main() {
	app := pocketbase.New()

	// Register pocketmd with landing page and collection config
	pocketmd.Register(app, pocketmd.Options{
		Prefix:             "/pocketmd",
		EnableLanding:      true,
		AllowedCollections: []string{"users", "posts_*"}, // Whitelist collections (supports wildcards)
		Collections: []pocketmd.CollectionConfig{
			{
				Name:    "users",
				Columns: []string{"id", "email", "name", "created"},
			},
		},
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
