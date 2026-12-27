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
  domain = "vpc"

  tags = {
    Name = "${local.name}-nat-eip"
  }
}

# The NAT gateway lets private resources make outgoing internet requests.
resource "aws_nat_gateway" "recommendations" {
  count = local.recommendations_on ? 1 : 0

  # Place the gateway in public subnet A so it can reach the internet gateway.
  connectivity_type = "public"
  subnet_id         = aws_subnet.public["eu-west-1a"].id

  # The Elastic IP uses count, so [0] selects the one address we reserved.
  allocation_id = aws_eip.nat[0].id

  # Attach the internet gateway to the VPC before creating the NAT gateway.
  depends_on = [aws_internet_gateway.main]

  tags = {
    Name = "${local.name}-nat"
  }
}

# "private_internet" is our Terraform name for the default route from the private subnets.
# Both subnets share the main route table. It sends internet traffic to the NAT gateway.
# DynamoDB traffic still follows its more specific route to the VPC endpoint.
resource "aws_route" "private_internet" {
  count = local.recommendations_on ? 1 : 0

  route_table_id         = aws_vpc.main.main_route_table_id
  destination_cidr_block = "0.0.0.0/0"
  nat_gateway_id         = aws_nat_gateway.recommendations[0].id
}

resource "aws_security_group" "alb" {
  count = local.recommendations_on ? 1 : 0

  name        = "${local.name}-recommendations-alb"
  description = "Recommendations application load balancer"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-recommendations-alb"
  }
}

resource "aws_vpc_security_group_ingress_rule" "alb_http" {
  count = local.recommendations_on ? 1 : 0

  security_group_id = aws_security_group.alb[0].id
  description       = "HTTP from the internet"
  ip_protocol       = "tcp"
  from_port         = 80
  to_port           = 80
  cidr_ipv4         = "0.0.0.0/0"
}

# Both platforms use the same public entry point.
resource "aws_lb" "recommendations" {
  count = local.recommendations_on ? 1 : 0

  name               = "${local.name}-recs-alb"
  load_balancer_type = "application"
  internal           = false

  subnets         = [for subnet in aws_subnet.public : subnet.id]
  security_groups = [aws_security_group.alb[0].id]

  # Wait until both subnets have a route to the internet gateway.
  depends_on = [
    aws_route.public_internet,
    aws_route_table_association.public,
  ]
}

module "recommendations_fargate" {
  source = "./modules/recommendations-fargate"
  count  = var.recommendations_platform == "fargate" ? 1 : 0

  name_prefix           = local.name
  image_tag             = var.recommendations_image_tag
  vpc_id                = aws_vpc.main.id
  private_subnet_ids    = [for subnet in aws_subnet.private : subnet.id]
  table_name            = aws_dynamodb_table.products.name
  table_arn             = aws_dynamodb_table.products.arn
  alb_arn               = aws_lb.recommendations[0].arn
  alb_security_group_id = aws_security_group.alb[0].id

  # Private tasks need the NAT route to pull their image from ECR.
  depends_on = [aws_route.private_internet]
}
