package models

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// The only categories a product may have - the course's list.
var validCategories = []string{"Electronics", "Audio", "Computers", "Accessories", "Home"}

// ---------------------------------------------------------------------

// Categories gives the allowed categories, for code outside this package (the
// cache uses it to know every category's list). It returns a copy, so no other
// package can change the real list by mistake.
func Categories() []string {
	return slices.Clone(validCategories)
}

// ProductInput is what a client may send in a POST or PUT body - the Go version
// of the course's Pydantic ProductInput. The id and the audit fields are never
// taken from the client: the server sets them.
type ProductInput struct {
	Title       string  `json:"title"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`

	// Only for a PUT: the version the client last read. A POST ignores it.
	Version int `json:"version"`
}

// ---------------------------------------------------------------------

// Validate checks the course's rules and returns one message per bad field, or
// nothing when the input is fine. A field the client didn't send arrives as its
// zero value ("" or 0), so these checks catch missing fields too.
//
// The course also limits price to two decimal places. That needs an exact
// decimal type; a float64 can't reliably tell 19.99 from 19.989999, so it's left out.
func (in ProductInput) Validate() []string {
	var problems []string

	// Lengths are counted in characters, not bytes: "Café" is 4, not 5.
	titleLength := utf8.RuneCountInString(in.Title)
	descriptionLength := utf8.RuneCountInString(in.Description)

	if titleLength < 1 || titleLength > 200 {
		problems = append(problems, "title: must be 1 to 200 characters")
	}

	if !slices.Contains(validCategories, in.Category) {
		allowed := strings.Join(validCategories, ", ")
		problems = append(problems, "category: must be one of "+allowed)
	}

	if descriptionLength < 1 || descriptionLength > 1000 {
		problems = append(problems, "description: must be 1 to 1000 characters")
	}

	if in.Price <= 0 {
		problems = append(problems, "price: must be greater than zero")
	}

	return problems
}
