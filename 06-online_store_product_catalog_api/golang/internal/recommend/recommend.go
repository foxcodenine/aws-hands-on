package recommend

import (
	"slices"
	"strings"

	"06-online_store_product_catalog_api/internal/models"
)

// ForProduct returns up to three other products in ID order.
// The caller passes only products from the viewed product's category.
func ForProduct(viewedProduct models.Product, categoryProducts []models.Product) []models.Product {
	const maxRecommendations = 3

	// Build a new list so sorting it leaves the category list in its original order.
	recommendations := make([]models.Product, 0, len(categoryProducts))
	for _, product := range categoryProducts {
		if product.ID != viewedProduct.ID {
			recommendations = append(recommendations, product)
		}
	}

	slices.SortFunc(recommendations, func(first, second models.Product) int {
		return strings.Compare(first.ID, second.ID)
	})

	if len(recommendations) > maxRecommendations {
		return recommendations[:maxRecommendations]
	}

	return recommendations
}
