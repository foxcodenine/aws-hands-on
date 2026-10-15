package models

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// validCategories lists the categories a product is allowed to have.
var validCategories = []string{"Electronics", "Audio", "Computers", "Accessories", "Home"}

// ---------------------------------------------------------------------

// Categories returns a copy of the allowed categories.
// Other packages can use the list without changing the original.
func Categories() []string {
	return slices.Clone(validCategories)
}

// ProductInput holds the data a client sends to create or update a product.
// The server sets the ID, timestamps and who created or updated it.
type ProductInput struct {
	Title       string  `json:"title"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`

	// For PUT: the version the client last read. Ignored for POST.
	Version int `json:"version"`
}

// ---------------------------------------------------------------------

// Validate checks the title, category, description and price.
// It returns one message per invalid field, or nil when all checks pass.
// Missing fields are checked as empty strings or 0.
//
// The two-decimal price rule is not enforced because float64 stores approximate values.
func (in ProductInput) Validate() []string {
	var problems []string

	// Step 1: count characters, not bytes. "Café" has 4 characters but uses 5 bytes.
	titleLength := utf8.RuneCountInString(in.Title)
	descriptionLength := utf8.RuneCountInString(in.Description)

	// Step 2: check that the title is 1 to 200 characters long.
	if titleLength < 1 || titleLength > 200 {
		problems = append(problems, "title: must be 1 to 200 characters")
	}

	// Step 3: check that the category is in the allowed list.
	if !slices.Contains(validCategories, in.Category) {
		allowed := strings.Join(validCategories, ", ")
		problems = append(problems, "category: must be one of "+allowed)
	}

	// Step 4: check that the description is 1 to 1000 characters long.
	if descriptionLength < 1 || descriptionLength > 1000 {
		problems = append(problems, "description: must be 1 to 1000 characters")
	}

	// Step 5: check that the price is greater than zero.
	if in.Price <= 0 {
		problems = append(problems, "price: must be greater than zero")
	}

	return problems
}
