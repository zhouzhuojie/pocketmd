package main

import (
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/zhouzhuojie/pocketmd"
)

func main() {
	app := pocketbase.New()

	// Register pocketmd with basic options
	pocketmd.Register(app, pocketmd.Options{
		AllowedCollections: []string{"*"}, // Use "*" to allow all collections (not recommended for production)
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
