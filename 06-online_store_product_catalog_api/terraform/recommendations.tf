# Both Fargate and EC2 will need shared resources such as the NAT gateway.
# This switch tells us whether either platform is selected.
locals {
  recommendations_on = var.recommendations_platform != "none"
}

# An Elastic IP (EIP) is a fixed public IPv4 address that AWS reserves for us.
# When a Fargate task in a private subnet connects to a website through the NAT
# gateway, the website sees this address as the source of the request.
resource "aws_eip" "nat" {
  # count tells Terraform how many addresses to reserve.
  # If recommendations_on is true (Fargate or EC2), use 1. Otherwise, use 0.
  count = local.recommendations_on ? 1 : 0

  # Reserve the address for use with VPC resources.
  # We'll assign it to our NAT gateway when we create the gateway in step 11c.2.
  domain = "vpc"

  tags = {
    Name = "${local.name}-nat-eip"
  }
}
