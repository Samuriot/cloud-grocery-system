package mock

import "4910/api/schema"

// Mock Category data
var MockCategories = []schema.Category{
	{
		Name: "Frozen",
		ParentCategory: nil,
	},
	{
		Name: "Produce",
		ParentCategory: nil,
	},
	{
		Name: "Fresh Fruit",
		ParentCategory: stringPtr("Produce"),
	},
	{
		Name: "Fresh Vegetables",
		ParentCategory: stringPtr("Produce"),	
	},
	{
		Name: "Frozen Vegetables",
		ParentCategory: stringPtr("Frozen"),
	},
	{
		Name: "Ice Cream",
		ParentCategory: stringPtr("Frozen"),
	},
	{
		Name: "Apples",
		ParentCategory: stringPtr("Fresh Fruit"),
	},
	{
		Name: "Broccoli",
		ParentCategory: stringPtr("Fresh Vegetables"),
	},
	{
		Name: "Frozen Peas",
		ParentCategory: stringPtr("Frozen Vegetables"),
	},
	{
		Name: "Vanilla Ice Cream",
		ParentCategory: stringPtr("Ice Cream"),
	},
}

func stringPtr(s string) *string {
	return &s
}