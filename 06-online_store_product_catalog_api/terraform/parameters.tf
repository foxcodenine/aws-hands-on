locals {
  # Parameter Store reserves names beginning with aws or ssm.
  config_path = "/hands-on/06/${var.stage}"
}

resource "aws_ssm_parameter" "cache_enabled" {
  name  = "${local.config_path}/cache/enabled"
  type  = "String"
  tier  = "Standard"
  value = "true"

  # Keep values changed in AWS when applying Terraform again.
  lifecycle {
    ignore_changes = [value]
  }
}

resource "aws_ssm_parameter" "product_ttl_seconds" {
  name  = "${local.config_path}/cache/product-ttl-seconds"
  type  = "String"
  tier  = "Standard"
  value = "3600"

  lifecycle {
    ignore_changes = [value]
  }
}
