# - Import S3 buckets-----------------------------------------------------------

# terraform plan -generate-config-out=generated-s3_bucket.tf

# import {
#   to = aws_s3_bucket.source-resized
#   id = "aws-hands-on-725211237961-source-resized"
# }

# import {
#   to = aws_s3_bucket.source
#   id = "aws-hands-on-725211237961-source"
# }

# - Zip Compiled Lambda --------------------------------------------------------

data "archive_file" "s3_trigger" {
  type        = "zip"
  source_file = "${path.module}/bootstrap"
  output_path = "${path.module}/bootstrap.zip"
}

# - Policy ---------------------------------------------------------------------

resource "aws_iam_policy" "s3_trigger" {
  name        = "${var.prefix}-${var.lesson}-policy"
  path        = "/"
  description = "Allows the 02b thumbnail Lambda to write CloudWatch logs, read uploads from the source bucket, and write resized copies to the -resized bucket."


  policy = jsonencode(
    {
      "Version" : "2012-10-17",
      "Statement" : [
        {
          "Effect" : "Allow",
          "Action" : [
            "logs:PutLogEvents",
            "logs:CreateLogGroup",
            "logs:CreateLogStream"
          ],
          "Resource" : "arn:aws:logs:*:*:*"
        },
        {
          "Effect" : "Allow",
          "Action" : [
            "s3:GetObject"
          ],
          "Resource" : "arn:aws:s3:::${aws_s3_bucket.source.bucket}/*"
        },
        {
          "Effect" : "Allow",
          "Action" : [
            "s3:PutObject"
          ],
          "Resource" : "arn:aws:s3:::${aws_s3_bucket.source-resized.bucket}/*"
        }
      ]
    }
  )
}

# - Role -----------------------------------------------------------------------


resource "aws_iam_role" "s3_trigger" {
  name = "${var.prefix}-${var.lesson}-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Sid    = ""
        Principal = {
          Service = "lambda.amazonaws.com"
        }
      },
    ]
  })
}

# - Attach ---------------------------------------------------------------------

resource "aws_iam_role_policy_attachment" "s3_trigger" {

  role       = aws_iam_role.s3_trigger.name
  policy_arn = aws_iam_policy.s3_trigger.arn
}

# - Create the lambda function -------------------------------------------------

resource "aws_lambda_function" "s3_trigger" {
  function_name = "${var.prefix}-${var.lesson}-function"
  role          = aws_iam_role.s3_trigger.arn
  handler       = "bootstrap"
  runtime       = "provided.al2023"

  # AWS's default is 3s — too tight for download + resize + upload on a cold
  # start. The first invocation timed out; S3's async retry (~1 min later,
  # runtime already warm) was what actually produced the resized file.
  timeout = 15

  filename = data.archive_file.s3_trigger.output_path

  # Tells Terraform to redeploy the function whenever the zipped code actually changes.
  source_code_hash = data.archive_file.s3_trigger.output_base64sha256
}

# - Trigger --------------------------------------------------------------------

# Resource-based permission, on the Lambda side: lets the S3 SERVICE invoke this
# function. Separate from the IAM role above, which controls what the function
# is allowed to do once running, not who is allowed to call it.
resource "aws_lambda_permission" "allow_s3" {
  # label for this grant, so other grants on this function can be added/removed independently
  statement_id = "AllowExecutionFromS3"

  # the permission being granted: the right to invoke
  action = "lambda:InvokeFunction"

  # which function this grant applies to
  function_name = aws_lambda_function.s3_trigger.function_name

  # who the grant is for — the S3 service itself, not a user or role
  principal = "s3.amazonaws.com"

  # scopes the grant to this bucket only, not "any S3 bucket, anywhere"
  source_arn = aws_s3_bucket.source.arn
}

# The actual trigger: tells the source bucket to call the Lambda on new uploads.
resource "aws_s3_bucket_notification" "s3_trigger" {
  bucket = aws_s3_bucket.source.id

  lambda_function {
    lambda_function_arn = aws_lambda_function.s3_trigger.arn
    events              = ["s3:ObjectCreated:*"]
  }

  # Ensures the permission above exists first — otherwise S3 rejects the
  # notification config for lacking invoke permission.
  depends_on = [aws_lambda_permission.allow_s3]
}