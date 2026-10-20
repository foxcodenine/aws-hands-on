# ==================================================================================================
# API GATEWAY
#
#   GET     /products                   -> query_products   (?category= to filter)
#   POST    /products                   -> insert_product
#   OPTIONS /products                   -> options          (CORS preflight)
#   GET     /products/{id}              -> get_product
#   PUT     /products/{id}              -> update_product
#   OPTIONS /products/{id}              -> options
#   POST    /products/{id}/upload-url   -> upload_url       (a link to upload the photo)
#   OPTIONS /products/{id}/upload-url   -> options
#   GET     /products/{id}/image-url    -> image_url        (a link to download the photo)
#   OPTIONS /products/{id}/image-url    -> options
# ==================================================================================================

# Create the REST API; its paths and Lambda connections are added below.
resource "aws_api_gateway_rest_api" "api" {
  name = "${local.name}-api"
}

# --- The URL paths --------------------------------------------------------------------------------

# AWS creates the root path "/" automatically with the API.
# root_resource_id is the id of that "/" path.
# Using it as parent_id puts "products" directly under "/", giving /products.
resource "aws_api_gateway_resource" "products" {
  rest_api_id = aws_api_gateway_rest_api.api.id
  parent_id   = aws_api_gateway_rest_api.api.root_resource_id
  path_part   = "products"
}

# Add /{id} under /products, giving /products/{id}.
# For /products/123, the Go handler reads "123" from req.PathParameters["id"].
resource "aws_api_gateway_resource" "product_id" {
  rest_api_id = aws_api_gateway_rest_api.api.id
  parent_id   = aws_api_gateway_resource.products.id
  path_part   = "{id}"
}

# /products/{id}/upload-url: request a link to upload the photo directly to S3.
resource "aws_api_gateway_resource" "upload_url" {
  rest_api_id = aws_api_gateway_rest_api.api.id
  parent_id   = aws_api_gateway_resource.product_id.id
  path_part   = "upload-url"
}

# /products/{id}/image-url: request a link to download the photo directly from S3.
resource "aws_api_gateway_resource" "image_url" {
  rest_api_id = aws_api_gateway_rest_api.api.id
  parent_id   = aws_api_gateway_resource.product_id.id
  path_part   = "image-url"
}

# --- The routes -----------------------------------------------------------------------------------

# Map each HTTP method and URL path to the Lambda that handles it.
# path holds the API Gateway resource ID, not the URL text.
# Key by route, not Lambda: options handles all four OPTIONS routes.
locals {
  routes = {
    "GET /products"     = { path = aws_api_gateway_resource.products.id, method = "GET", function = "query_products" }
    "POST /products"    = { path = aws_api_gateway_resource.products.id, method = "POST", function = "insert_product" }
    "OPTIONS /products" = { path = aws_api_gateway_resource.products.id, method = "OPTIONS", function = "options" }

    "GET /products/{id}"     = { path = aws_api_gateway_resource.product_id.id, method = "GET", function = "get_product" }
    "PUT /products/{id}"     = { path = aws_api_gateway_resource.product_id.id, method = "PUT", function = "update_product" }
    "OPTIONS /products/{id}" = { path = aws_api_gateway_resource.product_id.id, method = "OPTIONS", function = "options" }

    "POST /products/{id}/upload-url"    = { path = aws_api_gateway_resource.upload_url.id, method = "POST", function = "upload_url" }
    "OPTIONS /products/{id}/upload-url" = { path = aws_api_gateway_resource.upload_url.id, method = "OPTIONS", function = "options" }

    "GET /products/{id}/image-url"     = { path = aws_api_gateway_resource.image_url.id, method = "GET", function = "image_url" }
    "OPTIONS /products/{id}/image-url" = { path = aws_api_gateway_resource.image_url.id, method = "OPTIONS", function = "options" }
  }
}

# 1. Method - add an HTTP method (GET, POST, etc.) to each route's path.
#    A path with no method rejects everything.
resource "aws_api_gateway_method" "routes" {
  for_each = local.routes

  rest_api_id = aws_api_gateway_rest_api.api.id
  resource_id = each.value.path
  http_method = each.value.method

  # No caller authentication yet; these routes are public.
  authorization = "NONE"
}

# 2. Integration - connect each API route to the Lambda that handles its requests.
resource "aws_api_gateway_integration" "routes" {
  for_each = local.routes

  rest_api_id = aws_api_gateway_rest_api.api.id
  resource_id = each.value.path
  http_method = each.value.method

  # AWS_PROXY sends request details to Lambda as an event.
  # Our Go code reads APIGatewayProxyRequest and returns APIGatewayProxyResponse.
  type = "AWS_PROXY"

  # Invoke the Lambda named in this route's function field.
  uri = aws_lambda_function.functions[each.value.function].invoke_arn

  # Always POST, even for GET routes: this is how API Gateway calls the Lambda
  # service, not the caller's verb.
  integration_http_method = "POST"

  # AWS rejects an integration for a method that doesn't exist yet.
  depends_on = [aws_api_gateway_method.routes]
}

# --- Permission to invoke -------------------------------------------------------------------------

# This permission allows API Gateway to invoke the Lambda.
# The role in iam.tf controls what the Lambda can do.
#
#   API Gateway --calls--> Lambda --writes--> CloudWatch Logs
#               ^                 ^
#               this permission   the role (iam.tf)
#
# Without this permission, API Gateway returns 500 before the Lambda runs.

resource "aws_lambda_permission" "api_gateway" {
  # One permission per Lambda; toset removes repeats such as options.
  # process_image is excluded because S3 invokes it, not API Gateway.
  for_each = toset([for route in local.routes : route.function])

  statement_id  = "AllowExecutionFromAPIGateway"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.functions[each.key].function_name
  principal     = "apigateway.amazonaws.com"

  # Limit calls to this API, across all its stages, HTTP methods and paths.
  source_arn = "${aws_api_gateway_rest_api.api.execution_arn}/*/*"
}

# --- Deployment and stage -------------------------------------------------------------------------

# A deployment is a saved copy of the API's paths, methods and integrations.
# The stage below publishes this copy at the API URL.
resource "aws_api_gateway_deployment" "api" {
  rest_api_id = aws_api_gateway_rest_api.api.id

  # Hash the methods and integrations to detect API configuration changes.
  # A changed hash makes Terraform create a new deployment on apply.
  triggers = {
    redeployment = sha1(jsonencode([
      aws_api_gateway_method.routes,
      aws_api_gateway_integration.routes,
    ]))
  }

  lifecycle {
    # Create the replacement before deleting the stage's current deployment.
    create_before_destroy = true
  }
}

# Publish this deployment at the stage named by var.stage.
# With the default dev stage, the API's base URL ends in /dev.
resource "aws_api_gateway_stage" "stage" {
  deployment_id = aws_api_gateway_deployment.api.id
  rest_api_id   = aws_api_gateway_rest_api.api.id
  stage_name    = var.stage
}
