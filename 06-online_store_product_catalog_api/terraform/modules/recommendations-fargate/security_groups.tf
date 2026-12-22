# ALB security group
# The parent module creates the group. This rule lives here because
# its destination is the Fargate tasks' security group.

resource "aws_vpc_security_group_egress_rule" "alb_to_tasks" {
  security_group_id            = var.alb_security_group_id
  referenced_security_group_id = aws_security_group.tasks.id
  description                  = "HTTP to the recommendations tasks"
  ip_protocol                  = "tcp"
  from_port                    = 8000
  to_port                      = 8000
}

# ------------------------------------------------------------------------------

# Fargate tasks security group

resource "aws_security_group" "tasks" {
  name        = "${var.name_prefix}-recommendations-tasks"
  description = "Recommendations Fargate tasks"
  vpc_id      = var.vpc_id

  tags = {
    Name = "${var.name_prefix}-recommendations-tasks"
  }
}

resource "aws_vpc_security_group_ingress_rule" "tasks_from_alb" {
  security_group_id            = aws_security_group.tasks.id
  referenced_security_group_id = var.alb_security_group_id
  description                  = "HTTP from the recommendations ALB"
  ip_protocol                  = "tcp"
  from_port                    = 8000
  to_port                      = 8000
}

resource "aws_vpc_security_group_egress_rule" "tasks_ipv4" {
  security_group_id = aws_security_group.tasks.id
  description       = "All outbound IPv4 traffic from the tasks"
  ip_protocol       = "-1"
  cidr_ipv4         = "0.0.0.0/0"
}
