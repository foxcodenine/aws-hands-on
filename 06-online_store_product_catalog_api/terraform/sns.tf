# Create a topic for product-change notifications.
resource "aws_sns_topic" "product_changes" {
  name = "${local.name}-product-changes"
}

# Allow EventBridge to publish messages to this topic.
resource "aws_sns_topic_policy" "product_changes" {
  arn = aws_sns_topic.product_changes.arn

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Principal = {
        Service = "events.amazonaws.com"
      }
      Action   = "sns:Publish"
      Resource = aws_sns_topic.product_changes.arn
    }]
  })
}
