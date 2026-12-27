# ECS registers each task's private IP because the tasks use awsvpc networking.
resource "aws_lb_target_group" "recommendations" {
  name        = "${var.name_prefix}-recs"
  vpc_id      = var.vpc_id
  target_type = "ip"
  protocol    = "HTTP"
  port        = 8000

  # Give requests already in progress time to finish when a task leaves.
  deregistration_delay = 30

  health_check {
    protocol = "HTTP"
    port     = "traffic-port"
    path     = "/health"
    matcher  = "200"
  }
}

# The ALB accepts HTTP on port 80 and forwards requests to tasks on port 8000.
resource "aws_lb_listener" "http" {
  load_balancer_arn = var.alb_arn
  port              = 80
  protocol          = "HTTP"

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.recommendations.arn
  }
}
