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

# AWS's own policy for writing CloudWatch logs - all the Lambdas need for now.
# DynamoDB permissions get added in the lesson that brings DynamoDB in.
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}
