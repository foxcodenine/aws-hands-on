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

# --- DynamoDB endpoint ----------------------------------------------------------------------------

# The Lambdas' way to DynamoDB once they're inside the VPC (step 10b). The
# subnets are private, so without this they couldn't reach DynamoDB at all.
#
# A gateway endpoint isn't a server or an address. It adds one route to the
# route table - "DynamoDB's addresses go to this endpoint" - and AWS carries that
# traffic privately. Free, unlike a NAT gateway.
resource "aws_vpc_endpoint" "dynamodb" {
  vpc_id            = aws_vpc.main.id
  service_name      = "com.amazonaws.eu-west-1.dynamodb"
  vpc_endpoint_type = "Gateway"

  # The VPC's main route table: the one both subnets use (see above).
  route_table_ids = [aws_vpc.main.main_route_table_id]

  tags = {
    Name = "${local.name}-dynamodb"
  }
}

# --- Security groups ------------------------------------------------------------------------------

# Two firewalls: one around the Lambdas, one around the cache, and the cache
# only lets the Lambdas in. The sketch and the ideas: docs/notes/06-2-vpc.md.
#
# Terraform starts a security group with no rules at all, not even outbound, so
# every rule is written out below - each one its own small resource.

# The Lambdas that read or write products join this group in step 10b.
resource "aws_security_group" "lambdas" {
  name        = "${local.name}-lambdas"
  description = "Lambdas that read or write products"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-lambdas"
  }
}

# Anything out ("-1" = every protocol, 0.0.0.0/0 = any address). Wide on
# purpose: the private subnets already limit where it can go - the VPC itself,
# and DynamoDB through the endpoint.
resource "aws_vpc_security_group_egress_rule" "lambdas_out" {
  security_group_id = aws_security_group.lambdas.id
  description       = "Anything out; the private subnets limit where it can go"
  ip_protocol       = "-1"
  cidr_ipv4         = "0.0.0.0/0"
}

# The cache joins this group in step 10a.
resource "aws_security_group" "cache" {
  name        = "${local.name}-cache"
  description = "The ElastiCache cache"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-cache"
  }
}

# Valkey's two ports, 6379 (reads and writes) to 6380 (reads only), and only
# from members of the Lambdas' group - by group, not by address, because the
# Lambdas' addresses keep changing.
#
# No outbound rules for the cache: security groups let replies back by
# themselves.
resource "aws_vpc_security_group_ingress_rule" "cache_from_lambdas" {
  security_group_id            = aws_security_group.cache.id
  description                  = "Valkey, from the Lambdas only"
  ip_protocol                  = "tcp"
  from_port                    = 6379
  to_port                      = 6380
  referenced_security_group_id = aws_security_group.lambdas.id
}
