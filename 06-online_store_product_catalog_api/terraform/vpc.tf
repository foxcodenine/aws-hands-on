# A private network for the cache: ElastiCache only lives inside a VPC, and the
# Lambdas move in next to it in step 10b. What each piece is and why:
# docs/notes/06-2-vpc.md.

# --- VPC ------------------------------------------------------------------------------------------

resource "aws_vpc" "main" {
  # 65,536 private addresses, 10.0.0.0 to 10.0.255.255 - far more than 06 needs,
  # but addresses are free, and the subnets below each take a slice.
  cidr_block = "10.0.0.0/16"

  # The name shown in the AWS console.
  tags = {
    Name = "${local.name}-vpc"
  }
}

# --- Private subnets ------------------------------------------------------------------------------

# One subnet per availability zone: two, the fewest ElastiCache Serverless
# accepts. Each gets 256 addresses (AWS keeps 5 of them).
locals {
  private_subnets = {
    "eu-west-1a" = "10.0.1.0/24"
    "eu-west-1b" = "10.0.2.0/24"
  }
}

# Private because nothing here leads to the internet: the VPC has no internet
# gateway, and these subnets use its main route table, which only knows the VPC
# itself.
#
# for_each makes one per entry above, keyed by AZ, the same as the Lambdas in
# lambda.tf: aws_subnet.private["eu-west-1a"].
resource "aws_subnet" "private" {
  for_each = local.private_subnets

  vpc_id            = aws_vpc.main.id
  availability_zone = each.key
  cidr_block        = each.value

  tags = {
    Name = "${local.name}-private-${each.key}"
  }
}
