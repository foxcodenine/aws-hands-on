//go:build unit

package recommend

import (
	"slices"
	"testing"

	"06-online_store_product_catalog_api/internal/models"
)

func TestForProductReturnsTheOtherProduct(t *testing.T) {
	first := models.Product{ID: "prod_001"}
	second := models.Product{ID: "prod_002"}
	categoryProducts := []models.Product{first, second}

	got := ForProduct(first, categoryProducts)

	want := []models.Product{second}
	if !slices.Equal(got, want) {
		t.Errorf("recommendations = %v, want %v", got, want)
	}
}

// ----

func TestForProductReturnsAnEmptyListWhenTheProductIsAlone(t *testing.T) {
	product := models.Product{ID: "prod_001"}
	categoryProducts := []models.Product{product}

	got := ForProduct(product, categoryProducts)

	if got == nil || len(got) != 0 {
		t.Errorf("recommendations = %#v, want an empty slice", got)
	}
}

// ----

func TestForProductReturnsTheFirstThreeByID(t *testing.T) {
	viewedProduct := models.Product{ID: "prod_001"}
	second := models.Product{ID: "prod_002"}
	third := models.Product{ID: "prod_003"}
	fourth := models.Product{ID: "prod_004"}
	fifth := models.Product{ID: "prod_005"}
	categoryProducts := []models.Product{fifth, third, viewedProduct, fourth, second}

	got := ForProduct(viewedProduct, categoryProducts)

	want := []models.Product{second, third, fourth}
	if !slices.Equal(got, want) {
		t.Errorf("recommendations = %v, want %v", got, want)
	}
}
