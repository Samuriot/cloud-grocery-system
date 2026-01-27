package routes

import (
	"4910/api/handlers"
	"4910/api/repository"
	"4910/api/services"

	"github.com/gofiber/fiber/v2"
)

// SetupProductRoutes configures all product-related routes
func SetupProductRoutes(app *fiber.App) {
	// Initialize DynamoDB repository
	productRepo := repository.NewDynamoDBProductRepository("Products")

	// Initialize service
	productService := services.NewProductService(productRepo)

	// Initialize handler
	productHandler := handlers.NewProductHandler(productService)

	// Create a route group for products
	productGroup := app.Group("/api/products")
	productGroup.Get("/", productHandler.GetAllProducts)
	productGroup.Get("/:id", productHandler.GetProductByID)
	productGroup.Get("/category/:categoryId", productHandler.GetProductsByCategory)
	productGroup.Post("/", productHandler.CreateProduct)
	productGroup.Put("/:id", productHandler.UpdateProduct)
	productGroup.Delete("/:id", productHandler.DeleteProduct)
}
