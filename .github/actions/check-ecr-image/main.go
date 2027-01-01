// Check for a commit tag and find the numbered releases in ECR.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
)

// A release tag starts with v followed by a positive number, like v1 or v10.
// The first digit must be 1–9, so v0 and v01 are skipped.
var releaseTagPattern = regexp.MustCompile(`^v[1-9][0-9]*$`)

// ECR lists one entry per tag, even when two tags point to the same image.
type imageID struct {
	Tag string `json:"imageTag"`
}

type lookupResult struct {
	Exists         bool   // Did we find the exact tag the action asked for?
	CurrentVersion string // Highest numbered tag, or empty before the first release.
	NextVersion    string // Next tag to publish, starting at v1.
}

// ----

// main reads the action’s inputs and prints one name=value line per output.
func main() {
	// Step 1. Only the publisher needs to check a specific commit tag.
	if len(os.Args) < 2 || len(os.Args) > 3 || os.Args[1] == "" {
		fmt.Fprintln(os.Stderr, "Usage: check-ecr-image <repository> [image-tag]")
		os.Exit(1)
	}

	repository := os.Args[1]
	targetTag := ""

	if len(os.Args) == 3 {
		targetTag = os.Args[2]
	}

	// Step 2. Fetch the tags once for both checks.
	images, err := listTaggedImages(repository)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Step 3. Check for the requested tag and work out the release numbers.
	result, err := inspectImageTags(images, targetTag)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Step 4. Only print outputs after the whole lookup succeeds.
	fmt.Printf("exists=%t\n", result.Exists)
	fmt.Printf("current-version=%s\n", result.CurrentVersion)
	fmt.Printf("next-version=%s\n", result.NextVersion)
}

// ----

// listTaggedImages uses the AWS CLI to fetch the repository’s image tags from ECR.
func listTaggedImages(repository string) ([]imageID, error) {
	// Ask the AWS CLI to list the tagged images in this repository as JSON.
	command := exec.Command("aws", "ecr", "list-images",
		"--repository-name", repository,
		"--filter", "tagStatus=TAGGED",
		"--output", "json",
		"--no-cli-pager",
	)

	// Send AWS errors to the workflow log and capture the JSON in output.
	command.Stderr = os.Stderr
	output, err := command.Output()

	if err != nil {
		return nil, fmt.Errorf("list images in %s: %w", repository, err)
	}

	// Read just the imageTag field from each entry in the imageIds list.
	var response struct {
		ImageIDs []imageID `json:"imageIds"`
	}

	err = json.Unmarshal(output, &response)

	if err != nil {
		return nil, fmt.Errorf("read ECR image list: %w", err)
	}

	return response.ImageIDs, nil
}

// ----

// inspectImageTags checks for an exact match and finds the current and next release numbers.
func inspectImageTags(images []imageID, targetTag string) (lookupResult, error) {
	var result lookupResult
	highestReleaseNumber := 0

	for _, image := range images {
		tag := image.Tag

		// A higher version may appear later, even after we find the commit.
		if targetTag != "" && tag == targetTag {
			result.Exists = true
		}

		// Skip git- and local- tags when counting releases.
		if !releaseTagPattern.MatchString(tag) {
			continue
		}

		// Drop the v and compare numbers so v10 comes after v9.
		releaseNumber, err := strconv.Atoi(tag[1:])

		// Leave room to add one without overflowing an int.
		if err != nil || releaseNumber == math.MaxInt {
			return lookupResult{}, fmt.Errorf("release number too large to increment: %s", tag)
		}

		if releaseNumber > highestReleaseNumber {
			highestReleaseNumber = releaseNumber
			result.CurrentVersion = tag
		}
	}

	// With no numbered tags, the highest number stays at zero.
	nextReleaseNumber := highestReleaseNumber + 1
	result.NextVersion = "v" + strconv.Itoa(nextReleaseNumber)

	return result, nil
}
