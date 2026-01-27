package models

type Inventory struct {
	StoreID     string `json:"store_id"`
	ProductID   string `json:"product_id"`
	Quantity    int    `json:"quantity"`
	LastUpdated int64  `json:"last_updated"`
}
