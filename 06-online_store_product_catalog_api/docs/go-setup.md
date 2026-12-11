# Initialize the module

go mod init 06-online_store_product_catalog_api

# Install the Lambda runtime library (same version as 05)
go get github.com/aws/aws-lambda-go@v1.54.0

# Mark dependencies as direct once the code imports them
go mod tidy

# Install the AWS SDK v2 modules for DynamoDB (same versions as 05)
go get github.com/aws/aws-sdk-go-v2@v1.43.0
go get github.com/aws/aws-sdk-go-v2/config@v1.32.31
go get github.com/aws/aws-sdk-go-v2/service/dynamodb@v1.62.0
go get github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue@v1.20.54
go mod tidy

# Install uuid, for new product ids (same version as 05)
go get github.com/google/uuid@v1.6.0

# aws-sdk-go-v2/credentials was already an indirect dependency; the
# integration tests import it directly, to give DynamoDB Local a placeholder
# credentials provider. Mark it direct.
go mod tidy

# smithy-go was already an indirect dependency (the AWS SDK uses it); the
# repository imports it directly, to read an AWS error's code and spot
# DynamoDB throttling. Mark it direct.
go mod tidy

# Install the S3 SDK, for presigned photo URLs (lesson 6). v1.106.0 is the
# release built against the core SDK already here (v1.43.0); the newest one
# would have upgraded the core SDK and smithy-go as well.
go get github.com/aws/aws-sdk-go-v2/service/s3@v1.106.0
go mod tidy

# Install valkey-go, Valkey's own Go client, for the cache (lesson 6, module 2).
# It only adds itself and golang.org/x/sys; nothing already here changed.
go get github.com/valkey-io/valkey-go@v1.0.78
go mod tidy

# Install the Parameter Store SDK (Systems Manager, "ssm"), for the settings
# that change without a deploy (lesson 7, module 1). v1.73.0 is the release
# built against the core SDK already here (v1.43.0), as with S3.
go get github.com/aws/aws-sdk-go-v2/service/ssm@v1.73.0
go mod tidy

# 2026-10-30: remove the unused SSM SDK after deleting the settings package
# and its repository/entrypoint wiring ahead of the lesson 7 rebuild.
# Run from golang/; the earlier installation above is kept as command history.
go mod tidy

# 2026-10-30: first rebuild step, a single load of the two cache settings.
# Reuse the same SSM version; keep the existing SDK versions unchanged.
go get github.com/aws/aws-sdk-go-v2/service/ssm@v1.73.0
go mod tidy

# Install the Firehose SDK for product-view events (lesson 9, step 4b).
# This commit resolves to Firehose v1.46.0 and matches the core SDK v1.43.0.
go get github.com/aws/aws-sdk-go-v2/service/firehose@4fef3455fe2dcb5ea3de4e9fbacf889b84c8a255

# Mark Firehose as a direct dependency after the sender imports it (step 4c).
go mod tidy

# Install Chi for the recommendations HTTP routes in lesson 10, step 5d.
# Use the same version as tutorial 03.
go get github.com/go-chi/chi/v5@v5.3.1
go mod tidy
