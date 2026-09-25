output "api_url" {
  description = "Base URL for the API - append /products/{id}"
  value       = aws_api_gateway_stage.stage.invoke_url
}

output "products_table" {
  description = "DynamoDB table the Lambdas read as PRODUCTS_TABLE"
  value       = aws_dynamodb_table.products.name
}
