package models

type Sale struct {
	SaleID      string   `json:"sale_id"`
	SalePercent float32  `json:"sale_percent"`
	ProductIDs  []string `json:"product_ids"`
	ProductLine string   `json:"product_line"`
	StartDate   int64    `json:"start_date"`
	EndDate     int64    `json:"end_date"`
	CreatedAt   int64    `json:"created_at"`
}