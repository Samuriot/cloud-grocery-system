package routes

import (
	"4910/api/handlers"
	"4910/api/middleware"
	"4910/api/repository"
	"4910/api/services"

	"github.com/gofiber/fiber/v2"
)

// TODO: SetupStoreRoutes()
func SetupStoreRoutes(app *fiber.App, storeRepo *repository.StoreRepository) {

	storeService := services.NewStoreService(storeRepo)
	storeHandler := handlers.NewStoreHandler(storeService)

	storeGroup := app.Group("/api/stores")
	storeGroup.Get("/", storeHandler.GetAllStores)
	storeGroup.Get("/:id", storeHandler.GetStoreByID)
	storeGroup.Get("/:id/inventory", storeHandler.GetStoreInventory)
	storeGroup.Get("/:id/sales", storeHandler.GetStoreSales)

	protected := storeGroup.Group("", middleware.CognitoAuth())
	protected.Post("/:id/inventory", storeHandler.AddInventoryItem)
	protected.Put("/:id/inventory/:productId", storeHandler.UpdateInventoryQuantity)
	protected.Delete("/:id/inventory/:productId", storeHandler.DeleteInventoryItem)
}
