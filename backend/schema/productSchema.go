package schema

type Category struct {
	Name string  `json:"category"`
}

// Product represents a product model
type Product struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Ingredients  []string `json:"ingredients"`
	Price        float64  `json:"price"`
	ImageURL     string   `json:"image_url"`
	Categories	 []Category `json:"categories"`
}