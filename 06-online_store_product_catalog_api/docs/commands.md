aws login --profile developer  && export AWS_PROFILE=developer

API=$(terraform output -raw api_url)
UPLOAD_URL=$(curl -s -X POST "$API/products/prod_001/upload-url" | jq -r .upload_url)

curl -X PUT -H 'Content-Type: image/jpeg' --upload-file photo.jpg "$UPLOAD_URL" -w "%{http_code}\n"
sleep 5
curl -s "$API/products/prod_001"