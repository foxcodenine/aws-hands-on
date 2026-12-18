# The catalog VPC and its subnets for Lambdas, Valkey and the future load balancer.
# Background: docs/notes/06-2-vpc.md.

# --- VPC ------------------------------------------------------------------------------------------

resource "aws_vpc" "main" {
  # Private IP range: 10.0.0.0 to 10.0.255.255.
  cidr_block = "10.0.0.0/16"

  # Required for private DNS on the iParameter Store endpoints and Firehose endpoints.
  enable_dns_hostnames = true

  # The name shown in the AWS console.
  tags = {
    Name = "${local.name}-vpc"
  }
}

# --- Private subnets ------------------------------------------------------------------------------

# Define two private subnets: the left side names the AWS zone,
# and the right side gives the IP address range for that subnet.
# Each gets 256 addresses (AWS keeps 5 of them).
locals {
  private_subnets = {
    "eu-west-1a" = "10.0.1.0/24"
    "eu-west-1b" = "10.0.2.0/24"
  }
}

# Create one subnet per map entry, using its AWS zone and IP range.
# They use the VPC's main route table, which has no route to the internet.
resource "aws_subnet" "private" {
  for_each = local.private_subnets

  vpc_id            = aws_vpc.main.id
  availability_zone = each.key
  cidr_block        = each.value

  tags = {
    Name = "${local.name}-private-${each.key}"
  }
}

# --- Internet gateway -----------------------------------------------------------------------------

# Attach one gateway to the VPC. A subnet needs a route to this gateway to be public.
resource "aws_internet_gateway" "main" {
  vpc_id = aws_vpc.main.id

  tags = {
    Name = "${local.name}-igw"
  }
}

# --- Subnets for the public load balancer ---------------------------------------------------------

# The load balancer will use one subnet in each availability zone.
locals {
  public_subnets = {
    "eu-west-1a" = "10.0.101.0/24"
    "eu-west-1b" = "10.0.102.0/24"
  }
}

# The route table associations below make these subnets public.
resource "aws_subnet" "public" {
  for_each = local.public_subnets

  vpc_id            = aws_vpc.main.id
  availability_zone = each.key
  cidr_block        = each.value

  tags = {
    Name = "${local.name}-public-${each.key}"
  }
}

# --- Public route table ---------------------------------------------------------------------------

# A separate table lets us give only the load balancer subnets a direct internet route.
resource "aws_route_table" "public" {
  vpc_id = aws_vpc.main.id

  tags = {
    Name = "${local.name}-public"
  }
}

# Send IPv4 traffic to the internet gateway when no more specific route matches.
# Traffic within 10.0.0.0/16 still follows the VPC's local route.
resource "aws_route" "public_internet" {
  route_table_id         = aws_route_table.public.id
  destination_cidr_block = "0.0.0.0/0"
  gateway_id             = aws_internet_gateway.main.id
}

# Each public subnet gets its own association with the same public route table.
# The two private subnets keep using the VPC's main route table.
resource "aws_route_table_association" "public" {
  for_each = aws_subnet.public

  subnet_id      = each.value.id
  route_table_id = aws_route_table.public.id
}

# --- DynamoDB endpoint ----------------------------------------------------------------------------

# Let the Lambdas reach DynamoDB from the private subnets without internet access.
# This gateway endpoint adds a DynamoDB route to the route table below.
resource "aws_vpc_endpoint" "dynamodb" {
  vpc_id            = aws_vpc.main.id
  service_name      = "com.amazonaws.eu-west-1.dynamodb"
  vpc_endpoint_type = "Gateway"

  # Both private subnets use the VPC's main route table.
  route_table_ids = [aws_vpc.main.main_route_table_id]

  tags = {
    Name = "${local.name}-dynamodb"
  }
}

# --- Security groups ------------------------------------------------------------------------------

# Security groups control incoming and outgoing network traffic.
# The Lambdas have one group; the cache has another that allows only Lambda connections.
# Terraform creates these groups without rules; the rules are added below.

# The Lambdas join this group through vpc_config in lambda.tf.
resource "aws_security_group" "lambdas" {
  name        = "${local.name}-lambdas"
  description = "Lambdas that read or write products"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-lambdas"
  }
}

