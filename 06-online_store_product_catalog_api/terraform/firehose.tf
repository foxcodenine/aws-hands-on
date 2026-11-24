# Firehose needs the log group and stream before enabling error logging.
resource "aws_cloudwatch_log_group" "product_views" {
  name              = "/aws/kinesisfirehose/${local.name}-product-views"
  retention_in_days = 7
}

resource "aws_cloudwatch_log_stream" "product_views_delivery" {
  name           = "DestinationDelivery"
  log_group_name = aws_cloudwatch_log_group.product_views.name
}
