package routes

import (
	"github.com/gofiber/fiber/v2"
	"4910/api/controllers"
)

// SetupProductRoutes configures all product-related routes
func SetupProductRoutes(app *fiber.App) {
	// Create a route group for products
	productGroup := app.Group("/api/products")
	productGroup.Get("/", controllers.GetAllProducts)
	productGroup.Get("/:id", controllers.GetProductByID)
	productGroup.Get("/category/:category", controllers.GetProductsByCategory)
	// productGroup.Post("/", controllers.CreateProduct)
	// productGroup.Put("/:id", controllers.UpdateProduct)
	// productGroup.Delete("/:id", controllers.DeleteProduct)
}