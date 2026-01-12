package controllers

import (
	"github.com/gofiber/fiber/v2"
    "4910/api/schema"
    "4910/api/mock"
)

// TODO: implement acutal data fetching logic in HW2
func fetchProducts() []schema.Product {
    return mock.MockProducts
}

// GetAllProducts retrieves all products
func GetAllProducts(c *fiber.Ctx) error {
    // fetch products from the data source
    products := fetchProducts()

    // create a slice to hold all the products from product list
	productList := make([]schema.Product, 0, len(products))
	for _, product := range products {
		productList = append(productList, product)
	}

	return c.JSON(productList)
}

// GetProductByID retrieves a single product by ID
func GetProductByID(c *fiber.Ctx) error {
    products := fetchProducts()

	id := c.Params("id")
	for _, product := range products {
		if product.ID == id {
			return c.JSON(product)
		}
	}
	return c.Status(404).JSON(fiber.Map{
		"message": "Product not found",
	})
}

func GetProductsByCategory(c *fiber.Ctx) error {
    products := fetchProducts()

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

    return c.JSON(filteredProducts)
}