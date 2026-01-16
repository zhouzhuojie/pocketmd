package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
	"github.com/pocketbase/pocketbase/tools/types"
	"github.com/zhouzhuojie/pocketmd"
)

func main() {
	app := pocketbase.New()

	pocketmd.Register(app, pocketmd.Options{
		Prefix: "/pocketmd",
		Collections: []pocketmd.CollectionConfig{
			{Name: "posts"},
			{Name: "products"},
			{Name: "extra_data_*"},
		},
	})

	// Register migrate command
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		// Enable auto migrations for development
		Automigrate: true,
	})

	// Bootstrap first (runs migrations and initializes app)
	if err := app.Bootstrap(); err != nil {
		log.Fatal(err)
	}

	// Create collections and seed data after bootstrap
	if err := seedData(app); err != nil {
		fmt.Printf("Seed error: %v\n", err)
	}

	// Start the server
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func seedData(app *pocketbase.PocketBase) error {
	rand.Seed(time.Now().UnixNano())

	// 1. Seed main 'posts' collection
	if err := seedPosts(app); err != nil {
		return err
	}

	// 2. Seed 'products' collection
	if err := seedProducts(app); err != nil {
		return err
	}

	// 3. Seed many generic collections to test UI scaling
	for i := 1; i <= 30; i++ {
		name := fmt.Sprintf("extra_data_%02d", i)
		if err := seedGeneric(app, name); err != nil {
			return err
		}
	}

	return nil
}

func seedPosts(app *pocketbase.PocketBase) error {
	collection, err := app.FindCollectionByNameOrId("posts")
	if err != nil {
		collection = core.NewBaseCollection("posts")
		collection.ListRule = types.Pointer("")
		collection.ViewRule = types.Pointer("")
		collection.Fields.Add(
			&core.TextField{Name: "title"},
			&core.TextField{Name: "author"},
			&core.NumberField{Name: "views"},
			&core.SelectField{Name: "class", Values: []string{"A", "AA", "AAA"}},
			&core.BoolField{Name: "verified"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		if err := app.Save(collection); err != nil {
			return fmt.Errorf("create posts: %w", err)
		}
		fmt.Println("Created 'posts' collection")
	}

	// Check count
	records, _ := app.FindRecordsByFilter("posts", "", "", 1, 0)
	if len(records) > 0 {
		return nil // Already seeded
	}

	titles := []string{"Hello World", "Test Post", "Sample Article", "Demo Entry", "Example Content"}
	authors := []string{"user1", "user2", "user3", "admin", "editor"}
	classes := []string{"A", "AA", "AAA"}

	fmt.Println("Seeding posts...")
	for i := 1; i <= 100; i++ {
		record := core.NewRecord(collection)
		record.Set("title", fmt.Sprintf("%s %d - %s", titles[rand.Intn(len(titles))], i, randomString(8)))
		record.Set("author", fmt.Sprintf("%s%d@example.com", authors[rand.Intn(len(authors))], rand.Intn(100)))
		record.Set("views", rand.Intn(10000))
		record.Set("class", classes[rand.Intn(len(classes))])
		record.Set("verified", rand.Float32() > 0.5)

		if err := app.Save(record); err != nil {
			return err
		}
	}
	return nil
}

func seedProducts(app *pocketbase.PocketBase) error {
	name := "products"
	collection, err := app.FindCollectionByNameOrId(name)
	if err != nil {
		collection = core.NewBaseCollection(name)
		collection.ListRule = types.Pointer("")
		collection.ViewRule = types.Pointer("")
		collection.Fields.Add(
			&core.TextField{Name: "name"},
			&core.TextField{Name: "sku"},
			&core.NumberField{Name: "price"},
			&core.BoolField{Name: "in_stock"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		if err := app.Save(collection); err != nil {
			return fmt.Errorf("create products: %w", err)
		}
		fmt.Printf("Created '%s' collection\n", name)
	}

	records, _ := app.FindRecordsByFilter(name, "", "", 1, 0)
	if len(records) > 0 {
		return nil
	}

	fmt.Println("Seeding products...")
	for i := 1; i <= 50; i++ {
		record := core.NewRecord(collection)
		record.Set("name", fmt.Sprintf("Product %d", i))
		record.Set("sku", fmt.Sprintf("SKU-%s-%d", randomString(3), i))
		record.Set("price", rand.Float64()*100)
		record.Set("in_stock", rand.Float32() > 0.2)
		if err := app.Save(record); err != nil {
			return err
		}
	}
	return nil
}

func seedGeneric(app *pocketbase.PocketBase, name string) error {
	collection, err := app.FindCollectionByNameOrId(name)
	if err != nil {
		collection = core.NewBaseCollection(name)
		collection.ListRule = types.Pointer("")
		collection.ViewRule = types.Pointer("")
		collection.Fields.Add(
			&core.TextField{Name: "data"},
			&core.NumberField{Name: "value"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		if err := app.Save(collection); err != nil {
			return fmt.Errorf("create %s: %w", name, err)
		}
		fmt.Printf("Created '%s' collection\n", name)
	}

	records, _ := app.FindRecordsByFilter(name, "", "", 1, 0)
	if len(records) > 0 {
		return nil
	}

	for i := 1; i <= 10; i++ {
		record := core.NewRecord(collection)
		record.Set("data", fmt.Sprintf("Random data %s", randomString(10)))
		record.Set("value", rand.Intn(1000))
		if err := app.Save(record); err != nil {
			return err
		}
	}
	return nil
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
