package services

import (
	"4910/api/models"
	"4910/api/repository"
	"context"
	"fmt"
)

// StoreService handles business logic for stores
type StoreService struct {
	repo *repository.StoreRepository
}

// NewStoreService creates a new store service
func NewStoreService(repo *repository.StoreRepository) *StoreService {
	return &StoreService{
		repo: repo,
	}
}

// GetAllStores retrieves all stores
func (s *StoreService) GetAllStores(ctx context.Context) ([]models.Store, error) {
	stores, err := s.repo.GetAllStores(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get stores: %w", err)
	}

	return stores, nil
}

// GetStoreByID retrieves a single store by ID
func (s *StoreService) GetStoreByID(ctx context.Context, id string) (*models.Store, error) {
	if id == "" {
		return nil, fmt.Errorf("store ID cannot be empty")
	}

	store, err := s.repo.GetStoreByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get store: %w", err)
	}

	return store, nil
}

// GetStoreInventory retrieves all inventory items for a specific store
func (s *StoreService) GetStoreInventory(ctx context.Context, storeID string) ([]models.Inventory, error) {
	if storeID == "" {
		return nil, fmt.Errorf("store ID cannot be empty")
	}

	inventory, err := s.repo.GetStoreInventory(ctx, storeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get store inventory: %w", err)
	}

	return inventory, nil
}

// GetStoreSales retrieves all sales for a specific store
func (s *StoreService) GetStoreSales(ctx context.Context, storeID string) ([]models.Sale, error) {
	if storeID == "" {
		return nil, fmt.Errorf("store ID cannot be empty")
	}

	sales, err := s.repo.GetStoreSales(ctx, storeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get store sales: %w", err)
	}

	return sales, nil
}
