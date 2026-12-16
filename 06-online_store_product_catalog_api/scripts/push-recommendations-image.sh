#!/usr/bin/env bash
# Before I can upload the recommendations image, Docker needs to sign in
# to Amazon ECR, the AWS service that stores Docker images.
#
# I first sign in to the AWS CLI with "aws login --profile developer".
# This script uses that session to get a temporary password for Docker.
# It signs Docker in and prints where the image will go. It does not upload it yet.

# -e stops the script when a command fails.
# -u stops the script if I use a variable that has never been set.
# pipefail makes the login pipeline fail if either AWS or Docker fails.
set -euo pipefail

# Step 1. Use the AWS profile I selected, or "developer" if AWS_PROFILE is empty or unset.
profile="${AWS_PROFILE:-developer}"
region="eu-west-1"
repository_name="aws-hands-on-06-recommendations"

# Step 2. Ask AWS for my account ID. I need it to build the ECR address.
account_id=$(aws sts get-caller-identity \
	--profile "$profile" \
	--region "$region" \
	--query Account \
	--output text)

# Step 3. Docker signs in to the registry for my account and region.
# The recommendations repository is where the image goes inside that registry.
registry="${account_id}.dkr.ecr.${region}.amazonaws.com"
repository_url="$registry/$repository_name"

# Step 4. Ask ECR for a temporary password and pass it straight to Docker.
# The pipe (|) sends the password to Docker's input, where --password-stdin reads it.
aws ecr get-login-password --profile "$profile" --region "$region" |
	docker login --username AWS --password-stdin "$registry"

# Step 5. Show the repository URL I'll use when I upload the image.
printf 'Repository URL %s\n' "$repository_url"
