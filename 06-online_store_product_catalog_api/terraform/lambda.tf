# Terraform zips the binaries but never compiles them, so build first:
#
#   cd 06-online_store_product_catalog_api/golang && ./build.sh

# --- Lambda functions -----------------------------------------------------------------------------

locals {
  # One entry per folder in golang/cmd/. Adding a Lambda means adding a cmd/
  # folder and one line here.
  functions = [
    "get_product",
    "query_products",
    "options",
    "insert_product",
    "update_product",
  ]

  # The Lambdas that write to the table. They get the write role from iam.tf;
  # every other Lambda gets the read role.
  writers = [
    "insert_product",
    "update_product",
  ]
}

# for_each turns one block into one per function, keyed by name. Referring to a
# single one looks like: aws_lambda_function.functions["get_product"].
data "archive_file" "functions" {
  for_each = toset(local.functions)

  type        = "zip"
  source_file = "${path.module}/../golang/build/${each.key}/bootstrap"
  output_path = "${path.module}/../golang/build/${each.key}.zip"
}

resource "aws_lambda_function" "functions" {
  for_each = toset(local.functions)

  # e.g. aws-hands-on-06-dev-get_product
  function_name = "${local.name}-${each.key}"

  # The role from iam.tf - what the function is allowed to do while running.
  # If this function is in the writers list (insert_product, update_product),
  # it gets the write role; otherwise it gets the read role.
  role = contains(local.writers, each.key) ? aws_iam_role.lambda_writer.arn : aws_iam_role.lambda.arn

  # Lambda's default is 3 seconds; the SDK's retries need more room. Stays under
  # API Gateway's 29-second limit.
  timeout = 10

  # custom runtime for compiled Go: Lambda runs the file called "bootstrap"
  runtime = "provided.al2023"
  handler = "bootstrap"

  filename = data.archive_file.functions[each.key].output_path

  # redeploys the function whenever the zipped code actually changes
  source_code_hash = data.archive_file.functions[each.key].output_base64sha256

  # How main.go learns which table to use, instead of hardcoding it. Set on every
  # function for simplicity; options just ignores it.
  environment {
    variables = {
      # PRODUCTS_TABLE = aws_dynamodb_table.products.name
    }
  }
}
