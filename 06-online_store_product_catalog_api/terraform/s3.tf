# --- Product images bucket ------------------------------------------------------------------------

resource "aws_s3_bucket" "product_images" {
  # Include the AWS account ID to help avoid bucket-name clashes.
  bucket = "${local.name}-product-images-${data.aws_caller_identity.current.account_id}"

  # Dev cleanup: destroy permanently deletes all photos and versions first.
  force_destroy = true
}

# Keep older versions when a photo is uploaded again under the same key.
resource "aws_s3_bucket_versioning" "product_images" {
  bucket = aws_s3_bucket.product_images.id

  versioning_configuration {
    status = "Enabled"
  }
}

# Block public access through ACLs (access rules) and bucket policies.
# Presigned links still work using the signing Lambda's IAM permissions.
resource "aws_s3_bucket_public_access_block" "product_images" {
  bucket                  = aws_s3_bucket.product_images.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# --- Lifecycle rule -------------------------------------------------------------------------------

# Let S3 manage photo storage and cleanup based on age.
resource "aws_s3_bucket_lifecycle_configuration" "product_images" {
  bucket = aws_s3_bucket.product_images.id

  # Enable versioning before configuring cleanup of older photo versions.
  depends_on = [aws_s3_bucket_versioning.product_images]

  rule {
    id     = "product-photos"
    status = "Enabled"

    # Apply only to keys starting with products/, e.g. products/prod_001/main.jpg.
    filter {
      prefix = "products/"
    }

    # Move photos to infrequent-access storage after 30 days.
    transition {
      days          = 30
      storage_class = "STANDARD_IA"
    }

    # Move photos to Glacier Instant Retrieval after 90 days.
    transition {
      days          = 90
      storage_class = "GLACIER_IR"
    }

    # Expire the current photo after about 7 years.
    expiration {
      days = 2555
    }

    # Delete old versions 30 days after they stop being current.
    noncurrent_version_expiration {
      noncurrent_days = 30
    }
  }
}

# --- Photo trigger --------------------------------------------------------------------------------

# When a .jpg is uploaded to products/, S3 sends its notification to the queue.
resource "aws_s3_bucket_notification" "product_images" {
  bucket = aws_s3_bucket.product_images.id

  queue {
    queue_arn     = aws_sqs_queue.image_uploads.arn
    events        = ["s3:ObjectCreated:*"]
    filter_prefix = "products/"
    filter_suffix = ".jpg"
  }

  # S3 checks this permission when the notification is created.
  depends_on = [aws_sqs_queue_policy.image_uploads]
}

# --- Activity bucket ------------------------------------------------------------------------------

resource "aws_s3_bucket" "activity" {
  bucket = "${local.name}-activity-${data.aws_caller_identity.current.account_id}"

  # Dev cleanup can delete the bucket even after Firehose writes test data.
  force_destroy = true
}

resource "aws_s3_bucket_public_access_block" "activity" {
  bucket                  = aws_s3_bucket.activity.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}
