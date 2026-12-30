# Sign in to AWS and set the developer profile for this shell.
aws login --profile developer  && export AWS_PROFILE=developer

# Read the deployed catalog API's base URL from the main Terraform stack.
API=$(terraform output -raw api_url)

# Request a temporary photo upload URL for prod_001 and extract it from the JSON response.
UPLOAD_URL=$(curl -s -X POST "$API/products/prod_001/upload-url" | jq -r .upload_url)

# Upload photo.jpg to S3 using the temporary URL and print the HTTP status code.
curl -X PUT -H 'Content-Type: image/jpeg' --upload-file photo.jpg "$UPLOAD_URL" -w "%{http_code}\n"

# Give the photo upload worker a few seconds to save the metadata.
sleep 5

# Fetch prod_001 to check that its photo metadata was saved.
curl -s "$API/products/prod_001"

# Check that the recommendations ECR repository exists and show its URL and settings.
aws ecr describe-repositories --repository-names aws-hands-on-06-recommendations --region eu-west-1

# Preview Fargate from terraform/ and save the plan as plain text. The test tag is a placeholder.
```bash
terraform plan \
  -var='recommendations_platform=fargate' \
  -var='recommendations_image_tag=test' \
  -no-color | tee /tmp/plan_fargate.txt
```

# Preview the default configuration from terraform/ and save the plan as plain text.
```bash
terraform plan -no-color | tee /tmp/plan_default.txt
```
