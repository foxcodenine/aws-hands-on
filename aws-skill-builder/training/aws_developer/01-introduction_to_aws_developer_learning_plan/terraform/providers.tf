terraform {
  required_version = ">= 1.12.2"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  backend "s3" {
    bucket       = "aws-hands-on-tfstate-725211237961"
    key          = "aws-skill-builder/training/aws_developer/01-introduction_to_aws_developer_learning_plan/terraform.tfstate"
    region       = "eu-west-1"
    use_lockfile = true
  }
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      Project     = "aws-hands-on"
      Tutorial    = var.lesson
      Environment = "learning"
    }
  }
}