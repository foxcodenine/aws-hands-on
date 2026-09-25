variable "project" {
  type    = string
  default = "06-online_store_product_catalog_api"
}

variable "stage" {
  type    = string
  default = "dev"
}

# Every resource name starts with this. It is short on purpose: Lambda function
# names are limited to 64 characters, and the full project name alone is 35.
locals {
  name = "aws-hands-on-06-${var.stage}"
}
