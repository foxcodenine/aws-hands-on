# Create our own Amazon EventBridge bus for product catalog events.
resource "aws_cloudwatch_event_bus" "catalog" {
  name = "${local.name}-catalog"
}

# Create a CloudWatch log group to store catalog events for seven days.
resource "aws_cloudwatch_log_group" "catalog_events" {
  name              = "/aws/events/${local.name}-catalog"
  retention_in_days = 7
}

# Create a rule that matches every event arriving on the catalog bus.
resource "aws_cloudwatch_event_rule" "catalog_log_all" {
  name           = "${local.name}-catalog-log-all"
  description    = "Log all events on the catalog bus"
  event_bus_name = aws_cloudwatch_event_bus.catalog.name

  # Match any source, so all events can be sent to our log group.
  event_pattern = jsonencode({
    source = [{ exists = true }]
  })
}

# Give EventBridge permission to write catalog events to our log group.
resource "aws_cloudwatch_log_resource_policy" "catalog_events" {
  policy_name = "${local.name}-catalog-events"

  policy_document = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      # These AWS services deliver the events to CloudWatch Logs.
      Principal = {
        Service = [
          "events.amazonaws.com",
          "delivery.logs.amazonaws.com"
        ]
      }
      # Allow them to create log streams and write log entries.
      Action = [
        "logs:CreateLogStream",
        "logs:PutLogEvents"
      ]
      # Limit access to our catalog log group and the streams inside it.
      Resource = "${aws_cloudwatch_log_group.catalog_events.arn}:*"
    }]
  })
}

# Connect our rule to the log group, so matching events are saved there.
resource "aws_cloudwatch_event_target" "catalog_log" {
  event_bus_name = aws_cloudwatch_event_bus.catalog.name
  rule           = aws_cloudwatch_event_rule.catalog_log_all.name
  target_id      = "catalog-log"
  arn            = aws_cloudwatch_log_group.catalog_events.arn

  # Create the logging permission before connecting this target.
  depends_on = [aws_cloudwatch_log_resource_policy.catalog_events]
}

# Select product creations and updates for notifications.
resource "aws_cloudwatch_event_rule" "product_changes" {
  name           = "${local.name}-product-changes"
  description    = "Match product creations and updates"
  event_bus_name = aws_cloudwatch_event_bus.catalog.name

  event_pattern = jsonencode({
    source        = ["catalog.products"]
    "detail-type" = ["Product Changed"]
    detail = {
      eventName = ["INSERT", "MODIFY"]
    }
  })
}
