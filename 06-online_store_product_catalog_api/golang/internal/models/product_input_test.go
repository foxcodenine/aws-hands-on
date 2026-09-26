package models

import (
	"strings"
	"testing"
)

// A product that follows every rule gets no problems back.
func TestValidateAcceptsAValidProduct(t *testing.T) {
	input := ProductInput{
		Title:       "Wireless Mouse",
		Category:    "Electronics",
		Description: "Two-button wireless mouse",
		Price:       29.99,
	}

	problems := input.Validate()

	if len(problems) != 0 {
		t.Errorf("got %d problems, want 0: %v", len(problems), problems)
	}
}

// ---------------------------------------------------------------------

// The course's bad example: an empty title, an unknown category, a negative
// price - and no description, which the course's own schema requires too. So
// four problems, one per field, in this order.
func TestValidateRejectsTheCourseBadExample(t *testing.T) {
	input := ProductInput{
		Title:    "",
		Category: "InvalidCategory",
		Price:    -10,
	}

	problems := input.Validate()

	want := []string{"title:", "category:", "description:", "price:"}

	if len(problems) != len(want) {
		t.Fatalf("got %d problems, want %d: %v", len(problems), len(want), problems)
	}

	for i, field := range want {
		if !strings.HasPrefix(problems[i], field) {
			t.Errorf("problem %d = %q, want it to start with %q", i, problems[i], field)
		}
	}
}
