# Six execution roles control what the Lambdas can do in AWS:
#
#   read role      get_product, query_products, options   read the table
#   write role     insert_product, update_product         read and write the table
#   upload role    upload_url                             read the table, sign photo uploads
#   download role  image_url                              read the table, sign photo downloads
#   trigger role   process_image                          save a photo on its product
#   transform role transform_views                        read a product by ID
#
# lambda.tf assigns execution roles to Lambda functions.
# Each Lambda role can write to CloudWatch Logs.
# Functions that run in the VPC need extra permissions to connect to it.
# EventBridge Pipes and Firehose have their own roles near the end of this file.

# --- Shared trust policy --------------------------------------------------------------------------

# Allow the Lambda service to use these roles when running our functions.
# This controls who can use a role; the permission policies below control what it can do.
locals {
  lambda_trust_policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Principal" : {
          "Service" : "lambda.amazonaws.com"
        },
        "Action" : "sts:AssumeRole"
      }
    ]
  })
}

# --- Permission policies --------------------------------------------------------------------------

# Reading the products table: the three read calls ProductRepository makes.
resource "aws_iam_policy" "products_read" {
  name = "${local.name}-products-read"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : [
          "dynamodb:GetItem",
          "dynamodb:Query",
          "dynamodb:Scan"
        ],

        "Resource" : [
          # Allow reading products from the table.
          aws_dynamodb_table.products.arn,

          # Allow reading the table's indexes; * means all indexes.
          # Category searches read from category-index.
          "${aws_dynamodb_table.products.arn}/index/*"
        ]
      }
    ]
  })
}

# Allow InsertProduct and UpdateProduct to write to the products table.
resource "aws_iam_policy" "products_write" {
  name = "${local.name}-products-write"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : [
          "dynamodb:PutItem",
          "dynamodb:UpdateItem"
        ],

        # Write to the table; DynamoDB updates its indexes automatically.
        "Resource" : aws_dynamodb_table.products.arn
      }
    ]
  })
}

# The client uploads the photo using a URL signed by upload_url.
# S3 checks that upload using the Lambda role's permissions.
resource "aws_iam_policy" "photos_upload" {
  name = "${local.name}-photos-upload"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : "s3:PutObject",

        # Only allow uploads under products/ in the product-images bucket.
        "Resource" : "${aws_s3_bucket.product_images.arn}/products/*"
      }
    ]
  })
}

# The client downloads the photo using a URL signed by image_url.
# S3 checks that download using the Lambda role's permissions.
resource "aws_iam_policy" "photos_download" {
  name = "${local.name}-photos-download"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : "s3:GetObject",

        # Only allow downloads under products/ in the product-images bucket.
        "Resource" : "${aws_s3_bucket.product_images.arn}/products/*"
      }
    ]
  })
}

# Allow process_image to save photo details on a product through SetImage.
# The S3 event provides these details, so no S3 read permission is needed.
resource "aws_iam_policy" "products_set_image" {
  name = "${local.name}-products-set-image"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : "dynamodb:UpdateItem",
        "Resource" : aws_dynamodb_table.products.arn
      }
    ]
  })
}

# Allow the process-image role to receive and remove messages from this queue.
resource "aws_iam_policy" "image_uploads_consume" {
  name = "${local.name}-image-uploads-consume"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : [
          "sqs:ReceiveMessage",
          "sqs:DeleteMessage",
          "sqs:GetQueueAttributes"
        ],
        "Resource" : aws_sqs_queue.image_uploads.arn
      }
    ]
  })
}

# Read only the two cache settings used by product reads.
resource "aws_iam_policy" "settings_read" {
  name = "${local.name}-settings-read"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : "ssm:GetParameters",
        "Resource" : [
          aws_ssm_parameter.cache_enabled.arn,
          aws_ssm_parameter.product_ttl_seconds.arn
        ]
      }
    ]
  })
}

