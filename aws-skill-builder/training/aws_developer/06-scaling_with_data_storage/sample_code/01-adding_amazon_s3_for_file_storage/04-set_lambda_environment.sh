# Set the environment variables the examples read, on each function you create
aws lambda update-function-configuration \
    --function-name <your-function-name> \
    --environment "Variables={PRODUCT_IMAGE_BUCKET=<your-bucket-name>,PRODUCT_TABLE=Products,LAMBDA_FUNCTION_ARN=<your-function-arn>}"
