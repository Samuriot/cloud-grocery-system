package mock

import (
	"4910/api/models"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

var s3_bucket_name string
var s3_bucket_url string

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Could not load .env file, using defaults")
	}
	s3_bucket_name = os.Getenv("S3_BUCKET_NAME")
	if s3_bucket_name == "" {
		s3_bucket_name = "jruiz3-s3-4910"
	}
	s3_bucket_url = fmt.Sprintf("https://%s.s3.amazonaws.com", s3_bucket_name)
}

func getImageURL(filename string) string {
	// Return just the S3 key (filename) - controller will generate presigned URL
	return filename
}

// Mock products data
var MockProducts = []models.Product{}

func GetMockProducts() []models.Product {
	return []models.Product{
		{
			ID:          "000000000001",
			Name:        "Frozen Broccoli",
			Description: "Frozen Broccoli in a bag",
			Ingredients: []string{"Broccoli", "Water"},
			Price:       9.99,
			ImageURL:    getImageURL("frozen-broccoli.jpg"),
			Categories:  []models.Category{{Name: "frozen"}, {Name: "frozen-vegetables"}},
		},
		{
			ID:          "000000000002",
			Name:        "Fresh Carrots",
			Description: "Farm Harvested Carrots",
			Ingredients: []string{"Carrot"},
			Price:       19.99,
			ImageURL:    getImageURL("carrots.jpg"),
			Categories:  []models.Category{{Name: "produce"}},
		},
		{
			ID:          "000000000003",
			Name:        "Frozen Mixed Vegetables",
			Description: "Bag of Mixed Veggies",
			Ingredients: []string{"Carrots", "Peas", "Broccoli"},
			Price:       9.99,
			ImageURL:    getImageURL("mixed-vegetables.jpg"),
			Categories:  []models.Category{{Name: "frozen"}, {Name: "frozen-vegetables"}},
		},
		{
			ID:          "000000000004",
			Name:        "Vanilla Ice Cream",
			Description: "Organic Vanilla Ice Cream",
			Ingredients: []string{"Milk", "Vanilla", "Sugar"},
			Price:       5.99,
			ImageURL:    getImageURL("vanilla-ice-cream.jpg"),
			Categories:  []models.Category{{Name: "frozen"}, {Name: "frozen-sweets"}, {Name: "ice-cream"}},
		},
	}
}
