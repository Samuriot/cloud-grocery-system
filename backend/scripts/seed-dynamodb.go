package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"4910/api/models"
)

var client *dynamodb.Client
var ctx = context.Background()

func init() {
	godotenv.Load()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("us-east-1"))
	if err != nil {
		log.Fatalf("unable to load SDK config: %v", err)
	}
	client = dynamodb.NewFromConfig(cfg)
}

func main() {
	fmt.Println("Starting DynamoDB Mock Data Insert...")

	insertCategories()
	insertStores()
	insertProducts()
	insertInventory()
	insertSales()

	fmt.Println("\nMock data insertion complete!")
}

// insertCategories inserts grocery categories
func insertCategories() {
	fmt.Println("\nInserting Categories...")

	categories := []models.Category{
		// Primary Categories
		{
			CategoryID:     "cat-001",
			Name:           "Produce",
			ParentCategory: nil,
		},
		{
			CategoryID:     "cat-002",
			Name:           "Dairy",
			ParentCategory: nil,
		},
		{
			CategoryID:     "cat-003",
			Name:           "Meat & Seafood",
			ParentCategory: nil,
		},
		{
			CategoryID:     "cat-004",
			Name:           "Bakery",
			ParentCategory: nil,
		},
		{
			CategoryID:     "cat-005",
			Name:           "Pantry",
			ParentCategory: nil,
		},
		// Secondary Categories - Produce
		{
			CategoryID:     "cat-101",
			Name:           "Leafy Greens",
			ParentCategory: &[]string{"cat-001"}[0],
		},
		{
			CategoryID:     "cat-102",
			Name:           "Vegetables",
			ParentCategory: &[]string{"cat-001"}[0],
		},
		{
			CategoryID:     "cat-103",
			Name:           "Fruit",
			ParentCategory: &[]string{"cat-001"}[0],
		},
		// Secondary Categories - Dairy
		{
			CategoryID:     "cat-201",
			Name:           "Milk & Yogurt",
			ParentCategory: &[]string{"cat-002"}[0],
		},
		{
			CategoryID:     "cat-202",
			Name:           "Cheese",
			ParentCategory: &[]string{"cat-002"}[0],
		},
		// Secondary Categories - Meat & Seafood
		{
			CategoryID:     "cat-301",
			Name:           "Meat",
			ParentCategory: &[]string{"cat-003"}[0],
		},
		{
			CategoryID:     "cat-302",
			Name:           "Seafood",
			ParentCategory: &[]string{"cat-003"}[0],
		},
		// Secondary Categories - Bakery
		{
			CategoryID:     "cat-401",
			Name:           "Bread",
			ParentCategory: &[]string{"cat-004"}[0],
		},
		{
			CategoryID:     "cat-402",
			Name:           "Pastries",
			ParentCategory: &[]string{"cat-004"}[0],
		},
		// Secondary Categories - Pantry
		{
			CategoryID:     "cat-501",
			Name:           "Spreads",
			ParentCategory: &[]string{"cat-005"}[0],
		},
		{
			CategoryID:     "cat-502",
			Name:           "Oils",
			ParentCategory: &[]string{"cat-005"}[0],
		},
	}

	for _, cat := range categories {
		av, err := attributevalue.MarshalMap(cat)
		if err != nil {
			log.Printf("Error marshaling category: %v", err)
			continue
		}

		_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String("Categories"),
			Item:      av,
		})
		if err != nil {
			log.Printf("Error inserting category: %v", err)
		} else {
			fmt.Printf("Inserted category: %s\n", cat.Name)
		}
	}
}

// insertStores inserts Seattle and Bellevue stores
func insertStores() {
	fmt.Println("\nInserting Stores...")

	stores := []models.Store{
		{
			StoreID: "store-001",
			Name:    "Seattle Fresh Market",
			Address: "2000 Westlake Ave N, Seattle, WA 98109",
		},
		{
			StoreID: "store-002",
			Name:    "Bellevue Premium Grocery",
			Address: "1200 116th Ave NE, Bellevue, WA 98004",
		},
	}

	for _, store := range stores {
		av, err := attributevalue.MarshalMap(store)
		if err != nil {
			log.Printf("Error marshaling store: %v", err)
			continue
		}

		_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String("Stores"),
			Item:      av,
		})
		if err != nil {
			log.Printf("Error inserting store: %v", err)
		} else {
			fmt.Printf("Inserted store: %s\n", store.Name)
		}
	}
}

