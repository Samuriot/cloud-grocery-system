package awsconfig

import (
	"context"
	"log"
	"github.com/joho/godotenv"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3_bucket string = "jruiz3-s3-4910"
var region string = "us-east-1"

func InitS3Client() *s3.Client {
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

	client := s3.NewFromConfig(cfg)

	return client
}
