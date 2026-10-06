# --- Product images bucket ------------------------------------------------------------------------

resource "aws_s3_bucket" "product_images" {
  bucket = "${local.name}-product-images-${data.aws_caller_identity.current.account_id}"

  # Lets the destroy button delete the bucket even when it still has photos in it.
  force_destroy = true
}

resource "aws_s3_bucket_versioning" "product_images" {
  bucket = aws_s3_bucket.product_images.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_public_access_block" "product_images" {
  bucket                  = aws_s3_bucket.product_images.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# --- Lifecycle rule -------------------------------------------------------------------------------

# Old photos move to cheaper storage on their own; S3 checks once a day.
resource "aws_s3_bucket_lifecycle_configuration" "product_images" {
  bucket = aws_s3_bucket.product_images.id

  # The noncurrent_version rule below only means something once versioning is on.
  depends_on = [aws_s3_bucket_versioning.product_images]

  rule {
    id     = "product-photos"
    status = "Enabled"

    filter {
      prefix = "products/"
    }

    transition {
      days          = 30
      storage_class = "STANDARD_IA"
    }

    # Instant Retrieval, not the course's GLACIER: with GLACIER a photo can't be
    # downloaded until someone restores it, and a store has to show its photos.
    transition {
      days          = 90
      storage_class = "GLACIER_IR"
    }

    # 7 years, as the course has it.
    expiration {
      days = 2555
    }

    # A re-uploaded main.jpg leaves the old photo behind as a hidden version.
    noncurrent_version_expiration {
      noncurrent_days = 30
    }
  }
}

# --- Photo trigger --------------------------------------------------------------------------------

# Who may call process_image: S3, and only for this bucket. The role in iam.tf
# is the other side - what the Lambda may do once it runs.
resource "aws_lambda_permission" "s3_process_image" {
  statement_id  = "AllowExecutionFromS3"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.functions["process_image"].function_name
  principal     = "s3.amazonaws.com"
  source_arn    = aws_s3_bucket.product_images.arn
}

# The trigger itself: every new .jpg under products/ calls process_image. S3
# checks it may call the Lambda when this is created, so the permission above
# has to exist first (as in 02a).
resource "aws_s3_bucket_notification" "product_images" {
  bucket = aws_s3_bucket.product_images.id

  lambda_function {
    lambda_function_arn = aws_lambda_function.functions["process_image"].arn
    events              = ["s3:ObjectCreated:*"]
    filter_prefix       = "products/"
    filter_suffix       = ".jpg"
  }

  depends_on = [aws_lambda_permission.s3_process_image]
}