# Attach the policy above to the read, upload and download roles defined below.
# Terraform follows references, so those roles can be defined later in this file.
# Writers do not fetch settings, so their roles do not need this policy.
resource "aws_iam_role_policy_attachment" "settings_read" {
  for_each = {
    read     = aws_iam_role.lambda.name
    upload   = aws_iam_role.upload_url.name
    download = aws_iam_role.image_url.name
  }

  role       = each.value
  policy_arn = aws_iam_policy.settings_read.arn
}

# --- Read role ------------------------------------------------------------------------------------

# get_product, query_products and options run as this role.
resource "aws_iam_role" "lambda" {
  name = "${local.name}-lambda-role"

  # Trust policy: allow Lambda to use this role.
  # Access to logs and DynamoDB comes from the policy attachments below.
  assume_role_policy = local.lambda_trust_policy
}

# Attach AWS's logging policy so this role can write CloudWatch logs.
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Attach products_read so this role can read the table and its indexes.
resource "aws_iam_role_policy_attachment" "products_read" {
  role       = aws_iam_role.lambda.name
  policy_arn = aws_iam_policy.products_read.arn
}

# Allow get_product to send view events to the product-views stream.
resource "aws_iam_policy" "product_views_write" {
  name = "${local.name}-product-views-write"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "firehose:PutRecord"
      Resource = aws_kinesis_firehose_delivery_stream.product_views.arn

      # Limit this permission to get_product because other functions share the role.
      Condition = {
        ArnEquals = {
          "lambda:SourceFunctionArn" = aws_lambda_function.functions["get_product"].arn
        }
      }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "product_views_write" {
  role       = aws_iam_role.lambda.name
  policy_arn = aws_iam_policy.product_views_write.arn
}

# --- Write role -----------------------------------------------------------------------------------

# insert_product and update_product run as this role.
resource "aws_iam_role" "lambda_writer" {
  name               = "${local.name}-lambda-writer-role"
  assume_role_policy = local.lambda_trust_policy
}

# Attach AWS's logging policy so this role can write CloudWatch logs.
resource "aws_iam_role_policy_attachment" "writer_basic_execution" {
  role       = aws_iam_role.lambda_writer.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# UpdateProduct reads the product if its update condition fails,
# to check whether the product is missing or its version has changed.
resource "aws_iam_role_policy_attachment" "writer_products_read" {
  role       = aws_iam_role.lambda_writer.name
  policy_arn = aws_iam_policy.products_read.arn
}

# Attach products_write so this role can create and update products.
resource "aws_iam_role_policy_attachment" "writer_products_write" {
  role       = aws_iam_role.lambda_writer.name
  policy_arn = aws_iam_policy.products_write.arn
}

# --- Upload role ----------------------------------------------------------------------------------

# upload_url runs as this role to create photo-upload links.
resource "aws_iam_role" "upload_url" {
  name               = "${local.name}-upload-url-role"
  assume_role_policy = local.lambda_trust_policy
}

# Attach AWS's logging policy so this role can write CloudWatch logs.
resource "aws_iam_role_policy_attachment" "upload_url_basic_execution" {
  role       = aws_iam_role.upload_url.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Allow upload_url to check that the product exists before signing a link.
resource "aws_iam_role_policy_attachment" "upload_url_products_read" {
  role       = aws_iam_role.upload_url.name
  policy_arn = aws_iam_policy.products_read.arn
}

# Attach photos_upload so the client can upload using the signed link.
resource "aws_iam_role_policy_attachment" "upload_url_photos_upload" {
  role       = aws_iam_role.upload_url.name
  policy_arn = aws_iam_policy.photos_upload.arn
}

# --- Download role --------------------------------------------------------------------------------

# image_url runs as this role to create photo-download links.
resource "aws_iam_role" "image_url" {
  name               = "${local.name}-image-url-role"
  assume_role_policy = local.lambda_trust_policy
}

# Attach AWS's logging policy so this role can write CloudWatch logs.
resource "aws_iam_role_policy_attachment" "image_url_basic_execution" {
  role       = aws_iam_role.image_url.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Allow image_url to read the product and its saved photo key.
resource "aws_iam_role_policy_attachment" "image_url_products_read" {
  role       = aws_iam_role.image_url.name
  policy_arn = aws_iam_policy.products_read.arn
}

# Attach photos_download so the client can download using the signed link.
resource "aws_iam_role_policy_attachment" "image_url_photos_download" {
  role       = aws_iam_role.image_url.name
  policy_arn = aws_iam_policy.photos_download.arn
}

# --- Photo trigger role ---------------------------------------------------------------------------

# process_image runs as this role to save photo details after an S3 upload.
resource "aws_iam_role" "process_image" {
  name               = "${local.name}-process-image-role"
  assume_role_policy = local.lambda_trust_policy
}

# Attach AWS's logging policy so this role can write CloudWatch logs.
resource "aws_iam_role_policy_attachment" "process_image_basic_execution" {
  role       = aws_iam_role.process_image.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Attach products_set_image so this role can save photo details in DynamoDB.
resource "aws_iam_role_policy_attachment" "process_image_set_image" {
  role       = aws_iam_role.process_image.name
  policy_arn = aws_iam_policy.products_set_image.arn
}

# Attach image_uploads_consume so this role can read and remove messages from the queue.
resource "aws_iam_role_policy_attachment" "process_image_queue" {
  role       = aws_iam_role.process_image.name
  policy_arn = aws_iam_policy.image_uploads_consume.arn
}

# --- Product view transform role ------------------------------------------------------------------

# Step 1. Create the role that transform_views will run with.
# The shared trust policy lets the Lambda service use this role.
resource "aws_iam_role" "transform_views" {
  name               = "${local.name}-transform-views-role"
  assume_role_policy = local.lambda_trust_policy
}

# Step 2. Attach AWS's existing logging policy so the function can write to CloudWatch Logs.
resource "aws_iam_role_policy_attachment" "transform_views_basic_execution" {
  role       = aws_iam_role.transform_views.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Step 3. Allow the function to read one item by ID from the products table.
# It uses that item to add the product name and category to the view.
resource "aws_iam_policy" "transform_views_get_product" {
  name = "${local.name}-transform-views-get-product"

  # jsonencode converts the Terraform object to the JSON IAM expects.
  policy = jsonencode({
    # This date is the IAM policy language version.
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "dynamodb:GetItem"
      Resource = aws_dynamodb_table.products.arn
    }]
  })
}

# Step 4. Attach the DynamoDB policy above so the role gets that permission.
resource "aws_iam_role_policy_attachment" "transform_views_get_product" {
  role       = aws_iam_role.transform_views.name
  policy_arn = aws_iam_policy.transform_views_get_product.arn
}

# --- VPC permissions for Lambda roles -------------------------------------------------------------

# Lambda uses network interfaces (ENIs) to connect our functions to the VPC.
# Attach the policy that allows it to create and manage them to all five roles.
resource "aws_iam_role_policy_attachment" "vpc_access" {
  # One map entry creates one policy attachment.
  for_each = {
    read     = aws_iam_role.lambda.name
    write    = aws_iam_role.lambda_writer.name
    upload   = aws_iam_role.upload_url.name
    download = aws_iam_role.image_url.name
    trigger  = aws_iam_role.process_image.name
  }

  role = each.value

  # AWS-managed policy for managing network interfaces and writing CloudWatch logs.
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
}

# --- Catalog Pipe role ---------------------------------------------------------------------------

# Create a role that EventBridge Pipes can use to forward product changes.
resource "aws_iam_role" "catalog_pipe" {
  name = "${local.name}-catalog-pipe-role"

  # Trust policy: allow EventBridge Pipes in my AWS account to use this role.
  assume_role_policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [{
      "Effect" : "Allow",
      "Principal" : {
        "Service" : "pipes.amazonaws.com"
      },
      "Action" : "sts:AssumeRole",
      "Condition" : {
        "StringEquals" : {
          "aws:SourceAccount" : data.aws_caller_identity.current.account_id
        }
      }
    }]
  })
}

# Allow the Pipe to read product changes, publish them and save failed records.
resource "aws_iam_policy" "catalog_pipe" {
  name = "${local.name}-catalog-pipe"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        # Allow the Pipe to find and read product changes in the products table’s stream.
        "Effect" : "Allow",
        "Action" : [
          # Read stream details, including its sections (called shards).
          "dynamodb:DescribeStream",
          # Read a batch of change records.
          "dynamodb:GetRecords",
          # Get a starting position for reading records in a shard.
          "dynamodb:GetShardIterator"
        ],
        # Limit these permissions to the Products table's stream.
        "Resource" : aws_dynamodb_table.products.stream_arn
      },
      {
        # Allow the Pipe to list the available DynamoDB streams.
        "Effect" : "Allow",
        "Action" : "dynamodb:ListStreams",
        # AWS requires * for listing; reading records is restricted above.
        "Resource" : "*"
      },
      {
        # Allow the Pipe to send product change events to EventBridge (catalog bus).
        "Effect" : "Allow",
        "Action" : "events:PutEvents",
        # Use only our catalog event bus.
        "Resource" : aws_cloudwatch_event_bus.catalog.arn
      },
      {
        # Allow the Pipe to send failed records to its DLQ.
        "Effect" : "Allow",
        "Action" : "sqs:SendMessage",
        # Use only the DLQ created for this Pipe.
        "Resource" : aws_sqs_queue.catalog_pipe_dlq.arn
      }
    ]
  })
}

