package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"4910/api/routes"
)

func main() {
	// Create a new Fiber app
	app := fiber.New();

	// Add middleware
	app.Use(logger.New()) // Request logging
	app.Use(cors.New())   // Enable CORS

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "API is running",
		})
	})

	// Setup routes
	routes.SetupProductRoutes(app)	
	routes.SetupCategoryRoutes(app)

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to the Product API",
		})
	})

	// Start server
	log.Fatal(app.Listen(":3000"))
}