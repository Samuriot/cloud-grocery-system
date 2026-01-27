package services

import (
	"4910/api/models"
	"4910/api/repository"
	"context"
	"fmt"
	"time"
)

// CategoryService handles business logic for categories
type CategoryService struct {
	repo *repository.CategoryRepository
}

// NewCategoryService creates a new category service
func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{
		repo: repo,
	}
}

// GetAllCategories retrieves all categories
func (s *CategoryService) GetAllCategories(ctx context.Context) ([]models.Category, error) {
	return s.repo.GetAllCategories(ctx)
}

// GetCategoryByID retrieves a single category by ID
func (s *CategoryService) GetCategoryByID(ctx context.Context, id string) (*models.Category, error) {
	if id == "" {
		return nil, fmt.Errorf("category ID cannot be empty")
	}

	category, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	return category, nil
}

// CreateCategory creates a new category
func (s *CategoryService) CreateCategory(ctx context.Context, name string, parentCategory *string) (*models.Category, error) {
	if name == "" {
		return nil, fmt.Errorf("category name cannot be empty")
	}

	category := &models.Category{
		CategoryID:     generateCategoryID(),
		Name:           name,
		ParentCategory: parentCategory,
	}

	if err := s.repo.CreateCategory(ctx, category); err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return category, nil
}

// UpdateCategory updates an existing category
func (s *CategoryService) UpdateCategory(ctx context.Context, id, name string, parentCategory *string) (*models.Category, error) {
	if id == "" {
		return nil, fmt.Errorf("category ID cannot be empty")
	}

	category, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("category not found: %w", err)
	}

	// Update fields
	if name != "" {
		category.Name = name
	}
	if parentCategory != nil {
		category.ParentCategory = parentCategory
	}

	if err := s.repo.UpdateCategory(ctx, id, category); err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	return category, nil
}

// DeleteCategory deletes a category
func (s *CategoryService) DeleteCategory(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("category ID cannot be empty")
	}

	if err := s.repo.DeleteCategory(ctx, id); err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	return nil
}

// generateCategoryID generates a unique category ID
func generateCategoryID() string {
	return fmt.Sprintf("cat_%d", time.Now().UnixNano())
}