// insertProducts inserts grocery/produce products
func insertProducts() {
	fmt.Println("\nInserting Products...")

	products := []models.Product{
		{
			ProductID:   "prod-001",
			Name:        "Organic Spinach",
			Description: "Fresh organic baby spinach, ready to eat",
			Ingredients: []string{"spinach"},
			Price:       3.99,
			ImageURL:    "prod-001.jpg",
			CategoryIDs: []string{"cat-001", "cat-101"},
			ProductLine: "Produce - Leafy Greens",
		},
		{
			ProductID:   "prod-002",
			Name:        "Heirloom Tomatoes",
			Description: "Assorted heirloom tomatoes, peak flavor",
			Ingredients: []string{"tomatoes"},
			Price:       5.49,
			ImageURL:    "prod-002.jpg",
			CategoryIDs: []string{"cat-001", "cat-102"},
			ProductLine: "Produce - Vegetables",
		},
		{
			ProductID:   "prod-003",
			Name:        "Bananas",
			Description: "Fresh yellow bananas, high in potassium",
			Ingredients: []string{"bananas"},
			Price:       0.59,
			ImageURL:    "prod-003.jpg",
			CategoryIDs: []string{"cat-001", "cat-103"},
			ProductLine: "Produce - Fruit",
		},
		{
			ProductID:   "prod-004",
			Name:        "Greek Yogurt",
			Description: "Plain Greek yogurt, creamy and protein-rich",
			Ingredients: []string{"milk", "cultures"},
			Price:       6.99,
			ImageURL:    "prod-004.jpg",
			CategoryIDs: []string{"cat-002", "cat-201"},
			ProductLine: "Dairy - Yogurt",
		},
		{
			ProductID:   "prod-005",
			Name:        "Organic Milk (1L)",
			Description: "Organic grass-fed whole milk",
			Ingredients: []string{"milk"},
			Price:       4.49,
			ImageURL:    "prod-005.jpg",
			CategoryIDs: []string{"cat-002", "cat-201"},
			ProductLine: "Dairy - Milk",
		},
		{
			ProductID:   "prod-006",
			Name:        "Cheddar Cheese",
			Description: "Aged sharp cheddar, great for cooking",
			Ingredients: []string{"milk", "salt", "enzymes"},
			Price:       7.99,
			ImageURL:    "prod-006.jpg",
			CategoryIDs: []string{"cat-002", "cat-202"},
			ProductLine: "Dairy - Cheese",
		},
		{
			ProductID:   "prod-007",
			Name:        "Atlantic Salmon Fillet",
			Description: "Fresh Atlantic salmon, wild-caught",
			Ingredients: []string{"salmon"},
			Price:       12.99,
			ImageURL:    "prod-007.jpg",
			CategoryIDs: []string{"cat-003", "cat-302"},
			ProductLine: "Meat & Seafood - Fish",
		},
		{
			ProductID:   "prod-008",
			Name:        "Ground Beef (1lb)",
			Description: "Lean ground beef, 93/7",
			Ingredients: []string{"beef"},
			Price:       8.99,
			ImageURL:    "prod-008.jpg",
			CategoryIDs: []string{"cat-003", "cat-301"},
			ProductLine: "Meat & Seafood - Beef",
		},
		{
			ProductID:   "prod-009",
			Name:        "Sourdough Bread",
			Description: "Artisan sourdough loaf, baked fresh daily",
			Ingredients: []string{"flour", "water", "salt", "sourdough starter"},
			Price:       4.99,
			ImageURL:    "prod-009.jpg",
			CategoryIDs: []string{"cat-004", "cat-401"},
			ProductLine: "Bakery - Bread",
		},
		{
			ProductID:   "prod-010",
			Name:        "Croissants (Pack of 4)",
			Description: "French butter croissants, flaky and delicious",
			Ingredients: []string{"flour", "butter", "milk", "sugar"},
			Price:       6.49,
			ImageURL:    "prod-010.png",
			CategoryIDs: []string{"cat-004", "cat-402"},
			ProductLine: "Bakery - Pastries",
		},
		{
			ProductID:   "prod-011",
			Name:        "Organic Peanut Butter",
			Description: "100% natural, no added sugar",
			Ingredients: []string{"peanuts"},
			Price:       5.99,
			ImageURL:    "prod-011.jpg",
			CategoryIDs: []string{"cat-005", "cat-501"},
			ProductLine: "Pantry - Spreads",
		},
		{
			ProductID:   "prod-012",
			Name:        "Olive Oil (500ml)",
			Description: "Extra virgin Mediterranean olive oil",
			Ingredients: []string{"olives"},
			Price:       9.99,
			ImageURL:    "prod-012.jpg",
			CategoryIDs: []string{"cat-005", "cat-502"},
			ProductLine: "Pantry - Oils",
		},
	}

	for _, prod := range products {
		av, err := attributevalue.MarshalMap(prod)
		if err != nil {
			log.Printf("Error marshaling product: %v", err)
			continue
		}

		_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String("Products"),
			Item:      av,
		})
		if err != nil {
			log.Printf("Error inserting product: %v", err)
		} else {
			fmt.Printf("Inserted product: %s ($%.2f)\n", prod.Name, prod.Price)
		}
	}
}

