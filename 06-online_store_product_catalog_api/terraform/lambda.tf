# Terraform zips the Go binaries but does not compile them.
# Before deploying, run this from the repository root:
#
#   cd 06-online_store_product_catalog_api/golang && ./build.sh

# --- Lambda functions -----------------------------------------------------------------------------

locals {
  # Each entry matches a folder in golang/cmd/.
  # Each entry gets a ZIP and a Lambda with shared settings.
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

  # Assign roles from iam.tf to the functions listed here.
  # The lookup below gives unlisted functions the read role (aws_iam_role.lambda).
  roles = {
    insert_product = aws_iam_role.lambda_writer.arn
    update_product = aws_iam_role.lambda_writer.arn
    upload_url     = aws_iam_role.upload_url.arn
    image_url      = aws_iam_role.image_url.arn
    process_image  = aws_iam_role.process_image.arn
  }
}

# Package each Lambda's compiled bootstrap binary into its own ZIP file.
data "archive_file" "functions" {
  # Add transform_views to the list of functions to package.
  # Convert the function list to a set so for_each can use it.
  for_each = toset(concat(local.functions, ["transform_views"]))

  type = "zip"

  # path.module is this terraform/ folder; each.key is the function name.
  source_file = "${path.module}/../golang/build/${each.key}/bootstrap"

  # Write the ZIP beside the function folders, e.g. golang/build/get_product.zip.
  output_path = "${path.module}/../golang/build/${each.key}.zip"
}

resource "aws_lambda_function" "functions" {
  # Create one AWS Lambda for each name in local.functions.
  for_each = toset(local.functions)

  # Name shown in AWS: shared prefix plus this function's name.
  # Example: aws-hands-on-06-dev-get_product.
  function_name = "${local.name}-${each.key}"

  # Find this function's role in local.roles using its name (each.key).
  # If no entry exists, use aws_iam_role.lambda, the read role from iam.tf.
  role = lookup(local.roles, each.key, aws_iam_role.lambda.arn)

  # Allow up to 10 seconds per invocation, including AWS calls and SDK retries.
  # Lambda stops the invocation if it has not finished by then.
  timeout = 10

  # Run our compiled Go program on Amazon Linux 2023.
  # Lambda starts the bootstrap executable packaged in the ZIP.
  runtime = "provided.al2023"
  handler = "bootstrap"

  # Upload this function's ZIP, created by archive_file above.
  filename = data.archive_file.functions[each.key].output_path

  # Track changes to the ZIP's contents using its hash (a fingerprint).
  # When the hash changes, Terraform uploads the new ZIP on apply.
  source_code_hash = data.archive_file.functions[each.key].output_base64sha256

  # Set the values our Go code reads with os.Getenv.
  # These values identify resources; IAM roles grant access.
  environment {
    variables = merge(
      {
        PRODUCTS_TABLE        = aws_dynamodb_table.products.name
        PRODUCT_IMAGES_BUCKET = aws_s3_bucket.product_images.bucket

        # Valkey server address, for example cache.example.com:6379.
        # An empty address sends product reads directly to DynamoDB.
        CACHE_ENDPOINT = local.cache_endpoint

        # Parameter Store prefix, for example /hands-on/06/dev.
        # The code appends /cache/enabled or /cache/product-ttl-seconds to find each setting.
        CONFIG_PATH = local.config_path
      },
      each.key == "get_product" ? {
        # Name of the Firehose stream that get_product uses to send view events.
        # A view event records a successful GET /products/{id} request.
        ACTIVITY_STREAM = aws_kinesis_firehose_delivery_stream.product_views.name
      } : {},
    )
  }

  # Connect each Lambda to our VPC to reach the Valkey cache.
  # DynamoDB is reached through the VPC endpoint, without internet access.
  vpc_config {
    # Use both private subnets from vpc.tf.
    subnet_ids = [for subnet in aws_subnet.private : subnet.id]

    # Apply the Lambda security group's network rules from vpc.tf.
    security_group_ids = [aws_security_group.lambdas.id]
  }

  # Attach the VPC policy from iam.tf before creating the Lambdas.
  # Lambda needs it to create and manage network interfaces (ENIs).
  # On destroy, delete the Lambdas before detaching this policy.
  depends_on = [
    aws_iam_role_policy_attachment.vpc_access,
    aws_iam_role_policy_attachment.settings_read,
  ]
}

# --- Product view transform ----------------------------------------------------------------------

# Firehose runs this function for each batch of product views.
resource "aws_lambda_function" "transform_views" {
  function_name = "${local.name}-transform_views"
  role          = aws_iam_role.transform_views.arn
  timeout       = 60

  runtime          = "provided.al2023"
  handler          = "bootstrap"
  filename         = data.archive_file.functions["transform_views"].output_path
  source_code_hash = data.archive_file.functions["transform_views"].output_base64sha256

  # The handler uses this table name to read products directly from DynamoDB.
  environment {
    variables = {
      PRODUCTS_TABLE = aws_dynamodb_table.products.name
    }
  }

  # Attach both policies before the function can receive its first batch.
  depends_on = [
    aws_iam_role_policy_attachment.transform_views_basic_execution,
    aws_iam_role_policy_attachment.transform_views_get_product,
  ]
}

# --- Photo queue trigger -------------------------------------------------------------------------

# Lambda polls this queue and passes each received batch to process_image.
resource "aws_lambda_event_source_mapping" "image_uploads" {
  event_source_arn = aws_sqs_queue.image_uploads.arn
  function_name    = aws_lambda_function.functions["process_image"].arn

  # Receive up to ten messages without waiting to collect a larger batch.
  batch_size                         = 10
  maximum_batching_window_in_seconds = 0

  # Retry only the message IDs returned in the handler's failure list.
  function_response_types = ["ReportBatchItemFailures"]

  # Give the role queue access before Lambda starts polling.
  depends_on = [aws_iam_role_policy_attachment.process_image_queue]
}
