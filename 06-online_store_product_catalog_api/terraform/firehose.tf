# Step 1. Create a CloudWatch log group to hold this Firehose stream's delivery logs.
# Firehose needs the log group and stream before enabling error logging.
resource "aws_cloudwatch_log_group" "product_views" {
  name              = "/aws/kinesisfirehose/${local.name}-product-views"
  retention_in_days = 7
}

# Step 2. Create the log stream where Firehose writes delivery errors.
resource "aws_cloudwatch_log_stream" "product_views_delivery" {
  name           = "DestinationDelivery"
  log_group_name = aws_cloudwatch_log_group.product_views.name
}

locals {
  # Use the latest deployed code for the dev stream and its IAM policy.
  transform_views_processor_arn = "${aws_lambda_function.transform_views.arn}:$LATEST"
}

# Step 3. Create the Firehose stream that collects product views and delivers them to S3.
# The AWS provider uses Direct PUT by default.
resource "aws_kinesis_firehose_delivery_stream" "product_views" {
  name        = "${local.name}-product-views"
  destination = "extended_s3"

  server_side_encryption {
    enabled  = true
    key_type = "AWS_OWNED_CMK"
  }

  # Choose the S3 bucket and set how Firehose writes files.
  extended_s3_configuration {
    role_arn   = aws_iam_role.firehose_delivery.arn
    bucket_arn = aws_s3_bucket.activity.arn
    prefix     = "product-views/"

    # Firehose fills in the error type, for example processing-failed.
    error_output_prefix = "errors/!{firehose:error-output-type}/"

    # Buffer the records Lambda accepts before writing a file to S3.
    buffering_size     = 1
    buffering_interval = 60

    compression_format = "GZIP"

    # Send each batch to the transform Lambda before S3 delivery.
    # Firehose uses the default transformation buffer hints of 1 MB and 60 seconds.
    processing_configuration {
      enabled = true

      processors {
        type = "Lambda"

        parameters {
          parameter_name  = "LambdaArn"
          parameter_value = local.transform_views_processor_arn
        }
      }
    }

    cloudwatch_logging_options {
      enabled         = true
      log_group_name  = aws_cloudwatch_log_group.product_views.name
      log_stream_name = aws_cloudwatch_log_stream.product_views_delivery.name
    }
  }

  # Firehose needs the policy attached before it can use the role.
  depends_on = [aws_iam_role_policy_attachment.firehose_delivery]
}
