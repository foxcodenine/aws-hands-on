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
