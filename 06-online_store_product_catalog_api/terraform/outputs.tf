output "api_url" {
  description = "API base URL, including the stage; append /products to list products"
  value       = aws_api_gateway_stage.stage.invoke_url
}

output "recommendations_url" {
  description = "Public base URL for recommendations, empty when recommendations are disabled"
  value       = local.recommendations_on ? "http://${aws_lb.recommendations[0].dns_name}" : ""
}

output "products_table" {
  description = "DynamoDB table name, used by Lambdas as PRODUCTS_TABLE"
  value       = aws_dynamodb_table.products.name
}

output "s3_product_images" {
  description = "S3 photo bucket name, used by Lambdas as PRODUCT_IMAGES_BUCKET"
  value       = aws_s3_bucket.product_images.bucket
}

output "cache_endpoint" {
  description = "Valkey address (hostname:port), used by Lambdas as CACHE_ENDPOINT"
  value       = local.cache_endpoint
}
