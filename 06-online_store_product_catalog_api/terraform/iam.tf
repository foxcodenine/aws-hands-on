# Each Lambda gets only the permissions it needs, so a mistake in one can't
# do damage somewhere else. Five roles:
#
#   read role      get_product, query_products, options   read the table
#   write role     insert_product, update_product         read and write the table
#   upload role    upload_url                             read the table, sign photo uploads
#   download role  image_url                              read the table, sign photo downloads
#   trigger role   process_image                          save a photo on its product
#
# The first two are the course's grant_read_data and grant_read_write_data.
# Which Lambda gets which role is set in lambda.tf (local.roles). All five may
# also make network interfaces (ENIs) in the VPC (at the bottom of this file).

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

# Downloading a photo: s3:GetObject under products/ only. The same rule as for
# uploads: image_url never downloads anything itself, but the link it signs
# can't do more than image_url's role allows.
resource "aws_iam_policy" "photos_download" {
  name = "${local.name}-photos-download"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Action" : "s3:GetObject",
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

# --- Download role --------------------------------------------------------------------------------

# image_url runs as this role: it reads the table (does the product have a
# photo?) and signs download links for the photos bucket.
resource "aws_iam_role" "image_url" {
  name               = "${local.name}-image-url-role"
  assume_role_policy = local.lambda_trust_policy
}

# CloudWatch logs, the same as the other roles.
resource "aws_iam_role_policy_attachment" "image_url_basic_execution" {
  role       = aws_iam_role.image_url.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Lets the download role read the products table.
resource "aws_iam_role_policy_attachment" "image_url_products_read" {
  role       = aws_iam_role.image_url.name
  policy_arn = aws_iam_policy.products_read.arn
}

# Lets the download role sign links that S3 will accept.
resource "aws_iam_role_policy_attachment" "image_url_photos_download" {
  role       = aws_iam_role.image_url.name
  policy_arn = aws_iam_policy.photos_download.arn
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

# --- Network access, for every role ---------------------------------------------------------------

# The Lambdas run inside the VPC (vpc_config in lambda.tf), through doors in my
# subnets called Elastic Network Interfaces (ENIs). Lambda makes those doors
# using each Lambda's own role, so every role gets this permission - one
# attachment per role.
resource "aws_iam_role_policy_attachment" "vpc_access" {
  for_each = {
    read     = aws_iam_role.lambda.name
    write    = aws_iam_role.lambda_writer.name
    upload   = aws_iam_role.upload_url.name
    download = aws_iam_role.image_url.name
    trigger  = aws_iam_role.process_image.name
  }

  role = each.value

  # A ready-made policy, written and kept up to date by AWS. It lets Lambda
  # itself (not my Go code):
  #   - write logs
  #   - create, look at and delete ENIs, and look at the subnets
  #   - give an ENI a private address, and take it back
  # On any resource ("*"), because an ENI has no name until it exists.
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
}
