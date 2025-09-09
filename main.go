package main

import (
	"fmt"
	"log"

	"Customer-Relationship-Management/database"
	"Customer-Relationship-Management/lead"
	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupRoutes(app *fiber.App) {
	app.Get("/api/v1/lead", lead.GetLeads)
	app.Get("/api/v1/lead/:id", lead.GetLead)
	app.Post("/api/v1/lead", lead.NewLead)
	app.Put("/api/v1/lead/:id", lead.UpdateLead)
	app.Delete("/api/v1/lead/:id", lead.DeleteLead)
}

func initDatabase() {
	var err error
	database.DBConn, err = gorm.Open(sqlite.Open("leads.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	fmt.Println("Connection opened to database")
	if err := database.DBConn.AutoMigrate(&lead.Lead{}); err != nil {
		panic(err)
	}
	fmt.Println("Database Migrated")
}

func seedData() {
	var count int64
	database.DBConn.Model(&lead.Lead{}).Count(&count)
	if count == 0 {
		sampleLeads := []lead.Lead{
			{Name: "Alice", Company: "Google", Email: "alice@google.com", Phone: "+123456789"},
			{Name: "Bob", Company: "Microsoft", Email: "bob@microsoft.com", Phone: "+987654321"},
		}
		for _, l := range sampleLeads {
			database.DBConn.Create(&l)
		}
		fmt.Println("Seed data added")
	}
}

func main() {
	app := fiber.New()

	// Logging middleware
	app.Use(func(c *fiber.Ctx) error {
		log.Printf("[%s] %s\n", c.Method(), c.Path())
		return c.Next()
	})

	initDatabase()
	seedData()
	setupRoutes(app)

	sqlDB, err := database.DBConn.DB()
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	if err := app.Listen(":3000"); err != nil {
		panic(err)
	}
}
