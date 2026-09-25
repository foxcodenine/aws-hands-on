variable "region" {
  description = "Region for the whole learning plan; must match the AWS_REGION used for the CLI commands"
  type        = string
  default     = "eu-west-1"
}

variable "lesson" {
  type    = string
  default = "aws_developer/01-introduction_to_aws_developer_learning_plan"
}
