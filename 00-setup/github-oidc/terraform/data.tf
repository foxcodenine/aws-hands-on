# Who Terraform is running as. Used for the account ID in ARNs, in main.tf and
# iam-apply.tf.
data "aws_caller_identity" "current" {}
