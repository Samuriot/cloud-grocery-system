package controllers_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	controllers "4910/api/controllers"
	"4910/api/mock"
	"4910/api/schema"
)

func TestGetAllProducts(t *testing.T) {
	app := fiber.New()
	app.Get("/products", controllers.GetAllProducts)

	req := httptest.NewRequest("GET", "/products", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	var products []schema.Product
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		t.Fatal(err)
	}

	if len(products) != len(mock.GetMockProducts()) {
		t.Fatalf("expected %d products, got %d", len(mock.GetMockProducts()), len(products))
	}
}

func TestGetProductByID(t *testing.T) {
	app := fiber.New()
	app.Get("/products/:id", controllers.GetProductByID)

	existing := mock.GetMockProducts()[0]

	t.Run("existing product", func(t *testing.T) {
		req := httptest.NewRequest("GET", fmt.Sprintf("/products/%s", existing.ID), nil)
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("expected status 200, got %d", resp.StatusCode)
		}
		defer resp.Body.Close()

		var p schema.Product
		if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if p.ID != existing.ID {
			t.Fatalf("expected id %s, got %s", existing.ID, p.ID)
		}
	})

	t.Run("non-existing product", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/products/not-an-id", nil)
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 404 {
			t.Fatalf("expected status 404, got %d", resp.StatusCode)
		}
		defer resp.Body.Close()

		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["message"] != "Product not found" {
			t.Fatalf("unexpected error message: %v", body)
		}
	})
}
