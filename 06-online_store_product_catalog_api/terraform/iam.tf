# Each Lambda gets only the permissions it needs, so a mistake in one can't
# do damage somewhere else. Four roles:
#
#   read role      get_product, query_products, options   read the table
#   write role     insert_product, update_product         read and write the table
#   upload role    upload_url                             read the table, sign photo uploads
#   trigger role   process_image                          save a photo on its product
#
# The first two are the course's grant_read_data and grant_read_write_data.
# Which Lambda gets which role is set in lambda.tf (local.roles).

# The trust policy every role shares: only the Lambda service may use them.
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

# --- Policies -------------------------------------------------------------------------------------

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

        # Two ARNs: a query on the category-index GSI is permissioned on the
        # index, not the table. Without the /index/* entry, filtering by
        # category fails with AccessDenied even though the table is allowed.
        "Resource" : [
          aws_dynamodb_table.products.arn,
          "${aws_dynamodb_table.products.arn}/index/*"
        ]
      }
    ]
  })
}

# Writing to the products table: InsertProduct and UpdateProduct. Only the
# table itself - nothing writes through an index.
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
        "Resource" : aws_dynamodb_table.products.arn
      }
    ]
  })
}

# Uploading a photo: s3:PutObject under products/ only. upload_url never uploads
# anything itself, but a presigned link can never do more than whoever signed
# it - without this, S3 refuses the client's upload with 403 Access Denied.
resource "aws_iam_policy" "photos_upload" {
  name = "${local.name}-photos-upload"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : "s3:PutObject",
        "Resource" : "${aws_s3_bucket.product_images.arn}/products/*"
      }
    ]
  })
}

# Saving a photo on its product: SetImage's one UpdateItem, and nothing else - no
# reads, no new products, no S3 (the size and time come in the S3 event).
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

# --- Read role ------------------------------------------------------------------------------------

# get_product, query_products and options run as this role.
resource "aws_iam_role" "lambda" {
  name               = "${local.name}-lambda-role"
  assume_role_policy = local.lambda_trust_policy
}

# AWS's own policy for writing CloudWatch logs - every Lambda needs it.
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Lets the read role read the products table.
resource "aws_iam_role_policy_attachment" "products_read" {
  role       = aws_iam_role.lambda.name
  policy_arn = aws_iam_policy.products_read.arn
}

# --- Write role -----------------------------------------------------------------------------------

# insert_product and update_product run as this role. They read too - an update
# looks the product up when its condition fails - so it gets both policies.
resource "aws_iam_role" "lambda_writer" {
  name               = "${local.name}-lambda-writer-role"
  assume_role_policy = local.lambda_trust_policy
}

# CloudWatch logs, the same as the read role.
resource "aws_iam_role_policy_attachment" "writer_basic_execution" {
  role       = aws_iam_role.lambda_writer.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Lets the write role read the products table.
resource "aws_iam_role_policy_attachment" "writer_products_read" {
  role       = aws_iam_role.lambda_writer.name
  policy_arn = aws_iam_policy.products_read.arn
}

# Lets the write role write to the products table - the one thing the read
# role can't do.
resource "aws_iam_role_policy_attachment" "writer_products_write" {
  role       = aws_iam_role.lambda_writer.name
  policy_arn = aws_iam_policy.products_write.arn
}

# --- Upload role ----------------------------------------------------------------------------------

# upload_url runs as this role: it reads the table (is the product real?) and
# signs upload links for the photos bucket.
resource "aws_iam_role" "upload_url" {
  name               = "${local.name}-upload-url-role"
  assume_role_policy = local.lambda_trust_policy
}

# CloudWatch logs, the same as the other roles.
resource "aws_iam_role_policy_attachment" "upload_url_basic_execution" {
  role       = aws_iam_role.upload_url.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Lets the upload role read the products table.
resource "aws_iam_role_policy_attachment" "upload_url_products_read" {
  role       = aws_iam_role.upload_url.name
  policy_arn = aws_iam_policy.products_read.arn
}

# Lets the upload role sign links that S3 will accept.
resource "aws_iam_role_policy_attachment" "upload_url_photos_upload" {
  role       = aws_iam_role.upload_url.name
  policy_arn = aws_iam_policy.photos_upload.arn
}

# --- Photo trigger role ---------------------------------------------------------------------------

# process_image runs as this role: S3 calls it when a photo lands, and it saves
# the photo's details on the product.
resource "aws_iam_role" "process_image" {
  name               = "${local.name}-process-image-role"
  assume_role_policy = local.lambda_trust_policy
}

# CloudWatch logs, the same as the other roles.
resource "aws_iam_role_policy_attachment" "process_image_basic_execution" {
  role       = aws_iam_role.process_image.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Lets the photo trigger role save a photo on its product.
resource "aws_iam_role_policy_attachment" "process_image_set_image" {
  role       = aws_iam_role.process_image.name
  policy_arn = aws_iam_policy.products_set_image.arn
}