# Allow the Lambdas to send traffic to any IPv4 address, using any protocol.
# This does not give internet access: the subnets have no internet route.
resource "aws_vpc_security_group_egress_rule" "lambdas_out" {
  # Apply this rule to the Lambdas' security group.
  security_group_id = aws_security_group.lambdas.id

  # A readable description of this rule in AWS.
  description = "Anything out; the private subnets limit where it can go"

  # -1 allows all network protocols.
  ip_protocol = "-1"

  # Allow traffic to any IPv4 address.
  cidr_ipv4 = "0.0.0.0/0"
}

# The cache joins this group in elasticache.tf.
resource "aws_security_group" "cache" {
  name        = "${local.name}-cache"
  description = "The ElastiCache cache"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-cache"
  }
}

# Allow connections to Valkey only from the Lambda security group.
# Replies are allowed automatically, so the cache needs no outbound rule.
resource "aws_vpc_security_group_ingress_rule" "cache_from_lambdas" {
  # Apply this rule to the cache's security group.
  security_group_id = aws_security_group.cache.id

  # A readable description of this rule in AWS.
  description = "Valkey, from the Lambdas only"

  # Allow TCP traffic.
  ip_protocol = "tcp"

  # First allowed port; 6379 supports reads and writes.
  from_port = 6379

  # Last allowed port; 6380 supports reads only.
  to_port = 6380

  # Lambda IP addresses can change, so allow their security group instead.
  referenced_security_group_id = aws_security_group.lambdas.id
}

# Lambda-to-cache traffic:
#
# Lambda
#   │
#   ▼
# Lambda security group — OUTGOING
#   Allow any protocol to any IPv4 destination
#   │
#   ▼
# Cache security group — INCOMING
#   │
#   │ Both must match:
#   │   Source: Lambda security group
#   │   Protocol: TCP; destination port: 6379 or 6380
#   │
#   ├── Both match ──▶ Allow ──▶ Valkey cache
#   └── Otherwise ──▶ BLOCK
#
# Lambda ◀──── replies allowed automatically ──── Cache

# --- Parameter Store endpoint --------------------------------------------------------------------

# Security group used by the Parameter Store and Firehose endpoints.
# The rule below lets Lambda connect to both endpoints over HTTPS.
resource "aws_security_group" "endpoints" {
  name        = "${local.name}-endpoints"
  description = "Private AWS service endpoints"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-endpoints"
  }
}

# Allow HTTPS from the Lambdas. Replies are allowed automatically.
resource "aws_vpc_security_group_ingress_rule" "endpoints_from_lambdas" {
  security_group_id            = aws_security_group.endpoints.id
  referenced_security_group_id = aws_security_group.lambdas.id
  description                  = "HTTPS from the Lambdas"
  ip_protocol                  = "tcp"
  from_port                    = 443
  to_port                      = 443
}

# Let the Lambdas read Parameter Store without an internet connection.
resource "aws_vpc_endpoint" "ssm" {
  vpc_id            = aws_vpc.main.id
  service_name      = "com.amazonaws.eu-west-1.ssm"
  vpc_endpoint_type = "Interface"

  # Put an endpoint network interface in each private subnet.
  subnet_ids         = [for subnet in aws_subnet.private : subnet.id]
  security_group_ids = [aws_security_group.endpoints.id]

  # Resolve the usual SSM hostname to the endpoint's private addresses.
  private_dns_enabled = true

  tags = {
    Name = "${local.name}-ssm"
  }
}

# --- Firehose endpoint ----------------------------------------------------------------------------

# Give get_product a private network path to Firehose.
resource "aws_vpc_endpoint" "firehose" {
  vpc_id            = aws_vpc.main.id
  service_name      = "com.amazonaws.eu-west-1.kinesis-firehose"
  vpc_endpoint_type = "Interface"

  # Place an interface in each private subnet and allow HTTPS from Lambda.
  subnet_ids         = [for subnet in aws_subnet.private : subnet.id]
  security_group_ids = [aws_security_group.endpoints.id]

  # The usual Firehose hostname resolves to the endpoint's private addresses.
  private_dns_enabled = true

  tags = {
    Name = "${local.name}-firehose"
  }
}
