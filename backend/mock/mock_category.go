package mock

import "4910/api/models"

// Mock Category data
var MockCategories = []models.Category{
	{
		Name:           "frozen",
		ParentCategory: nil,
	},
	{
		Name:           "produce",
		ParentCategory: nil,
	},
	{
		Name:           "fresh-fruit",
		ParentCategory: stringPtr("produce"),
	},
	{
		Name:           "fresh-vegetables",
		ParentCategory: stringPtr("produce"),
	},
	{
		Name:           "frozen-vegetables",
		ParentCategory: stringPtr("frozen"),
	},
	{
		Name:           "ice-cream",
		ParentCategory: stringPtr("frozen"),
	},
	{
		Name:           "apples",
		ParentCategory: stringPtr("fresh-fruit"),
	},
	{
		Name:           "broccoli",
		ParentCategory: stringPtr("fresh-vegetables"),
	},
	{
		Name:           "frozen-peas",
		ParentCategory: stringPtr("frozen-vegetables"),
	},
	{
		Name:           "vanilla-ice-cream",
		ParentCategory: stringPtr("ice-cream"),
	},
}

func stringPtr(s string) *string {
	return &s
}
