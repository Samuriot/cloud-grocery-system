package services

import (
	"4910/api/awsconfig"
	"4910/api/models"
	"4910/api/repository"
	"context"
	"fmt"
	"mime/multipart"
	"time"
)

// ProductService handles business logic for products
type ProductService struct {
	repo *repository.ProductRepository
}

// NewProductService creates a new product service
func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

// GetAllProducts retrieves all products and generates presigned URLs for images
func (s *ProductService) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	products, err := s.repo.GetAllProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}

	// Generate presigned URLs for product images
	for i := range products {
		if products[i].ImageURL != "" {
			presignedURL, err := awsconfig.GetPresignedURL(products[i].ImageURL)
			if err == nil {
				products[i].ImageURL = presignedURL
			}
		}
	}

	return products, nil
}

// GetProductByID retrieves a single product by ID
func (s *ProductService) GetProductByID(ctx context.Context, id string) (*models.Product, error) {
	if id == "" {
		return nil, fmt.Errorf("product ID cannot be empty")
	}

	product, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Generate presigned URL for product image
	if product.ImageURL != "" {
		presignedURL, err := awsconfig.GetPresignedURL(product.ImageURL)
		if err == nil {
			product.ImageURL = presignedURL
		}
	}

	return product, nil
}

// GetProductsByCategory retrieves all products in a specific category
func (s *ProductService) GetProductsByCategory(ctx context.Context, categoryID string) ([]models.Product, error) {
	if categoryID == "" {
		return nil, fmt.Errorf("category ID cannot be empty")
	}

	products, err := s.repo.GetProductsByCategory(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get products by category: %w", err)
	}

	// Generate presigned URLs for product images
	for i := range products {
		if products[i].ImageURL != "" {
			presignedURL, err := awsconfig.GetPresignedURL(products[i].ImageURL)
			if err == nil {
				products[i].ImageURL = presignedURL
			}
		}
	}

	return products, nil
}

// CreateProduct creates a new product with image upload
func (s *ProductService) CreateProduct(ctx context.Context, name, description string, price float64,
	ingredients []string, categoryIDs []string, imageFile multipart.File,
	imageHeader *multipart.FileHeader) (*models.Product, error) {

	// Validation
	if name == "" {
		return nil, fmt.Errorf("product name cannot be empty")
	}
	if price <= 0 {
		return nil, fmt.Errorf("product price must be greater than 0")
	}
	if imageFile == nil || imageHeader == nil {
		return nil, fmt.Errorf("product image is required")
	}

	// Upload image to S3
	imageKey, err := awsconfig.UploadImage(imageFile, imageHeader, name+"_image")
	if err != nil {
		return nil, fmt.Errorf("failed to upload image: %w", err)
	}

	// Generate product ID
	productID := fmt.Sprintf("prod_%d", time.Now().UnixNano())

	// Create product model
	product := &models.Product{
		ProductID:   productID,
		Name:        name,
		Description: description,
		Price:       price,
		Ingredients: ingredients,
		CategoryIDs: categoryIDs,
		ImageURL:    imageKey, // Store S3 key, not presigned URL
	}

	// Save to repository
	if err := s.repo.CreateProduct(ctx, product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Generate presigned URL for response
	presignedURL, err := awsconfig.GetPresignedURL(imageKey)
	if err == nil {
		product.ImageURL = presignedURL
	}

	return product, nil
}

// UpdateProduct updates an existing product
func (s *ProductService) UpdateProduct(ctx context.Context, id string, name, description string,
	price float64, ingredients []string, categoryIDs []string,
	imageFile multipart.File, imageHeader *multipart.FileHeader) (*models.Product, error) {

	if id == "" {
		return nil, fmt.Errorf("product ID cannot be empty")
	}

	// Get existing product
	existingProduct, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// Update fields
	if name != "" {
		existingProduct.Name = name
	}
	if description != "" {
		existingProduct.Description = description
	}
	if price > 0 {
		existingProduct.Price = price
	}
	if len(ingredients) > 0 {
		existingProduct.Ingredients = ingredients
	}
	if len(categoryIDs) > 0 {
		existingProduct.CategoryIDs = categoryIDs
	}

	// Upload new image if provided
	if imageFile != nil && imageHeader != nil {
		imageKey, err := awsconfig.UploadImage(imageFile, imageHeader, name+"_image")
		if err != nil {
			return nil, fmt.Errorf("failed to upload image: %w", err)
		}
		existingProduct.ImageURL = imageKey
	}

	// Save to repository
	if err := s.repo.UpdateProduct(ctx, id, existingProduct); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	// Generate presigned URL for response
	if existingProduct.ImageURL != "" {
		presignedURL, err := awsconfig.GetPresignedURL(existingProduct.ImageURL)
		if err == nil {
			existingProduct.ImageURL = presignedURL
		}
	}

	return existingProduct, nil
}

// DeleteProduct deletes a product by ID
func (s *ProductService) DeleteProduct(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("product ID cannot be empty")
	}

	if err := s.repo.DeleteProduct(ctx, id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	return nil
}
