# Source this, don't run it: source scripts/00-env.sh
# One Region for the whole learning plan; change it here if you prefer another.
export AWS_REGION="eu-west-1"
export AWS_DEFAULT_REGION="$AWS_REGION"
export AWS_PAGER=""
export AWS_PROFILE="developer"

# Bucket names are globally unique, so the name includes the account ID
if ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text 2>/dev/null); then
    export COURSE_BUCKET="online-store-assets-${ACCOUNT_ID}"
else
    echo "Not logged in: run 'aws login --profile developer'" >&2
fi
