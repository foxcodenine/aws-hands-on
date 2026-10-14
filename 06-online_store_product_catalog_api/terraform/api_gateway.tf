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

# Nested under /products, so the full path is /products/{id}. The name in the
# braces is what the handler reads as req.PathParameters["id"].
resource "aws_api_gateway_resource" "product_id" {
  rest_api_id = aws_api_gateway_rest_api.api.id
  parent_id   = aws_api_gateway_resource.products.id
  path_part   = "{id}"
}

# /products/{id}/upload-url - asks for a link to upload that product's photo.
resource "aws_api_gateway_resource" "upload_url" {
  rest_api_id = aws_api_gateway_rest_api.api.id
  parent_id   = aws_api_gateway_resource.product_id.id
  path_part   = "upload-url"
}

# /products/{id}/image-url - asks for a link to download that product's photo.
resource "aws_api_gateway_resource" "image_url" {
  rest_api_id = aws_api_gateway_rest_api.api.id
  parent_id   = aws_api_gateway_resource.product_id.id
  path_part   = "image-url"
}

# --- The routes -----------------------------------------------------------------------------------

# One entry per route, keyed by the route itself. Each says which path, which
# verb, and which Lambda answers it. Keyed by route rather than by Lambda,
# because one Lambda can answer several routes (options answers all four
# OPTIONS routes).
locals {
  routes = {
    "GET /products"          = { path = aws_api_gateway_resource.products.id, method = "GET", function = "query_products" }
    "POST /products"         = { path = aws_api_gateway_resource.products.id, method = "POST", function = "insert_product" }
    "OPTIONS /products"      = { path = aws_api_gateway_resource.products.id, method = "OPTIONS", function = "options" }
    "GET /products/{id}"     = { path = aws_api_gateway_resource.product_id.id, method = "GET", function = "get_product" }
    "PUT /products/{id}"     = { path = aws_api_gateway_resource.product_id.id, method = "PUT", function = "update_product" }
    "OPTIONS /products/{id}" = { path = aws_api_gateway_resource.product_id.id, method = "OPTIONS", function = "options" }

    "POST /products/{id}/upload-url"    = { path = aws_api_gateway_resource.upload_url.id, method = "POST", function = "upload_url" }
    "OPTIONS /products/{id}/upload-url" = { path = aws_api_gateway_resource.upload_url.id, method = "OPTIONS", function = "options" }

    "GET /products/{id}/image-url"     = { path = aws_api_gateway_resource.image_url.id, method = "GET", function = "image_url" }
    "OPTIONS /products/{id}/image-url" = { path = aws_api_gateway_resource.image_url.id, method = "OPTIONS", function = "options" }
  }
}

# 1. Method - attaches an HTTP verb to a path. A path with no method rejects
#    everything.
resource "aws_api_gateway_method" "routes" {
  for_each = local.routes

  rest_api_id   = aws_api_gateway_rest_api.api.id
  resource_id   = each.value.path
  http_method   = each.value.method
  authorization = "NONE"
}

# 2. Integration - sends the method's requests to a Lambda.
resource "aws_api_gateway_integration" "routes" {
  for_each = local.routes

  rest_api_id = aws_api_gateway_rest_api.api.id
  resource_id = each.value.path
  http_method = each.value.method

  # AWS_PROXY passes the whole request to the function as an
  # events.APIGatewayProxyRequest, and expects an APIGatewayProxyResponse back.
  type = "AWS_PROXY"
  uri  = aws_lambda_function.functions[each.value.function].invoke_arn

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
# Without this permission, the Lambda never runs and the caller gets a 500 with no logs.
# One permission per Lambda, not per route: /*/* covers every route in this API.



resource "aws_lambda_permission" "api_gateway" {
  # Only the Lambdas behind a route. process_image has none: S3 calls it, so
  # API Gateway gets no permission to.
  for_each = toset([for route in local.routes : route.function])

  statement_id  = "AllowExecutionFromAPIGateway"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.functions[each.key].function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_api_gateway_rest_api.api.execution_arn}/*/*"
}

# --- Deployment and stage -------------------------------------------------------------------------

# The "Deploy API" button from the console: everything above is a draft until
# it's deployed. Terraform only redeploys when an argument changes, so triggers
# holds a fingerprint of every route - change a route, and the fingerprint
# changes, which makes Terraform deploy again.
resource "aws_api_gateway_deployment" "api" {
  rest_api_id = aws_api_gateway_rest_api.api.id

  triggers = {
    redeployment = sha1(jsonencode([
      aws_api_gateway_method.routes,
      aws_api_gateway_integration.routes,
    ]))
  }

  lifecycle {
    create_before_destroy = true
  }
}

# The stage is what gets a URL, ending in /dev.
resource "aws_api_gateway_stage" "stage" {
  deployment_id = aws_api_gateway_deployment.api.id
  rest_api_id   = aws_api_gateway_rest_api.api.id
  stage_name    = var.stage
}
