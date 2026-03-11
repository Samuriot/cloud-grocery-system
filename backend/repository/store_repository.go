package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"4910/api/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// StoreRepository handles data access for stores
type StoreRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewStoreRepository creates a new store repository
func NewStoreRepository(tableName string, client *dynamodb.Client) *StoreRepository {
	return &StoreRepository{
		client:    client,
		tableName: tableName,
	}
}

// GetAllStores retrieves all stores from DynamoDB
func (r *StoreRepository) GetAllStores(ctx context.Context) ([]models.Store, error) {
	stores := []models.Store{}

	// Scan the entire table
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan stores: %w", err)
	}

	// Unmarshal DynamoDB items to Store structs
	err = attributevalue.UnmarshalListOfMaps(result.Items, &stores)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal stores: %w", err)
	}

	return stores, nil
}

// GetStoreByID retrieves a single store by its ID (partition key)
func (r *StoreRepository) GetStoreByID(ctx context.Context, id string) (*models.Store, error) {
	if id == "" {
		return nil, fmt.Errorf("store ID cannot be empty")
	}

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"StoreID": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get store: %w", err)
	}

	if result.Item == nil {
		return nil, fmt.Errorf("store not found")
	}

	var store models.Store
	err = attributevalue.UnmarshalMap(result.Item, &store)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal store: %w", err)
	}

	return &store, nil
}

// GetStoreInventory retrieves all inventory items for a specific store
func (r *StoreRepository) GetStoreInventory(ctx context.Context, storeID string) ([]models.Inventory, error) {
	if storeID == "" {
		return nil, fmt.Errorf("store ID cannot be empty")
	}

	inventory := []models.Inventory{}

	// Query the inventory table using StoreID as partition key
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String("Inventory"), // Assuming separate Inventory table
		KeyConditionExpression: aws.String("StoreID = :storeID"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":storeID": &types.AttributeValueMemberS{Value: storeID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query inventory: %w", err)
	}

	// Unmarshal DynamoDB items to Inventory structs
	err = attributevalue.UnmarshalListOfMaps(result.Items, &inventory)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal inventory: %w", err)
	}

	return inventory, nil
}

// GetStoreSales retrieves all sales for a specific store using the StoreID GSI
func (r *StoreRepository) GetStoreSales(ctx context.Context, storeID string) ([]models.Sale, error) {
	if storeID == "" {
		return nil, fmt.Errorf("store ID cannot be empty")
	}

	sales := []models.Sale{}

	// Query the Sales table using the StoreID GSI
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String("Sales"),
		IndexName:              aws.String("StoreID-index"),
		KeyConditionExpression: aws.String("StoreID = :storeID"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":storeID": &types.AttributeValueMemberS{Value: storeID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query sales: %w", err)
	}

	// Unmarshal DynamoDB items to Sale structs
	err = attributevalue.UnmarshalListOfMaps(result.Items, &sales)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal sales: %w", err)
	}

	return sales, nil
}

// UpdateInventoryQuantity updates quantity and timestamp for an existing inventory item.
func (r *StoreRepository) UpdateInventoryQuantity(ctx context.Context, storeID, productID string, quantity int) error {
	if storeID == "" || productID == "" {
		return fmt.Errorf("store ID and product ID cannot be empty")
	}

	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String("Inventory"),
		Key: map[string]types.AttributeValue{
			"StoreID":   &types.AttributeValueMemberS{Value: storeID},
			"ProductID": &types.AttributeValueMemberS{Value: productID},
		},
		UpdateExpression:    aws.String("SET Quantity = :q, LastUpdated = :u"),
		ConditionExpression: aws.String("attribute_exists(StoreID) AND attribute_exists(ProductID)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":q": &types.AttributeValueMemberN{Value: strconv.Itoa(quantity)},
			":u": &types.AttributeValueMemberN{Value: strconv.FormatInt(time.Now().Unix(), 10)},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to update inventory item: %w", err)
	}

	return nil
}

// AddInventoryItem creates a new inventory record for a store/product.
func (r *StoreRepository) AddInventoryItem(ctx context.Context, storeID, productID string, quantity int) error {
	if storeID == "" || productID == "" {
		return fmt.Errorf("store ID and product ID cannot be empty")
	}

	item := models.Inventory{
		StoreID:     storeID,
		ProductID:   productID,
		Quantity:    quantity,
		LastUpdated: time.Now().Unix(),
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("failed to marshal inventory item: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String("Inventory"),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(StoreID) AND attribute_not_exists(ProductID)"),
	})
	if err != nil {
		return fmt.Errorf("failed to add inventory item: %w", err)
	}

	return nil
}

// DeleteInventoryItem removes an inventory record.
func (r *StoreRepository) DeleteInventoryItem(ctx context.Context, storeID, productID string) error {
	if storeID == "" || productID == "" {
		return fmt.Errorf("store ID and product ID cannot be empty")
	}

	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String("Inventory"),
		Key: map[string]types.AttributeValue{
			"StoreID":   &types.AttributeValueMemberS{Value: storeID},
			"ProductID": &types.AttributeValueMemberS{Value: productID},
		},
		ConditionExpression: aws.String("attribute_exists(StoreID) AND attribute_exists(ProductID)"),
	})
	if err != nil {
		return fmt.Errorf("failed to delete inventory item: %w", err)
	}

	return nil
}
