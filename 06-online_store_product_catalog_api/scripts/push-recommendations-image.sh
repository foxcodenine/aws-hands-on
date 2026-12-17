#!/usr/bin/env bash
# Build the recommendations image on my computer and upload it to Amazon ECR.
#
# I first sign in to the AWS CLI with "aws login --profile developer".
# This script uses that session to get a temporary password for Docker.
# After the upload, it prints the tag I can use to deploy this version later.

# -e stops the script when a command fails.
# -u stops the script if I use a variable that has never been set.
# pipefail makes the login pipeline fail if either AWS or Docker fails.
set -euo pipefail

# Step 1. Sets the AWS profile, region and ECR repository name.
profile="${AWS_PROFILE:-developer}"
region="eu-west-1"
repository_name="aws-hands-on-06-recommendations"

# Step 2. Asks AWS for the account ID of the signed-in user.
account_id=$(aws sts get-caller-identity \
	--profile "$profile" \
	--region "$region" \
	--query Account \
	--output text)

# Step 3. Uses the account ID and region to construct the ECR registry address and repository URL.
# The recommendations repository is where the image goes inside that registry.
registry="${account_id}.dkr.ecr.${region}.amazonaws.com"
repository_url="$registry/$repository_name"

# Step 4. Gets a temporary password from ECR and uses it to sign Docker in.
# The pipe (|) sends the password to Docker's input, where --password-stdin reads it.
aws ecr get-login-password --profile "$profile" --region "$region" |
	docker login --username AWS --password-stdin "$registry"

# Step 5. Creates a unique image tag using the current date and time.
# ECR has immutable tags enabled, so we cannot reuse an existing tag.
tag="local-$(date -u +%Y%m%d-%H%M%S-%N)"
image="$repository_url:$tag"

# Step 6. Moves into the golang/ directory.
# Docker needs the whole Go module because the Dockerfile copies go.mod and the source.
script_dir=$(dirname "$0")
cd "$script_dir/../golang"

# Step 7. Builds the Docker image using our existing Dockerfile.
# Build for Linux on amd64. The final dot gives Docker the current folder (golang/).
docker build \
	--platform linux/amd64 \
	--file cmd/recommendations/Dockerfile \
	--tag "$image" \
	.

# Step 8. Uploads the image to ECR and prints its tag.
docker push "$image"
printf 'Pushed %s\n' "$image"
printf 'Image tag %s\n' "$tag"
