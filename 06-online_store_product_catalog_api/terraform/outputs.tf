output "api_url" {
  description = "Base URL for the API - append /products/{id}"
  value       = aws_api_gateway_stage.stage.invoke_url
}
