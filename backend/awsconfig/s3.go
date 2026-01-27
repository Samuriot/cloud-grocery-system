package awsconfig

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"time"
	"github.com/aws/aws-sdk-go-v2/aws"
	"log"
	"github.com/joho/godotenv"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3Client *s3.Client = InitS3Client()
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

// UploadImage uploads an image to S3 and returns the public URL
func UploadImage(file multipart.File, header *multipart.FileHeader, file_name string) (string, error) {
    // Generate a unique filename
    ext := filepath.Ext(header.Filename)
    filename := fmt.Sprintf("%s%s", file_name, ext)

    // Upload to S3
    _, err := s3Client.PutObject(context.TODO(), &s3.PutObjectInput{
        Bucket: aws.String(s3_bucket),
        Key:    aws.String(filename),
        Body:   file,
    })
    if err != nil {
        return "", fmt.Errorf("failed to upload image: %w", err)
    }

    // Return the public URL (adjust for your region)
    url := fmt.Sprintf("https://%s.s3.amazonaws.com/%s", s3_bucket, filename)
    return url, nil
}

// GetPresignedURL generates a pre-signed URL for private images (optional)
func GetPresignedURL(key string) (string, error) {
    presignClient := s3.NewPresignClient(s3Client)
    req, err := presignClient.PresignGetObject(context.TODO(), &s3.GetObjectInput{
        Bucket: aws.String(s3_bucket),
        Key:    aws.String(key),
    }, s3.WithPresignExpires(15*time.Minute)) // Expires in 15 minutes
    if err != nil {
        return "", fmt.Errorf("failed to presign URL: %w", err)
    }
    return req.URL, nil
}