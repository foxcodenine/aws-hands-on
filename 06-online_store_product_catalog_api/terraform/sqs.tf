# Keep failed upload notifications for 14 days so I can inspect them.
resource "aws_sqs_queue" "image_uploads_dlq" {
  name                      = "${local.name}-image-uploads-dlq"
  message_retention_seconds = 1209600  // 14 days
}

resource "aws_sqs_queue" "image_uploads" {
  name = "${local.name}-image-uploads"

  # Hide a received message for 60 seconds while Lambda processes it.
  visibility_timeout_seconds = 60

  # Move messages to the DLQ after five receives without successful processing.
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.image_uploads_dlq.arn
    maxReceiveCount     = 5
  })
}
