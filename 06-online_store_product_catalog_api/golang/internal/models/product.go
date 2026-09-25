package models

// Product is one item in the catalog.
//
// The json tags set the field names in API responses, so they match the course:
// {"id": "prod_001", "name": "Wireless Headphones", "price": 199.99, "category": "Electronics"}
type Product struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}
