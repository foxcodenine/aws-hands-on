// This command checks ECR for a tag using the AWS CLI.
// It prints true or false so the GitHub action can pass the result to later steps.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	// Step 1. Check that the action supplied both a repository name and an image tag.
	// os.Args[0] is the program name, so the two inputs are at positions 1 and 2.
	if len(os.Args) != 3 || os.Args[1] == "" || os.Args[2] == "" {
		fmt.Fprintln(os.Stderr, "Usage: check-ecr-image <repository> <image-tag>")
		os.Exit(1)
	}

	// Step 2. Check whether the repository already has an image with this tag.
	exists, err := imageTagExists(os.Args[1], os.Args[2])

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Step 3. Print true or false so action.yml can save the answer in image_exists.
	fmt.Println(exists)
}

// ----

// See README.md in this folder for a step-by-step example of how the lookup works.
func imageTagExists(repository string, tag string) (bool, error) {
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
		return false, fmt.Errorf("list images in %s: %w", repository, err)
	}

	// Read just the imageTag field from each entry in the imageIds list.
	var images struct {
		ImageIDs []struct {
			Tag string `json:"imageTag"`
		} `json:"imageIds"`
	}
	err = json.Unmarshal(output, &images)

	if err != nil {
		return false, fmt.Errorf("read ECR image list: %w", err)
	}

	// The workflow uses the full commit SHA as the tag, so look for an exact match.
	for _, image := range images.ImageIDs {
		if image.Tag == tag {
			return true, nil
		}
	}

	return false, nil
}
