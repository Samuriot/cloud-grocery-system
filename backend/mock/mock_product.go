package mock

import "4910/api/schema"

// Mock products data
var MockProducts = []schema.Product{
	{
		ID:          "1",
		Name:        "Mock Product 1",
		Description: "This is a mock product",
		Ingredients: []string{"Ingredient A", "Ingredient B"},
		Price:       9.99,
		ImageURL:    "http://example.com/image1.jpg",
		Categories:  []schema.Category{{Name: "frozen"}, {Name: "frozen-vegetables"}},
	},
	{
		ID:          "2",
		Name:        "Mock Product 2",
		Description: "This is another mock product",
		Ingredients: []string{"Ingredient C", "Ingredient D"},
		Price:       19.99,
		ImageURL:    "http://example.com/image2.jpg",
		Categories:  []schema.Category{{Name: "produce"}},
	},
		{
		ID:          "3",
		Name:        "Mock Product 3",
		Description: "This is a mock product",
		Ingredients: []string{"Ingredient E", "Ingredient F"},
		Price:       9.99,
		ImageURL:    "http://example.com/image3.jpg",
		Categories:  []schema.Category{{Name: "frozen"}, {Name: "frozen-vegetables"}},
	},
}