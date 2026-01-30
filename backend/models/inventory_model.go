package models

type Inventory struct {
	StoreID     string `json:"store_id" dynamodbav:"StoreID"`
	ProductID   string `json:"product_id" dynamodbav:"ProductID"`
	Quantity    int    `json:"quantity" dynamodbav:"Quantity"`
	LastUpdated int64  `json:"last_updated" dynamodbav:"LastUpdated"`
}
