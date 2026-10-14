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
    "upload_url",
    "image_url",
    "process_image",
  ]

  # Which role each Lambda runs as (iam.tf). The ones that write to the table get
  # the write role, upload_url, image_url and process_image get their own, and
  # any Lambda not listed here gets the read role.
  roles = {
    insert_product = aws_iam_role.lambda_writer.arn
    update_product = aws_iam_role.lambda_writer.arn
    upload_url     = aws_iam_role.upload_url.arn
    image_url      = aws_iam_role.image_url.arn
    process_image  = aws_iam_role.process_image.arn
  }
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

  # Which role (from iam.tf) this function runs as: what it's allowed to do while running.
  #
  # lookup(list, name, fallback): find the name in the list; if it isn't there,
  # use the fallback.
  role = lookup(local.roles, each.key, aws_iam_role.lambda.arn)

  # Lambda's default is 3 seconds; the SDK's retries need more room. Stays under
  # API Gateway's 29-second limit.
  timeout = 10

  # custom runtime for compiled Go: Lambda runs the file called "bootstrap"
  runtime = "provided.al2023"
  handler = "bootstrap"

  filename = data.archive_file.functions[each.key].output_path

  # redeploys the function whenever the zipped code actually changes
  source_code_hash = data.archive_file.functions[each.key].output_base64sha256

  # How main.go learns which table, bucket and cache to use, instead of
  # hardcoding them. Set on every function for simplicity; a function that
  # doesn't need one ignores it. Knowing a bucket's name gives no access to it -
  # the role does.
  environment {
    variables = {
      PRODUCTS_TABLE        = aws_dynamodb_table.products.name
      PRODUCT_IMAGES_BUCKET = aws_s3_bucket.product_images.bucket

      # Switches the cache on: with an address, repository.NewStore puts the
      # cache in front of DynamoDB (elasticache.tf).
      CACHE_ENDPOINT = local.cache_endpoint
    }
  }

  # Inside the VPC, next to the cache: a door (a network interface, or ENI) in
  # each private subnet, behind the Lambdas' security group (vpc.tf). From
  # inside, they reach only the cache and DynamoDB (through its endpoint) -
  # nothing else needed. options doesn't need it, but every Lambda shares this
  # block, and inside it does no harm.
  vpc_config {
    subnet_ids         = [for subnet in aws_subnet.private : subnet.id]
    security_group_ids = [aws_security_group.lambdas.id]
  }

  # Lambda checks the role may make ENIs when the function is created or
  # changed, so the permission (iam.tf) has to be attached first. On destroy,
  # the same line removes the Lambdas before the permission.
  depends_on = [aws_iam_role_policy_attachment.vpc_access]
}
