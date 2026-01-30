package handlers

import (
	"4910/api/services"

	"github.com/gofiber/fiber/v2"
)

// StoreHandler handles HTTP requests for stores
type StoreHandler struct {
	service *services.StoreService
}

// NewStoreHandler creates a new store handler
func NewStoreHandler(service *services.StoreService) *StoreHandler {
	return &StoreHandler{
		service: service,
	}
}

// GetAllStores handles GET /api/stores
func (h *StoreHandler) GetAllStores(c *fiber.Ctx) error {
	ctx := c.Context()
	stores, err := h.service.GetAllStores(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to retrieve stores",
		})
	}

	return c.JSON(stores)
}

// GetStoreByID handles GET /api/stores/:id
func (h *StoreHandler) GetStoreByID(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Store ID is required",
		})
	}

	store, err := h.service.GetStoreByID(ctx, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Store not found",
		})
	}

	return c.JSON(store)
}

// GetStoreInventory handles GET /api/stores/:id/inventory
func (h *StoreHandler) GetStoreInventory(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Store ID is required",
		})
	}

	inventory, err := h.service.GetStoreInventory(ctx, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to retrieve store inventory",
		})
	}

	return c.JSON(inventory)
}

// GetStoreSales handles GET /api/stores/:id/sales
func (h *StoreHandler) GetStoreSales(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Store ID is required",
		})
	}

	sales, err := h.service.GetStoreSales(ctx, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to retrieve store sales",
		})
	}

	return c.JSON(sales)
}
