# The tutorial name used in AWS resource tags (providers.tf).
variable "project" {
  type    = string
  default = "06-online_store_product_catalog_api"
}

# The deployment stage, used in the API URL and resource names.
variable "stage" {
  type    = string
  default = "dev"
}

variable "product_changes_email" {
  description = "Email address for product-change notifications."
  type        = string

  validation {
    condition     = trimspace(var.product_changes_email) != ""
    error_message = "Set product_changes_email locally or PRODUCT_CHANGES_EMAIL in GitHub Actions."
  }
}

variable "recommendations_platform" {
  description = "Choose where to run recommendations. Use none to leave the service off."
  type        = string
  default     = "none"
  nullable    = false

  validation {
    condition     = contains(["none", "fargate", "ec2"], var.recommendations_platform)
    error_message = "Set recommendations_platform to none, fargate or ec2."
  }
}

variable "recommendations_image_tag" {
  description = "ECR image tag for the recommendations container on Fargate."
  type        = string
  default     = ""
  nullable    = false

  validation {
    condition = (
      var.recommendations_platform != "fargate" ||
      trimspace(var.recommendations_image_tag) != ""
    )
    error_message = "Set recommendations_image_tag when recommendations_platform is fargate."
  }
}

# Shared prefix for resource names, e.g. aws-hands-on-06-dev.
# Keep it short because Lambda function names are limited to 64 characters.
locals {
  name = "aws-hands-on-06-${var.stage}"
}
