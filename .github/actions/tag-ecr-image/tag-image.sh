#!/usr/bin/env bash
# Give the image published by registry-push a release tag such as v1.
# action.yml passes the three inputs to Bash as environment variables.

# Stop on a failed command (-e) or a missing variable (-u).
set -eu

# Step 1. Ask ECR for the image identified by the commit tag.
# ECR groups all tags for the same image under one digest.
image=$(aws ecr describe-images \
	--repository-name "$REPOSITORY" \
	--image-ids "imageTag=$IMAGE_TAG" \
	--query 'imageDetails[0]' \
	--output json)

# jq reads the JSON passed in by <<<. The -r option removes the JSON quotes.
# With -e, a missing digest stops the script.
digest=$(jq -er '.imageDigest' <<< "$image")
echo "Commit tag $IMAGE_TAG points to $digest"

# Step 2. Look for an existing release on this image, even if a newer one exists.
# jq checks each tag and keeps only release numbers like v1 and v2.
release=$(jq -r '.imageTags[] | select(test("^v[1-9][0-9]*$"))' <<< "$image")

# -n means the lookup found a non-empty release tag.
if [[ -n "$release" ]]; then
	echo "Reusing $release for $IMAGE_TAG"
	exit 0
fi

# Step 3. Read the manifest by digest. It describes the image already in ECR.
# This lets us add a tag without downloading or rebuilding the image.
manifest=$(aws ecr batch-get-image \
	--repository-name "$REPOSITORY" \
	--image-ids "imageDigest=$digest" \
	--query 'images[0].imageManifest' \
	--output text)

# -z checks for empty text. The AWS CLI prints None for a missing manifest.
if [[ -z "$manifest" || "$manifest" == "None" ]]; then
	echo "Could not read the manifest for $IMAGE_TAG ($digest)." >&2
	exit 1
fi

# Step 4. Attach the next release tag to the same digest.
# Immutable tags prevent overwrites. If the number is taken, rerun registry-push.
aws ecr put-image \
	--repository-name "$REPOSITORY" \
	--image-tag "$NEXT_VERSION" \
	--image-digest "$digest" \
	--image-manifest "$manifest" \
	--query 'image.imageId.imageDigest' \
	--output text

echo "Published $NEXT_VERSION for $IMAGE_TAG ($digest)"
