package repository

import (
	"4910/api/awsconfig"
	"4910/api/models"
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// CategoryRepository implements category data access using DynamoDB
type CategoryRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewDynamoDBCategoryRepository creates a new DynamoDB category repository
func NewDynamoDBCategoryRepository(tableName string) *CategoryRepository {
	client := awsconfig.InitDynamoDBClient()
	return &CategoryRepository{
		client:    client,
		tableName: tableName,
	}
}

// GetAllCategories retrieves all categories from DynamoDB
func (r *CategoryRepository) GetAllCategories(ctx context.Context) ([]models.Category, error) {
	categories := []models.Category{}

	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan categories: %w", err)
	}

	err = attributevalue.UnmarshalListOfMaps(result.Items, &categories)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal categories: %w", err)
	}

	return categories, nil
}

// GetCategoryByID retrieves a single category by ID
func (r *CategoryRepository) GetCategoryByID(ctx context.Context, id string) (*models.Category, error) {
	if id == "" {
		return nil, fmt.Errorf("category ID cannot be empty")
	}

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"CategoryID": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	if result.Item == nil {
		return nil, fmt.Errorf("category not found")
	}

	var category models.Category
	err = attributevalue.UnmarshalMap(result.Item, &category)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal category: %w", err)
	}

	return &category, nil
}

// CreateCategory saves a new category to DynamoDB
func (r *CategoryRepository) CreateCategory(ctx context.Context, category *models.Category) error {
	if category == nil {
		return fmt.Errorf("category cannot be nil")
	}

	if category.CategoryID == "" {
		return fmt.Errorf("category ID is required")
	}

	// Set timestamps
	now := time.Now().Unix()
	category.CreatedAt = now
	category.UpdatedAt = now

	av, err := attributevalue.MarshalMap(category)
	if err != nil {
		return fmt.Errorf("failed to marshal category: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}

	return nil
}

// UpdateCategory updates an existing category in DynamoDB
func (r *CategoryRepository) UpdateCategory(ctx context.Context, id string, category *models.Category) error {
	if id == "" {
		return fmt.Errorf("category ID cannot be empty")
	}

	if category == nil {
		return fmt.Errorf("category cannot be nil")
	}

	// Verify category exists
	_, err := r.GetCategoryByID(ctx, id)
	if err != nil {
		return err
	}

	// Update the timestamp
	category.UpdatedAt = time.Now().Unix()
	category.CategoryID = id // Ensure ID matches

	av, err := attributevalue.MarshalMap(category)
	if err != nil {
		return fmt.Errorf("failed to marshal category: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}

	return nil
}

// DeleteCategory deletes a category from DynamoDB by ID
func (r *CategoryRepository) DeleteCategory(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("category ID cannot be empty")
	}

	result, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"CategoryID": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	// Check if item was actually deleted
	if result.Attributes == nil {
		return fmt.Errorf("category not found")
	}

	return nil
}