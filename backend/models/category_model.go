package models

type Category struct {
	CategoryID     string  `json:"category_id"`
	Name           string  `json:"name"`
	ParentCategory *string `json:"parent_category,omitempty"`
	CreatedAt      int64   `json:"created_at"`
	UpdatedAt      int64   `json:"updated_at"`
}