// insertInventory inserts inventory for stores
func insertInventory() {
	fmt.Println("\nInserting Inventory...")

	now := time.Now().Unix()

	// Seattle store inventory
	seattleInventory := []models.Inventory{
		{StoreID: "store-001", ProductID: "prod-001", Quantity: 45, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-002", Quantity: 32, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-003", Quantity: 120, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-004", Quantity: 28, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-005", Quantity: 50, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-006", Quantity: 35, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-007", Quantity: 18, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-008", Quantity: 42, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-009", Quantity: 25, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-010", Quantity: 30, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-011", Quantity: 55, LastUpdated: now},
		{StoreID: "store-001", ProductID: "prod-012", Quantity: 40, LastUpdated: now},
	}

	// Bellevue store inventory
	bellevueInventory := []models.Inventory{
		{StoreID: "store-002", ProductID: "prod-001", Quantity: 60, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-002", Quantity: 48, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-003", Quantity: 150, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-004", Quantity: 35, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-005", Quantity: 65, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-006", Quantity: 50, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-007", Quantity: 25, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-008", Quantity: 55, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-009", Quantity: 40, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-010", Quantity: 45, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-011", Quantity: 70, LastUpdated: now},
		{StoreID: "store-002", ProductID: "prod-012", Quantity: 55, LastUpdated: now},
	}

	allInventory := append(seattleInventory, bellevueInventory...)

	for _, inv := range allInventory {
		av, err := attributevalue.MarshalMap(inv)
		if err != nil {
			log.Printf("Error marshaling inventory: %v", err)
			continue
		}

		_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String("Inventory"),
			Item:      av,
		})
		if err != nil {
			log.Printf("Error inserting inventory: %v", err)
		}
	}

	fmt.Printf("Inserted %d inventory items\n", len(allInventory))
}

// insertSales inserts promotional sales for each store
func insertSales() {
	fmt.Println("\nInserting Sales...")

	now := time.Now()
	startDate := now.Unix()
	endDate := now.AddDate(0, 0, 7).Unix() // Sales last 7 days

	// Sales for Seattle store
	seattleSales := []models.Sale{
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-001",
			SalePercent: 20,
			ProductIDs:  []string{"prod-001", "prod-002", "prod-003"},
			ProductLine: "Produce - Fresh",
			StartDate:   startDate,
			EndDate:     endDate,
		},
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-001",
			SalePercent: 15,
			ProductIDs:  []string{"prod-004", "prod-005", "prod-006"},
			ProductLine: "Dairy - All",
			StartDate:   startDate,
			EndDate:     endDate,
		},
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-001",
			SalePercent: 25,
			ProductIDs:  []string{"prod-007", "prod-008"},
			ProductLine: "Meat & Seafood - Premium",
			StartDate:   startDate,
			EndDate:     endDate,
		},
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-001",
			SalePercent: 10,
			ProductIDs:  []string{"prod-009", "prod-010"},
			ProductLine: "Bakery - Fresh",
			StartDate:   startDate,
			EndDate:     endDate,
		},
	}

	// Sales for Bellevue store (different discounts)
	bellevueSales := []models.Sale{
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-002",
			SalePercent: 25,
			ProductIDs:  []string{"prod-001", "prod-002", "prod-003"},
			ProductLine: "Produce - Fresh",
			StartDate:   startDate,
			EndDate:     endDate,
		},
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-002",
			SalePercent: 20,
			ProductIDs:  []string{"prod-004", "prod-005", "prod-006"},
			ProductLine: "Dairy - All",
			StartDate:   startDate,
			EndDate:     endDate,
		},
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-002",
			SalePercent: 30,
			ProductIDs:  []string{"prod-007", "prod-008"},
			ProductLine: "Meat & Seafood - Premium",
			StartDate:   startDate,
			EndDate:     endDate,
		},
		{
			SalesID:     "sale-" + uuid.New().String(),
			StoreID:     "store-002",
			SalePercent: 15,
			ProductIDs:  []string{"prod-009", "prod-010"},
			ProductLine: "Bakery - Fresh",
			StartDate:   startDate,
			EndDate:     endDate,
		},
	}

	allSales := append(seattleSales, bellevueSales...)

	for _, sale := range allSales {
		av, err := attributevalue.MarshalMap(sale)
		if err != nil {
			log.Printf("Error marshaling sale: %v", err)
			continue
		}

		_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String("Sales"),
			Item:      av,
		})
		if err != nil {
			log.Printf("Error inserting sale: %v", err)
		} else {
			fmt.Printf("Inserted sale: %d%% off for %s at store %s\n", int(sale.SalePercent), sale.ProductLine, sale.StoreID)
		}
	}
}
