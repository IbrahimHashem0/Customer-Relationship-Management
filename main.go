package main

import (
	"github.com/IbrahimHashem0/Customer-Relationship-Management/database"
	"github.com/IbrahimHashem0/Customer-Relationship-Management/handlers"
	"github.com/IbrahimHashem0/Customer-Relationship-Management/lead"
	"github.com/gofiber/fiber/v2"
)

func setupRoutes(app *fiber.App) {
	app.Get("/api/leads", handlers.GetLeads)
	app.Get("/api/leads/:id", handlers.GetLead)
	app.Post("/api/leads", handlers.NewLead)
	app.Delete("/api/leads/:id", handlers.DeleteLead)
}

func main() {
	app := fiber.New()

	database.InitDatabase()
	database.DBConn.AutoMigrate(&lead.Lead{})

	setupRoutes(app)

	app.Listen(":3000")
}
