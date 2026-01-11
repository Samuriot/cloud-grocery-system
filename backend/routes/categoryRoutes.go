package routes

import (
	"github.com/gofiber/fiber/v2"
	"4910/api/controllers"
)

func SetupCategoryRoutes(app *fiber.App) {
	categoryGroup := app.Group("/api/categories")
	categoryGroup.Get("/", controllers.GetAllCategories)
	// categoryGroup.Get("/:name", controllers.GetCategoryByName)
}