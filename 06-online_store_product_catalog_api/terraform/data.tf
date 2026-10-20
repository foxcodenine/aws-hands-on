# Read the identity Terraform uses to access AWS.
# s3.tf uses its account_id in the product-images bucket name.
data "aws_caller_identity" "current" {}
