# Both roles trust ECS tasks. Each role has its own permissions.
locals {
  ecs_tasks_trust_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Service = "ecs-tasks.amazonaws.com"
        }
        Action = "sts:AssumeRole"
      }
    ]
  })
}

# --- Execution role — Used by ECS ---------------------------------------------

# ECS assumes the execution role to pull the image and send container logs.
# The Go application uses a separate task role for DynamoDB.
resource "aws_iam_role" "execution" {
  name = "${var.name_prefix}-recommendations-execution"

  assume_role_policy = local.ecs_tasks_trust_policy
}

resource "aws_iam_role_policy_attachment" "execution" {
  role       = aws_iam_role.execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

# --- Task role — Used by our Go application -----------------------------------

# The Go server looks up one product, then finds others in its category.
resource "aws_iam_role" "task" {
  name               = "${var.name_prefix}-recommendations-task"
  assume_role_policy = local.ecs_tasks_trust_policy
}

resource "aws_iam_policy" "products_read" {
  name = "${var.name_prefix}-recommendations-products-read"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = "dynamodb:GetItem"
        Resource = var.table_arn
      },
      {
        Effect   = "Allow"
        Action   = "dynamodb:Query"
        Resource = "${var.table_arn}/index/category-index"
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "task_products_read" {
  role       = aws_iam_role.task.name
  policy_arn = aws_iam_policy.products_read.arn
}

# - Trust policy — Who can use this role?
# - Permissions policy — What can they do once they use it?

# aws_iam_role.task
# │
# ├── Trust policy
# │   └── ecs-tasks.amazonaws.com
# │
# └── Permissions policy
#     └── products_read
#         ├── dynamodb:GetItem
#         └── dynamodb:Query
