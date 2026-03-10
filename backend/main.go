package main

import (
	"log"

	"4910/api/awsconfig"
	"4910/api/repository"
	"4910/api/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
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

	// Initialize AWS DBs
	dynamoClient := awsconfig.InitDynamoDBClient()
	s3Client := awsconfig.InitS3Client()

	// Initialize repos
	productRepo := repository.NewProductRepository("Products", dynamoClient)
	categoryRepo := repository.NewCategoryRepository("Categories", dynamoClient)
	storeRepo := repository.NewStoreRepository("Stores", dynamoClient)

	// Setup routes
	routes.SetupProductRoutes(app, productRepo)	
	routes.SetupCategoryRoutes(app, categoryRepo)
	routes.SetupStoreRoutes(app, storeRepo)
	routes.SetupReportRoutes(app, dynamoClient, s3Client)

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to the Grocery Store API",
		})
	})

	// Start server
	log.Fatal(app.Listen(":3000"))
}