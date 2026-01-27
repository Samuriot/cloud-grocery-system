package models

// Product represents a product model
type Product struct {
	ProductID    string   `json:"product_id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Ingredients  []string `json:"ingredients"`
	Price        float64  `json:"price"`
	ImageURL     string   `json:"image_url"`
	CategoryIDs  []string `json:"category_ids"`
	ProductLine  string   `json:"product_line"`
	CreatedAt    int64    `json:"created_at"`
	UpdatedAt    int64    `json:"updated_at"`
}
