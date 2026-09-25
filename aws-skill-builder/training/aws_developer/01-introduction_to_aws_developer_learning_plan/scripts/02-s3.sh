#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/00-env.sh"
: "${COURSE_BUCKET:?Not logged in: run aws login --profile developer}"

if aws s3api head-bucket --bucket "$COURSE_BUCKET" 2>/dev/null; then
    echo "Your course bucket already exists: $COURSE_BUCKET"
    exit 0
fi

# The us-east-1 Region must omit the location constraint
if [ "$AWS_REGION" = "us-east-1" ]; then
    aws s3api create-bucket --bucket "$COURSE_BUCKET"
else
    aws s3api create-bucket --bucket "$COURSE_BUCKET" \
        --create-bucket-configuration LocationConstraint="$AWS_REGION"
fi

echo "Your course bucket: $COURSE_BUCKET (Region: $AWS_REGION)"
