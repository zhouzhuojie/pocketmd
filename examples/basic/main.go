package main

import (
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/zhouzhuojie/pocketmd"
)

func main() {
	app := pocketbase.New()

	// Register pocketmd with default options
	pocketmd.Register(app, pocketmd.Options{})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
