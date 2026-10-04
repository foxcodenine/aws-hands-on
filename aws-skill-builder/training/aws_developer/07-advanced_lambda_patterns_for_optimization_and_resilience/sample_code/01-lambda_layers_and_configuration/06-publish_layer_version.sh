# Step 3: publish the zip as a new layer version; the answer includes its ARN
aws lambda publish-layer-version \
    --layer-name product-utilities \
    --description "Shared utilities for product management" \
    --zip-file fileb://product-utilities-layer.zip \
    --compatible-runtimes python3.13
