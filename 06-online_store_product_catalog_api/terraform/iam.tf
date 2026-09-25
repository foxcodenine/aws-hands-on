# --- Execution role -------------------------------------------------------------------------------

# The role every Lambda in this project runs as. The trust policy says only the
# Lambda service may use it.
resource "aws_iam_role" "lambda" {
  name = "${local.name}-lambda-role"

  assume_role_policy = jsonencode({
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

# --- Permissions ----------------------------------------------------------------------------------

# AWS's own policy for writing CloudWatch logs - every Lambda needs it.
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Reading the products table: the three calls ProductRepository makes.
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

resource "aws_iam_role_policy_attachment" "products_read" {
  role       = aws_iam_role.lambda.name
  policy_arn = aws_iam_policy.products_read.arn
}
