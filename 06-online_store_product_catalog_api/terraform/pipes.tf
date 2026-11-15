# Create a Pipe that forwards product changes from DynamoDB to our catalog bus.
resource "aws_pipes_pipe" "catalog" {
  name     = "${local.name}-catalog-pipe"
  role_arn = aws_iam_role.catalog_pipe.arn
  source   = aws_dynamodb_table.products.stream_arn
  target   = aws_cloudwatch_event_bus.catalog.arn

  # Start polling when I deploy the Pipe.
  desired_state = "RUNNING"

  source_parameters {
    dynamodb_stream_parameters {
      # Start with the oldest available record so startup changes are not missed.
      starting_position = "TRIM_HORIZON"

      # Use one record per batch, with no extra batching delay.
      batch_size                         = 1
      maximum_batching_window_in_seconds = 0

      # Retry failures caused by our configuration up to three times.
      # AWS internal failures have separate retry handling.
      maximum_retry_attempts = 3

      # Stop processing records once they are one hour old.
      maximum_record_age_in_seconds = 3600

      # Send records that exceed the retry or age limit to the Pipe's DLQ.
      dead_letter_config {
        arn = aws_sqs_queue.catalog_pipe_dlq.arn
      }
    }
  }

  target_parameters {
    # Label the events so rules can recognise product changes.
    eventbridge_event_bus_parameters {
      source      = "catalog.products"
      detail_type = "Product Changed"
    }
  }

  # Wait for the role's permissions and logging connection before starting.
  depends_on = [
    aws_iam_role_policy_attachment.catalog_pipe,
    aws_cloudwatch_event_target.catalog_log
  ]
}
