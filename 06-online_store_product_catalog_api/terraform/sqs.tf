# Keep failed upload notifications for 14 days so I can inspect them.
resource "aws_sqs_queue" "image_uploads_dlq" {
  name                      = "${local.name}-image-uploads-dlq"
  message_retention_seconds = 1209600 // 14 days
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

# Allow only this bucket, owned by this account, to send upload notifications.
resource "aws_sqs_queue_policy" "image_uploads" {
  queue_url = aws_sqs_queue.image_uploads.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid    = "AllowS3UploadNotifications"
      Effect = "Allow"
      Principal = {
        Service = "s3.amazonaws.com"
      }
      Action   = "sqs:SendMessage"
      Resource = aws_sqs_queue.image_uploads.arn
      Condition = {
        ArnEquals = {
          "aws:SourceArn" = aws_s3_bucket.product_images.arn
        }
        StringEquals = {
          "aws:SourceAccount" = data.aws_caller_identity.current.account_id
        }
      }
    }]
  })
}

# Create a separate DLQ to keep failed Pipe records for 14 days.
resource "aws_sqs_queue" "catalog_pipe_dlq" {
  name                      = "${local.name}-catalog-pipe-dlq"
  message_retention_seconds = 1209600 // 14 days
}
