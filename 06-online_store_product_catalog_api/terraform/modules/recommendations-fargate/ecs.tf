# The registry stack owns the repository and keeps it between deployments.
data "aws_ecr_repository" "recommendations" {
  name = "aws-hands-on-06-recommendations"
}

locals {
  image_url = "${data.aws_ecr_repository.recommendations.repository_url}:${var.image_tag}"
}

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
