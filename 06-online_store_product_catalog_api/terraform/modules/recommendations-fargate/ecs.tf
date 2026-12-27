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

# Blueprint for running the recommendations container on Fargate.
resource "aws_ecs_task_definition" "recommendations" {
  # Group revisions under one name for deployments and rollbacks.
  family = "${var.name_prefix}-recommendations"

  # Validate CPU, memory and networking against Fargate requirements.
  requires_compatibilities = ["FARGATE"]

  # Give each task its own network interface and private IP
  # for security groups and direct ALB traffic.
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

      # Each task gets a separate log stream in the shared log group.
      logConfiguration = {
        logDriver = "awslogs"

        options = {
          awslogs-group         = aws_cloudwatch_log_group.recommendations.name
          awslogs-region        = "eu-west-1"
          awslogs-stream-prefix = "ecs"
        }
      }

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

# --- ECS service -------------------------------------------------------------

resource "aws_ecs_service" "recommendations" {
  name            = "${var.name_prefix}-recommendations"
  cluster         = aws_ecs_cluster.main.arn
  task_definition = aws_ecs_task_definition.recommendations.arn
  launch_type     = "FARGATE"
  desired_count   = 2

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  network_configuration {
    subnets          = var.private_subnet_ids
    security_groups  = [aws_security_group.tasks.id]
    assign_public_ip = false
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.recommendations.arn
    container_name   = "recommendations"
    container_port   = 8000
  }

  # Give the Go server time to start before ECS acts on failed health checks.
  health_check_grace_period_seconds = 30

  # The listener must attach the target group to the ALB before ECS uses it.
  depends_on = [aws_lb_listener.http]
}
