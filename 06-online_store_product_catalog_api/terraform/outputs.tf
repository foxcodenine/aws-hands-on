output "api_url" {
  description = "Base URL for the API - append /products/{id}"
  value       = aws_api_gateway_stage.stage.invoke_url
}

output "products_table" {
  description = "DynamoDB table the Lambdas read as PRODUCTS_TABLE"
  value       = aws_dynamodb_table.products.name
}

output "s3_product_images" {
  description = "S3 bucket the product photos are uploaded to, through presigned URLs"
  value       = aws_s3_bucket.product_images.bucket
}

output "cache_endpoint" {
  description = "The cache's address and port - what the Lambdas get as CACHE_ENDPOINT"
  value       = local.cache_endpoint
}