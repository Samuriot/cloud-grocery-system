package awsconfig

import (
    "context"
    "fmt"
    "mime/multipart"
    "path/filepath"
    "time"
    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3Client *s3.Client = InitS3Client()

const bucketName = "mysamplebucket"

// UploadImage uploads an image to S3 and returns the public URL
func UploadImage(file multipart.File, header *multipart.FileHeader, file_name string) (string, error) {
    // Generate a unique filename
    ext := filepath.Ext(header.Filename)
    filename := fmt.Sprintf("%s%s", file_name, ext)

    // Upload to S3
    _, err := s3Client.PutObject(context.TODO(), &s3.PutObjectInput{
        Bucket: aws.String(bucketName),
        Key:    aws.String(filename),
        Body:   file,
    })
    if err != nil {
        return "", fmt.Errorf("failed to upload image: %w", err)
    }

    // Return the public URL (adjust for your region)
    url := fmt.Sprintf("https://%s.s3.amazonaws.com/%s", bucketName, filename)
    return url, nil
}

// GetPresignedURL generates a pre-signed URL for private images (optional)
func GetPresignedURL(key string) (string, error) {
    presignClient := s3.NewPresignClient(s3Client)
    req, err := presignClient.PresignGetObject(context.TODO(), &s3.GetObjectInput{
        Bucket: aws.String(bucketName),
        Key:    aws.String(key),
    }, s3.WithPresignExpires(15*time.Minute)) // Expires in 15 minutes
    if err != nil {
        return "", fmt.Errorf("failed to presign URL: %w", err)
    }
    return req.URL, nil
}