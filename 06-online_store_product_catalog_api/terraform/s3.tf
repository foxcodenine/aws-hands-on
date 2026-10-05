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