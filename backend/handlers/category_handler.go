package handlers

import (
	"4910/api/services"
	"github.com/gofiber/fiber/v2"
)

// CategoryHandler handles HTTP requests for categories
type CategoryHandler struct {
	service *services.CategoryService
}

// NewCategoryHandler creates a new category handler
func NewCategoryHandler(service *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		service: service,
	}
}

// GetAllCategories handles GET /api/categories
func (h *CategoryHandler) GetAllCategories(c *fiber.Ctx) error {
	ctx := c.Context()
	categories, err := h.service.GetAllCategories(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to retrieve categories",
		})
	}

	return c.JSON(categories)
}

// GetCategoryByID handles GET /api/categories/:id
func (h *CategoryHandler) GetCategoryByID(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Category ID is required",
		})
	}

	category, err := h.service.GetCategoryByID(ctx, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Category not found",
		})
	}

	return c.JSON(category)
}

// CreateCategory handles POST /api/categories
func (h *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	ctx := c.Context()
	var request struct {
		Name           string  `json:"name"`
		ParentCategory *string `json:"parent_category,omitempty"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	category, err := h.service.CreateCategory(ctx, request.Name, request.ParentCategory)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(201).JSON(category)
}

// UpdateCategory handles PUT /api/categories/:id
func (h *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Category ID is required",
		})
	}

	var request struct {
		Name           string  `json:"name"`
		ParentCategory *string `json:"parent_category,omitempty"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	category, err := h.service.UpdateCategory(ctx, id, request.Name, request.ParentCategory)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(category)
}

// DeleteCategory handles DELETE /api/categories/:id
func (h *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Category ID is required",
		})
	}

	if err := h.service.DeleteCategory(ctx, id); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(204).SendString("")
}
