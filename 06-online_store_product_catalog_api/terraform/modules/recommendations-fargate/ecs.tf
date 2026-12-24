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

# --- Fargate task definition --------------------------------------------------

resource "aws_ecs_task_definition" "recommendations" {
  # ECS groups task definition revisions under one family name.
  # We can deploy a new revision or roll back to an earlier one.
  family = "${var.name_prefix}-recommendations"

  # ECS checks that Fargate supports our CPU and memory combination
  # and network mode when we register the task definition.
  requires_compatibilities = ["FARGATE"]

  # Fargate requires awsvpc so each task gets its own network interface.
  # We can apply security groups to it and let the ALB reach the task
  # directly at its private IP address.
  network_mode = "awsvpc"

  cpu    = "256"
  memory = "512"

  execution_role_arn = aws_iam_role.execution.arn
  task_role_arn      = aws_iam_role.task.arn

  # Match the linux/amd64 image built by GitHub Actions.
  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "X86_64"
  }

  container_definitions = jsonencode([
    {
      name      = "recommendations"
      image     = local.image_url
      essential = true

      portMappings = [
        {
          containerPort = 8000
          protocol      = "tcp"
        }
      ]

      environment = [
        {
          name  = "PRODUCTS_TABLE"
          value = var.table_name
        },
        {
          name  = "PORT"
          value = "8000"
        }
      ]
    }
  ])
}
