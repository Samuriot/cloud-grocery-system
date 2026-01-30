package models

// Product represents a product model
type Product struct {
	ProductID   string   `json:"product_id" dynamodbav:"ProductID"`
	Name        string   `json:"name" dynamodbav:"Name"`
	Description string   `json:"description" dynamodbav:"Description"`
	Ingredients []string `json:"ingredients" dynamodbav:"Ingredients"`
	Price       float64  `json:"price" dynamodbav:"Price"`
	ImageURL    string   `json:"image_url" dynamodbav:"ImageURL"`
	CategoryIDs []string `json:"category_ids" dynamodbav:"CategoryIDs"`
	ProductLine string   `json:"product_line" dynamodbav:"ProductLine"`
}
