package repository

import (
	"context"
	"fmt"
	"time"

	"4910/api/awsconfig"
	"4910/api/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// DynamoDBProductRepository implements ProductRepository using DynamoDB
type ProductRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewDynamoDBProductRepository creates a new DynamoDB product repository
func NewDynamoDBProductRepository(tableName string) *ProductRepository {
	client := awsconfig.InitDynamoDBClient()
	return &ProductRepository{
		client:    client,
		tableName: tableName,
	}
}

// GetAllProducts retrieves all products from DynamoDB
// Note: This uses a Scan operation which can be expensive for large tables
// For production, consider using pagination or GSI queries
func (r *ProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	products := []models.Product{}

	// Scan the entire table
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan products: %w", err)
	}

	// Unmarshal DynamoDB items to Product structs
	err = attributevalue.UnmarshalListOfMaps(result.Items, &products)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal products: %w", err)
	}

	return products, nil
}

// GetProductByID retrieves a single product by its ID (partition key)
func (r *ProductRepository) GetProductByID(ctx context.Context, id string) (*models.Product, error) {
	if id == "" {
		return nil, fmt.Errorf("product ID cannot be empty")
	}

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"ProductID": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if result.Item == nil {
		return nil, fmt.Errorf("product not found")
	}

	var product models.Product
	err = attributevalue.UnmarshalMap(result.Item, &product)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal product: %w", err)
	}

	return &product, nil
}

// GetProductsByCategory retrieves all products in a specific category
// Note: This requires a Global Secondary Index (GSI) on CategoryIDs for efficiency
// Current implementation uses Scan with Filter - consider adding GSI for production
func (r *ProductRepository) GetProductsByCategory(ctx context.Context, categoryID string) ([]models.Product, error) {
	if categoryID == "" {
		return nil, fmt.Errorf("category ID cannot be empty")
	}
	products := []models.Product{}

	// Scan with filter expression for products containing the category
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("contains(CategoryIDs, :catID)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":catID": &types.AttributeValueMemberS{Value: categoryID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query products by category: %w", err)
	}

	err = attributevalue.UnmarshalListOfMaps(result.Items, &products)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal products: %w", err)
	}

	return products, nil
}

// CreateProduct saves a new product to DynamoDB
func (r *ProductRepository) CreateProduct(ctx context.Context, product *models.Product) error {
	if product == nil {
		return fmt.Errorf("product cannot be nil")
	}

	if product.ProductID == "" {
		return fmt.Errorf("product ID is required")
	}

	// Set timestamps
	now := time.Now().Unix()
	product.CreatedAt = now
	product.UpdatedAt = now

	// Marshal the product struct to DynamoDB attribute values
	av, err := attributevalue.MarshalMap(product)
	if err != nil {
		return fmt.Errorf("failed to marshal product: %w", err)
	}

	// Use PutItem - will overwrite if exists, or use ConditionExpression to prevent overwrites
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
		// Uncomment to prevent overwriting existing products:
		// ConditionExpression: aws.String("attribute_not_exists(ProductID)"),
	})
	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}

	return nil
}

// UpdateProduct updates an existing product in DynamoDB
func (r *ProductRepository) UpdateProduct(ctx context.Context, id string, product *models.Product) error {
	if id == "" {
		return fmt.Errorf("product ID cannot be empty")
	}

	if product == nil {
		return fmt.Errorf("product cannot be nil")
	}

	// Verify product exists
	_, err := r.GetProductByID(ctx, id)
	if err != nil {
		return err
	}

	// Update the timestamp
	product.UpdatedAt = time.Now().Unix()
	product.ProductID = id // Ensure ID matches

	av, err := attributevalue.MarshalMap(product)
	if err != nil {
		return fmt.Errorf("failed to marshal product: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	return nil
}

// DeleteProduct deletes a product from DynamoDB by ID
func (r *ProductRepository) DeleteProduct(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("product ID cannot be empty")
	}

	result, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"ProductID": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	// Check if item was actually deleted
	if result.Attributes == nil {
		return fmt.Errorf("product not found")
	}

	return nil
}
