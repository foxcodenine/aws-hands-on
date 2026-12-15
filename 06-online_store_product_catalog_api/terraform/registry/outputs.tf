output "repository_url" {
  description = "ECR repository URL for tagging and pushing the recommendations image"
  value       = aws_ecr_repository.recommendations.repository_url
}
