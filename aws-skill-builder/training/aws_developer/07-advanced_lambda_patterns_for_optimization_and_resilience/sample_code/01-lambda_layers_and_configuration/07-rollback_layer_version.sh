# Point functions back at an earlier layer version

# Quickly revert function to previous layer version
aws lambda update-function-configuration \
    --function-name product-search \
    --layers arn:aws:lambda:region:account:layer:product-utils:1

# Batch rollback multiple functions
for func in product-search checkout-process user-auth; do
    aws lambda update-function-configuration \
        --function-name $func \
        --layers arn:aws:lambda:region:account:layer:product-utils:1
done
