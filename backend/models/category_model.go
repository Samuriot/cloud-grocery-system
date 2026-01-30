package models

type Category struct {
	CategoryID     string  `json:"category_id" dynamodbav:"CategoryID"`
	Name           string  `json:"name" dynamodbav:"Name"`
	ParentCategory *string `json:"parent_category,omitempty" dynamodbav:"ParentCategory,omitempty"`
}
