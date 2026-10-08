# The roles' ARNs, which the workflows put in role-to-assume on
# aws-actions/configure-aws-credentials. Not secrets: a role is useless without
# a GitHub token from the repo its trust policy names.
output "github_actions_role_arn" {
  description = "Role ARN for the plan job - any branch, read only"
  value       = aws_iam_role.github_actions.arn
}

output "github_actions_apply_role_arn" {
  description = "Role ARN for the apply job - main only, read and write"
  value       = aws_iam_role.github_actions_apply.arn
}
