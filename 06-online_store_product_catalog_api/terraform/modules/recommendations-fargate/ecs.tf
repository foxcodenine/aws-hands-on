resource "aws_cloudwatch_log_group" "recommendations" {
  name              = "/ecs/${var.name_prefix}-recommendations"
  retention_in_days = 7
}

resource "aws_ecs_cluster" "main" {
  name = var.name_prefix

  setting {
    name  = "containerInsights"
    value = "disabled"
  }
}
