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

// AddInventoryItem handles POST /api/stores/:id/inventory
func (h *StoreHandler) AddInventoryItem(c *fiber.Ctx) error {
	ctx := c.Context()
	storeID := c.Params("id")

	var req struct {
		ProductID string `json:"product_id"`
		Quantity  int    `json:"quantity"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.ProductID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Product ID is required"})
	}
	if req.Quantity < 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Quantity cannot be negative"})
	}

	if err := h.service.AddInventoryItem(ctx, storeID, req.ProductID, req.Quantity); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{
		"success":    true,
		"store_id":   storeID,
		"product_id": req.ProductID,
		"quantity":   req.Quantity,
	})
}

// UpdateInventoryQuantity handles PUT /api/stores/:id/inventory/:productId
func (h *StoreHandler) UpdateInventoryQuantity(c *fiber.Ctx) error {
	ctx := c.Context()
	storeID := c.Params("id")
	productID := c.Params("productId")

	var req struct {
		Quantity int `json:"quantity"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Quantity < 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Quantity cannot be negative"})
	}

	if err := h.service.UpdateInventoryQuantity(ctx, storeID, productID, req.Quantity); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success":    true,
		"store_id":   storeID,
		"product_id": productID,
		"quantity":   req.Quantity,
	})
}

// DeleteInventoryItem handles DELETE /api/stores/:id/inventory/:productId
func (h *StoreHandler) DeleteInventoryItem(c *fiber.Ctx) error {
	ctx := c.Context()
	storeID := c.Params("id")
	productID := c.Params("productId")

	if storeID == "" || productID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Store ID and product ID are required"})
	}

	if err := h.service.RemoveInventoryItem(ctx, storeID, productID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}
