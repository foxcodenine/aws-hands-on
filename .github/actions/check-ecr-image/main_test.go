//go:build unit

package main

import (
	"math"
	"strconv"
	"testing"
)

func TestInspectImageTags(t *testing.T) {
	// Arrange
	tests := []struct {
		name   string
		images []imageID
		want   lookupResult
	}{
		{
			name: "empty repository",
			want: lookupResult{NextVersion: "v1"},
		},
		{
			name:   "commit and local tags only",
			images: []imageID{{Tag: "git-abc"}, {Tag: "local-20270101"}},
			want:   lookupResult{Exists: true, NextVersion: "v1"},
		},
		{
			name: "ignore malformed release tags",
			images: []imageID{
				{Tag: "v"}, {Tag: "v0"}, {Tag: "v01"}, {Tag: "v-2"},
				{Tag: "v+3"}, {Tag: "v1.2"}, {Tag: "v5-test"}, {Tag: "V9"},
			},
			want: lookupResult{NextVersion: "v1"},
		},
		{
			name: "find the highest number even after the commit matches",
			images: []imageID{
				{Tag: "v9"}, {Tag: "git-abc"}, {Tag: "v2"}, {Tag: "v10"}, {Tag: "v4"},
			},
			want: lookupResult{Exists: true, CurrentVersion: "v10", NextVersion: "v11"},
		},
		{
			name:   "a longer commit tag is not an exact match",
			images: []imageID{{Tag: "git-abcdef"}, {Tag: "v1"}},
			want:   lookupResult{CurrentVersion: "v1", NextVersion: "v2"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Act
			got, err := inspectImageTags(test.images, "git-abc")

			// Assert
			if err != nil {
				t.Fatal(err)
			}

			if got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

// ----

func TestInspectImageTagsRejectsOverflow(t *testing.T) {
	images := []imageID{{Tag: "v" + strconv.Itoa(math.MaxInt)}}

	_, err := inspectImageTags(images, "git-abc")

	if err == nil {
		t.Fatal("expected an error when the next version would overflow")
	}
}
