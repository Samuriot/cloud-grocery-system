package controllers

import (
	"4910/api/awsconfig"
	"4910/api/mock"
	"4910/api/schema"
	"encoding/json"
	"fmt"
	"strings"
    "strconv"
	"github.com/gofiber/fiber/v2"
)

// TODO: implement acutal data fetching logic in HW2
func fetchProducts() []schema.Product {
    return mock.GetMockProducts()
}

func getImageURL(imageKey string) string {
    // Generate presigned URL for S3 object
    presignedUrl, err := awsconfig.GetPresignedURL(imageKey)
    if err == nil {
        return presignedUrl
    }
    return ""
}

// GetAllProducts retrieves all products
func GetAllProducts(c *fiber.Ctx) error {
    // fetch products from the data source
    products := fetchProducts()

    // create a slice to hold all the products from product list
	productList := make([]schema.Product, 0, len(products))
	for _, product := range products {
        product.ImageURL = getImageURL(product.ImageURL)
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

// CreateProduct handles product creation with image upload
func CreateProduct(c *fiber.Ctx) error {
    // Parse form data
    name := c.FormValue("name")
    description := c.FormValue("description")
    priceStr := c.FormValue("price")
    price, err := strconv.ParseFloat(priceStr, 64)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Incorrect Format For Price"})
    }
    
    // Parse ingredients from form
    ingredients := c.FormValue("ingredients")
    ingredientList := []string{}
    if ingredients != "" {
        ingredientList = strings.Split(ingredients, ",")
        for i := range ingredientList {
            ingredientList[i] = strings.TrimSpace(ingredientList[i])
        }
    }

    // Parse categories from form
    categories := c.FormValue("categories")
    var categoriesList []schema.Category
    if categories != "" {
        err = json.Unmarshal([]byte(categories), &categoriesList)
        if err != nil {
            return c.Status(400).JSON(fiber.Map{"error": "Invalid categories JSON"})
        }
    }


    file, err := c.FormFile("image")
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Image file required"})
    }
    src, err := file.Open()
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Failed to open image"})
    }
    defer src.Close()

    // Upload to S3
    imageURL, err := awsconfig.UploadImage(src, file, name + "_image")
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": fmt.Sprintf("Failed to upload image: %v", err)})
    }

    // Create product with S3 URL
    product := schema.Product{
        ID:          "generate-id",
        Name:        name,
        Description: description,
        Ingredients: ingredientList,
        Price:       price,
        ImageURL:    imageURL,
        Categories:  categoriesList,
    }

    // Save to DB (replace mock logic)
    // e.g., db.Save(&product)

    return c.Status(201).JSON(product)
}