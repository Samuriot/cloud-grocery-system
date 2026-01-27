package routes

import (
	"4910/api/handlers"
	"4910/api/repository"
	"4910/api/services"

	"github.com/gofiber/fiber/v2"
)

// SetupCategoryRoutes configures all category-related routes
func SetupCategoryRoutes(app *fiber.App) {
	// Initialize DynamoDB repository
	categoryRepo := repository.NewDynamoDBCategoryRepository("Categories")

	// Initialize service
	categoryService := services.NewCategoryService(categoryRepo)

	// Initialize handler
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	// Create a route group for categories
	categoryGroup := app.Group("/api/categories")
	categoryGroup.Get("/", categoryHandler.GetAllCategories)
	categoryGroup.Get("/:id", categoryHandler.GetCategoryByID)
	categoryGroup.Post("/", categoryHandler.CreateCategory)
	categoryGroup.Put("/:id", categoryHandler.UpdateCategory)
	categoryGroup.Delete("/:id", categoryHandler.DeleteCategory)
}