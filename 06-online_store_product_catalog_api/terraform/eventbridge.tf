# --- Catalog bus ---------------------------------------------------------------------------------

# Create our own Amazon EventBridge bus for product catalog events.
resource "aws_cloudwatch_event_bus" "catalog" {
  name = "${local.name}-catalog"
}

# --- Log all catalog events ----------------------------------------------------------------------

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

# Send all catalog events to CloudWatch Logs.
# Connect our rule to the log group, so matching events are saved there.
resource "aws_cloudwatch_event_target" "catalog_log" {
  event_bus_name = aws_cloudwatch_event_bus.catalog.name
  rule           = aws_cloudwatch_event_rule.catalog_log_all.name
  arn            = aws_cloudwatch_log_group.catalog_events.arn

  target_id = "catalog-log"

  # Create the logging permission before connecting this target.
  depends_on = [aws_cloudwatch_log_resource_policy.catalog_events]
}

# --- Product-change notifications ----------------------------------------------------------------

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

# Send matching product changes to SNS.
resource "aws_cloudwatch_event_target" "product_changes" {
  event_bus_name = aws_cloudwatch_event_bus.catalog.name
  rule           = aws_cloudwatch_event_rule.product_changes.name
  arn            = aws_sns_topic.product_changes.arn

  target_id = "product-changes-sns"

  # Build a short message from the product-change event.
  input_transformer {
    input_paths = {
      title = "$.detail.dynamodb.NewImage.title.S"
      id    = "$.detail.dynamodb.Keys.id.S"
    }

    # The outer quotes make this a JSON string.
    input_template = "\"Product <title> (<id>) was changed.\""
  }

  # Limit retries to three and event age to one hour.
  retry_policy {
    maximum_retry_attempts       = 3
    maximum_event_age_in_seconds = 3600
  }

  dead_letter_config {
    arn = aws_sqs_queue.product_changes_dlq.arn
  }

  # Create both permissions before connecting the target.
  depends_on = [
    aws_sns_topic_policy.product_changes,
    aws_sqs_queue_policy.product_changes_dlq
  ]
}
