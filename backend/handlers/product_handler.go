package handlers

import (
	"4910/api/services"
	"encoding/json"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ProductHandler handles HTTP requests for products
type ProductHandler struct {
	service *services.ProductService
}

// NewProductHandler creates a new product handler
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

// GetAllProducts handles GET /api/products
func (h *ProductHandler) GetAllProducts(c *fiber.Ctx) error {
	ctx := c.Context()
	products, err := h.service.GetAllProducts(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to retrieve products",
		})
	}

	return c.JSON(products)
}

// GetProductByID handles GET /api/products/:id
func (h *ProductHandler) GetProductByID(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Product ID is required",
		})
	}

	product, err := h.service.GetProductByID(ctx, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Product not found",
		})
	}

	return c.JSON(product)
}

// GetProductsByCategory handles GET /api/products/category/:categoryId
func (h *ProductHandler) GetProductsByCategory(c *fiber.Ctx) error {
	ctx := c.Context()
	categoryID := c.Params("categoryId")
	if categoryID == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Category ID is required",
		})
	}

	products, err := h.service.GetProductsByCategory(ctx, categoryID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to retrieve products by category",
		})
	}

	return c.JSON(products)
}

// CreateProduct handles POST /api/products
func (h *ProductHandler) CreateProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	// Parse form data
	name := c.FormValue("name")
	description := c.FormValue("description")
	priceStr := c.FormValue("price")

	// Validate required fields
	if name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Product name is required"})
	}
	if priceStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Product price is required"})
	}

	// Parse price
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid price format"})
	}

	// Parse ingredients
	ingredientsStr := c.FormValue("ingredients")
	var ingredients []string
	if ingredientsStr != "" {
		ingredients = strings.Split(ingredientsStr, ",")
		for i := range ingredients {
			ingredients[i] = strings.TrimSpace(ingredients[i])
		}
	}

	// Parse category IDs
	categoryIDsStr := c.FormValue("categoryIds")
	var categoryIDs []string
	if categoryIDsStr != "" {
		if err := json.Unmarshal([]byte(categoryIDsStr), &categoryIDs); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid category IDs format"})
		}
	}

	// Get image file
	imageFile, err := c.FormFile("image")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Image file is required"})
	}

	// Open the file
	file, err := imageFile.Open()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to open image file"})
	}
	defer file.Close()

	// Create product
	product, err := h.service.CreateProduct(ctx, name, description, price, ingredients, categoryIDs, file, imageFile)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(product)
}

// UpdateProduct handles PUT /api/products/:id
func (h *ProductHandler) UpdateProduct(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")

	if id == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Product ID is required"})
	}

	// Parse form data
	name := c.FormValue("name")
	description := c.FormValue("description")
	priceStr := c.FormValue("price")

	var price float64
	if priceStr != "" {
		var err error
		price, err = strconv.ParseFloat(priceStr, 64)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid price format"})
		}
	}

	// Parse ingredients
	ingredientsStr := c.FormValue("ingredients")
	var ingredients []string
	if ingredientsStr != "" {
		ingredients = strings.Split(ingredientsStr, ",")
		for i := range ingredients {
			ingredients[i] = strings.TrimSpace(ingredients[i])
		}
	}

	// Parse category IDs
	categoryIDsStr := c.FormValue("categoryIds")
	var categoryIDs []string
	if categoryIDsStr != "" {
		if err := json.Unmarshal([]byte(categoryIDsStr), &categoryIDs); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid category IDs format"})
		}
	}

	// Get image file (optional for update)
	var file interface{}
	var imageHeader *multipart.FileHeader
	imageFile, err := c.FormFile("image")
	if err == nil {
		file, err = imageFile.Open()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to open image file"})
		}
		defer file.(multipart.File).Close()
		imageHeader = imageFile
	}

	// Update product
	product, err := h.service.UpdateProduct(ctx, id, name, description, price, ingredients, categoryIDs, file.(multipart.File), imageHeader)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(product)
}

// DeleteProduct handles DELETE /api/products/:id
func (h *ProductHandler) DeleteProduct(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")

	if id == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Product ID is required"})
	}

	if err := h.service.DeleteProduct(ctx, id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(204).SendString("")
}