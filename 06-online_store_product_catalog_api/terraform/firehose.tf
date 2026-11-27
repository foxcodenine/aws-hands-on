# Firehose needs the log group and stream before enabling error logging.
resource "aws_cloudwatch_log_group" "product_views" {
  name              = "/aws/kinesisfirehose/${local.name}-product-views"
  retention_in_days = 7
}

resource "aws_cloudwatch_log_stream" "product_views_delivery" {
  name           = "DestinationDelivery"
  log_group_name = aws_cloudwatch_log_group.product_views.name
}

# The AWS provider uses Direct PUT by default.
resource "aws_kinesis_firehose_delivery_stream" "product_views" {
  name        = "${local.name}-product-views"
  destination = "extended_s3"

  server_side_encryption {
    enabled  = true
    key_type = "AWS_OWNED_CMK"
  }

  extended_s3_configuration {
    role_arn           = aws_iam_role.firehose_delivery.arn
    bucket_arn         = aws_s3_bucket.activity.arn
    prefix             = "product-views/"
    buffering_size     = 1
    buffering_interval = 60
    compression_format = "GZIP"

    cloudwatch_logging_options {
      enabled         = true
      log_group_name  = aws_cloudwatch_log_group.product_views.name
      log_stream_name = aws_cloudwatch_log_stream.product_views_delivery.name
    }
  }

  # Firehose needs the policy attached before it can use the role.
  depends_on = [aws_iam_role_policy_attachment.firehose_delivery]
}
