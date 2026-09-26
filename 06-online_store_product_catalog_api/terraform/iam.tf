# Two roles, like the course's grant_read_data and grant_read_write_data: the
# Lambdas that only read get the read role, and only insert_product and
# update_product get the one that can write. Least privilege - a read Lambda
# can't change the table, even by mistake.

# The trust policy both roles share: only the Lambda service may use them.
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
