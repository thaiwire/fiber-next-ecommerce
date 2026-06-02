package main

import (
	"fmt"
	"log"

	"next-commerce/config"
	"next-commerce/internal/adapters/db"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize Fiber app
	app := fiber.New()

	// Connect to the database and auto-migrate the schema
	database := db.Connect(cfg)
	defer func() {
		sqlDB, err := database.DB()
		if err != nil {
			log.Printf("Error getting underlying DB: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Define a simple route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Hello fiber Next Commerce!",
			"status":  "success",
			"data":    nil,
		})
	})

	// Start the server
	app.Listen(fmt.Sprintf(":%s", cfg.AppPort))

}
