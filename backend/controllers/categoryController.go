package controllers

import (
	"github.com/gofiber/fiber/v2"
	"4910/api/schema"
	"4910/api/mock"
)

var categories = mock.MockCategories

func GetAllCategories(c *fiber.Ctx) error {
	// create a slice to hold all the categories from category list
	categoryList := make([]schema.Category, 0, len(categories))
	for _, category := range categories {
		categoryList = append(categoryList, category)
	}
	return c.JSON(categoryList)
}