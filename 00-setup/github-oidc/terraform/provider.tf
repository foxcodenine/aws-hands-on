# Configure Terraform to use the AWS provider
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  # The state lives in the shared state bucket, like every other folder's. That
  # bucket is created by 00-setup/remote-state-aws-buket.
  backend "s3" {
    bucket       = "aws-hands-on-tfstate-725211237961"
    key          = "00-setup/github-oidc/terraform.tfstate"
    region       = "eu-west-1"
    profile      = "developer"
    use_lockfile = true
  }
}

# eu-west-1 = Ireland. IAM roles are global, but the provider still needs a
# region to talk to AWS.
#
# profile is set here, unlike the tutorials: this folder is only ever applied
# from my machine, never by CI - it's what gives CI its permissions.
provider "aws" {
  region  = "eu-west-1"
  profile = "developer"

  default_tags {
    tags = {
      Project     = "aws-hands-on"
      Environment = "learning"
    }
  }
}
