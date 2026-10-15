//go:build unit

package models

import (
	"strings"
	"testing"
)

// TestValidate checks valid inputs, invalid fields and the validation limits.
// Each named case checks the number of problems and which fields they belong to.
func TestValidate(t *testing.T) {
	cases := []struct {
		name  string
		input ProductInput
		want  []string // the problems, in order; empty means none
	}{
		{
			name: "valid product: headphones",
			input: ProductInput{
				Title:       "Wireless Headphones",
				Category:    "Electronics",
				Description: "High-quality wireless headphones",
				Price:       199.99,
			},
		},
		{
			name: "valid product: running shoes",
			input: ProductInput{
				Title:       "Running Shoes",
				Category:    "Home",
				Description: "Comfortable running shoes",
				Price:       129.99,
			},
		},
		{
			name: "empty title",
			input: ProductInput{
				Title:       "",
				Category:    "Electronics",
				Description: "Valid description",
				Price:       99.99,
			},
			want: []string{"title:"},
		},
		{
			name: "title at 200 characters",
			input: ProductInput{
				Title:       strings.Repeat("a", 200),
				Category:    "Electronics",
				Description: "Valid description",
				Price:       99.99,
			},
		},
		{
			name: "title at 201 characters",
			input: ProductInput{
				Title:       strings.Repeat("a", 201),
				Category:    "Electronics",
				Description: "Valid description",
				Price:       99.99,
			},
			want: []string{"title:"},
		},
		{
			name: "negative price",
			input: ProductInput{
				Title:       "Valid Product",
				Category:    "Electronics",
				Description: "Valid description",
				Price:       -50,
			},
			want: []string{"price:"},
		},
		{
			name: "zero price",
			input: ProductInput{
				Title:       "Valid Product",
				Category:    "Electronics",
				Description: "Valid description",
				Price:       0,
			},
			want: []string{"price:"},
		},
		{
			name: "unknown category",
			input: ProductInput{
				Title:       "Another Product",
				Category:    "NonexistentCategory",
				Description: "Valid description",
				Price:       199.99,
			},
			want: []string{"category:"},
		},
		{
			name: "description at 1000 characters",
			input: ProductInput{
				Title:       "Valid Product",
				Category:    "Electronics",
				Description: strings.Repeat("a", 1000),
				Price:       99.99,
			},
		},
		{
			name: "description at 1001 characters",
			input: ProductInput{
				Title:       "Valid Product",
				Category:    "Electronics",
				Description: strings.Repeat("a", 1001),
				Price:       99.99,
			},
			want: []string{"description:"},
		},
		{
			// The course's bad example: an empty title, an unknown category, a
			// negative price - and no description, which the course's own schema
			// requires too. So four problems, one per field, in this order.
			name: "the course's bad example: four problems",
			input: ProductInput{
				Title:    "",
				Category: "InvalidCategory",
				Price:    -10,
			},
			want: []string{"title:", "category:", "description:", "price:"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			problems := c.input.Validate()

			if len(problems) != len(c.want) {
				t.Fatalf("got %d problems, want %d: %v", len(problems), len(c.want), problems)
			}

			for i, field := range c.want {
				if !strings.HasPrefix(problems[i], field) {
					t.Errorf("problem %d = %q, want it to start with %q", i, problems[i], field)
				}
			}
		})
	}
}
