package awsconfig

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/joho/godotenv"
)

var dynamoDBClient *dynamodb.Client

// InitDynamoDBClient initializes and returns a DynamoDB client (singleton pattern)
func InitDynamoDBClient() *dynamodb.Client {
	if dynamoDBClient != nil {
		return dynamoDBClient
	}

	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env (using defaults or instance profile)")
	}

	// Use default credential chain (automatically uses instance profile on EC2)
	cfg, err := config.LoadDefaultConfig(
		context.TODO(),
		config.WithRegion(region),
	)
	if err != nil {
		log.Fatal(err)
	}

	dynamoDBClient = dynamodb.NewFromConfig(cfg)
	return dynamoDBClient
}