# Attach these permissions to the Pipe's role.
resource "aws_iam_role_policy_attachment" "catalog_pipe" {
  role       = aws_iam_role.catalog_pipe.name
  policy_arn = aws_iam_policy.catalog_pipe.arn
}

# --- Firehose delivery role -----------------------------------------------------------------------

# Step 1. Create the role that Firehose assumes to deliver product views.
# The trust policy limits Firehose to acting for this AWS account.
resource "aws_iam_role" "firehose_delivery" {
  name = "${local.name}-firehose-delivery-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "firehose.amazonaws.com" }
      Action    = "sts:AssumeRole"
      Condition = {
        StringEquals = {
          "sts:ExternalId" = data.aws_caller_identity.current.account_id
        }
      }
    }]
  })
}

# Step 2. Let Firehose call the transform Lambda, deliver records to S3, and log errors.
resource "aws_iam_policy" "firehose_delivery" {
  name = "${local.name}-firehose-delivery"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "s3:GetBucketLocation",
          "s3:ListBucket",
          "s3:ListBucketMultipartUploads",
        ]
        Resource = aws_s3_bucket.activity.arn
      },
      {
        Effect = "Allow"
        Action = [
          "s3:AbortMultipartUpload",
          "s3:GetObject",
          "s3:PutObject",
        ]
        Resource = "${aws_s3_bucket.activity.arn}/*"
      },
      {
        Effect   = "Allow"
        Action   = "logs:PutLogEvents"
        Resource = aws_cloudwatch_log_stream.product_views_delivery.arn
      },
      {
        Effect = "Allow"
        Action = [
          "lambda:InvokeFunction",
          "lambda:GetFunctionConfiguration",
        ]
        Resource = local.transform_views_processor_arn
      },
    ]
  })
}

# Step 3. Attach the delivery policy to the Firehose role.
resource "aws_iam_role_policy_attachment" "firehose_delivery" {
  role       = aws_iam_role.firehose_delivery.name
  policy_arn = aws_iam_policy.firehose_delivery.arn
}
