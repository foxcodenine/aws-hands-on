# --- Step 1: create the buckets ---------------------------------------

# Ran once to create both buckets. Commented out (not deleted) instead of removing the block —
# the removed{} blocks below need the resource address to still exist in the state to detach it.

# resource "aws_s3_bucket" "source" {
#   bucket = "aws-hands-on-${data.aws_caller_identity.current.account_id}-source"

#   force_destroy = true
#   tags          = local.tags
# }

# resource "aws_s3_bucket" "thumbnail" {
#   bucket = "aws-hands-on-${data.aws_caller_identity.current.account_id}-source-resized"

#   force_destroy = true
#   tags          = local.tags
# }


# --- Step 2: hand the buckets to the console tutorials ----------------

# destroy = false is the whole point: this drops the buckets out of Terraform's state without
# touching them in AWS, so the Python/Node console walkthroughs can manage them by hand next.
removed {
  from = aws_s3_bucket.source

  lifecycle {
    destroy = false
  }
}

removed {
  from = aws_s3_bucket.thumbnail

  lifecycle {
    destroy = false
  }
}

# --- Step 3: reclaim them for Go (next) ---------------------------------------------------------
# Once the console tutorials are done, a separate Terraform config (the Go version) will
# `import` these same bucket names back into state instead of creating new ones.
