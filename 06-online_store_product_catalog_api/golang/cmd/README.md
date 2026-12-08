# Lambda entrypoints

Each folder contains the entrypoint for one Go Lambda. From `golang/`, I run `./build.sh` to compile each folder into its own `build/<name>/bootstrap`. Terraform packages those binaries for Lambda. [Build script](../build.sh)

| Lambda | What it does |
|---|---|
| [`get_product`](./get_product/main.go) | Reads one product and can send a view to Firehose. |
| [`image_url`](./image_url/main.go) | Creates a temporary link to download a product photo from S3. |
| [`insert_product`](./insert_product/main.go) | Validates and creates a product. |
| [`options`](./options/main.go) | Answers browser CORS preflight requests. |
| [`process_image`](./process_image/main.go) | Handles upload notifications from SQS and saves photo metadata on the product. |
| [`query_products`](./query_products/main.go) | Lists products and can filter them by category. |
| [`transform_views`](./transform_views/main.go) | Drops test views, rejects invalid records, and adds product details before S3 delivery. |
| [`update_product`](./update_product/main.go) | Updates an existing product with a version check. |
| [`upload_url`](./upload_url/main.go) | Creates a temporary link to upload a product photo to S3. |

For the Firehose transform, I start with `main.go` to see how it sets up DynamoDB and starts the handler. Then I follow `transform.go` from the batch to one record and its product lookup. [Startup](./transform_views/main.go) · [Batch handler](./transform_views/transform.go) · [Streaming notes](../../docs/notes/09-1-streaming.md)
