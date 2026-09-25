# Initialize the module

go mod init 06-online_store_product_catalog_api

# Install the Lambda runtime library (same version as 05)
go get github.com/aws/aws-lambda-go@v1.54.0

# Mark dependencies as direct once the code imports them
go mod tidy
