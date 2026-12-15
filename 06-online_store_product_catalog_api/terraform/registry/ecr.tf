resource "aws_ecr_repository" "recommendations" {
  name                 = "aws-hands-on-06-recommendations"
  image_tag_mutability = "IMMUTABLE"

  image_scanning_configuration {
    scan_on_push = true
  }
}
