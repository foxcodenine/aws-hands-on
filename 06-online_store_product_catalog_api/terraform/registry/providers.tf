terraform {
  required_version = ">= 1.12.2"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  # Keep the registry when the main stack is destroyed between sessions.
  backend "s3" {
    bucket = "aws-hands-on-tfstate-725211237961"
    key    = "06-online_store_product_catalog_api/registry/terraform.tfstate"
    region = "eu-west-1"

    # profile = "developer"
    use_lockfile = true
  }
}

provider "aws" {
  region = "eu-west-1"
  # profile = "developer"

  default_tags {
    tags = {
      Project     = "aws-hands-on"
      Tutorial    = "06-online_store_product_catalog_api"
      Environment = "learning"
    }
  }
}
