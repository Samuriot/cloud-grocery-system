package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
    "4910/api/schema"
)

var products = []schema.Product{}

// GetAllProducts retrieves all products
func GetAllProducts(c *fiber.Ctx) error {
	productList := make([]schema.Product, 0, len(products))
	for _, product := range products {
		productList = append(productList, product)
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data":    productList,
	})
}

// GetProductByID retrieves a single product by ID
func GetProductByID(c *fiber.Ctx) error {
	id := c.Params("id")
	for _, product := range products {
		if product.ID == id {
			return c.JSON(fiber.Map{
				"success": true,
				"data":    product,
			})
		}
	}
	return c.Status(404).JSON(fiber.Map{
		"success": false,
		"message": "Product not found",
	})
}

func GetProductsByCategory(c *fiber.Ctx) error {
    category := c.Params("category")
    filteredProducts := []schema.Product{}
    for _, product := range products {
        for _, cat := range product.Categories {
            if cat.Name == category {
                filteredProducts = append(filteredProducts, product)
                break
            }
        }
    }
    return c.JSON(fiber.Map{
        "success": true,
        "data":    filteredProducts,
    })
}

// CreateProduct creates a new product
func CreateProduct(c *fiber.Ctx) error {
	var product schema.Product
	if err := c.BodyParser(&product); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	// Generate UUID for the product
	product.ID = uuid.New().String()
	products = append(products, product)

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    product,
		"message": "Product created successfully",
	})
}

// UpdateProduct updates an existing product
func UpdateProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	var updatedProduct schema.Product

	if err := c.BodyParser(&updatedProduct); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	for i, product := range products {
		if product.ID == id {
			updatedProduct.ID = id
			products[i] = updatedProduct
			return c.JSON(fiber.Map{
				"success": true,
				"data":    updatedProduct,
				"message": "Product updated successfully",
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"success": false,
		"message": "Product not found",
	})
}

// DeleteProduct deletes a product by ID
func DeleteProduct(c *fiber.Ctx) error {
	id := c.Params("id")

	for i, product := range products {
		if product.ID == id {
			// Remove the product from slice
			products = append(products[:i], products[i+1:]...)
			return c.JSON(fiber.Map{
				"success": true,
				"message": "Product deleted successfully",
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"success": false,
		"message": "Product not found",
	})
}
