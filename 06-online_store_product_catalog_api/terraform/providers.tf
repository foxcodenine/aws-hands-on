terraform {
  # Require Terraform 1.12.2 or newer.
  required_version = ">= 1.12.2"

  # Use HashiCorp's AWS provider to manage AWS resources.
  required_providers {
    aws = {
      source = "hashicorp/aws"

      # Allow version 6.x, but not 7.x or newer.
      version = "~> 6.0"
    }
  }

  # Keep 06's Terraform state in S3, shared by local runs and GitHub Actions.
  backend "s3" {
    bucket = "aws-hands-on-tfstate-725211237961"

    # The state file's path inside the bucket.
    key    = "06-online_store_product_catalog_api/terraform.tfstate"
    region = "eu-west-1"

    # Leave disabled: locally use AWS_PROFILE; GitHub Actions uses its IAM role.
    # profile = "developer"

    # Lock the state so two Terraform runs cannot change it at once.
    use_lockfile = true
  }
}

provider "aws" {
  # The region for 06's AWS resources.
  region = "eu-west-1"

  # Leave disabled: locally use AWS_PROFILE; GitHub Actions uses its IAM role.
  # profile = "developer"

  default_tags {
    tags = {
      Project     = "aws-hands-on"
      Tutorial    = var.project
      Environment = "learning"
    }
  }
}
