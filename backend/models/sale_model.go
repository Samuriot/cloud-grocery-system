package models

type Sale struct {
	SalesID     string   `json:"sale_id" dynamodbav:"SalesID"`
	StoreID     string   `json:"store_id" dynamodbav:"StoreID"`
	SalePercent float32  `json:"sale_percent" dynamodbav:"SalePercent"`
	ProductIDs  []string `json:"product_ids" dynamodbav:"ProductIDs"`
	ProductLine string   `json:"product_line" dynamodbav:"ProductLine"`
	StartDate   int64    `json:"start_date" dynamodbav:"StartDate"`
	EndDate     int64    `json:"end_date" dynamodbav:"EndDate"`
}
