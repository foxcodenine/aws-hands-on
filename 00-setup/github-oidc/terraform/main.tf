# ------------------------------------------------------------------------------
# 1. The Terraform state bucket ARN
#
# The state bucket is created in 00-setup/remote-state-aws-buket. That folder
# has its own Terraform state, so this one can't refer to the bucket directly.
#
# The bucket's name ends in the account ID, so the ARN is rebuilt from that.


locals {
  state_bucket_arn = "arn:aws:s3:::aws-hands-on-tfstate-${data.aws_caller_identity.current.account_id}"
}

# ------------------------------------------------------------------------------
# 2. Register GitHub as an identity provider
#
# This tells AWS that it can trust identity tokens created by GitHub Actions.
#
# On its own it gives GitHub no AWS permissions at all. The two roles (below,
# and in iam-apply.tf) decide:
#
# - which GitHub repository may connect;
# - what it may do once connected.


resource "aws_iam_openid_connect_provider" "github" {
  url = "https://token.actions.githubusercontent.com"

  # GitHub includes this value in tokens that are created for AWS.
  #
  # AWS checks it to confirm that the token was meant to be used with AWS.
  client_id_list = ["sts.amazonaws.com"]

  # thumbprint_list is not needed with AWS provider version 6.
  #
  # AWS now validates GitHub's certificate automatically.
  # Older Terraform examples may still include it.
}

# ------------------------------------------------------------------------------
# 3. The read-only role, for terraform plan
#
# A GitHub Actions workflow assumes this role for a while, and AWS gives it
# temporary credentials for it.
#
# The assume_role_policy below controls who is allowed to assume the role.


resource "aws_iam_role" "github_actions" {
  name = "aws-hands-on-github-actions"

  # This policy allows GitHub Actions to assume the role, but only when all the
  # conditions below are correct.
  assume_role_policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",

        # Trust tokens created by the GitHub identity provider above.
        "Principal" : {
          "Federated" : aws_iam_openid_connect_provider.github.arn
        },

        # Exchange the GitHub token for temporary AWS credentials.
        "Action" : "sts:AssumeRoleWithWebIdentity",

        "Condition" : {
          # The GitHub token must have been created for AWS.
          "StringEquals" : {
            "token.actions.githubusercontent.com:aud" : "sts.amazonaws.com"
          },

          # The token must come from this repository (github_owner and
          # github_repo in variables.tf).
          #
          # The :* allows any branch, tag or pull request to read resources
          # and manage state locks. The role that changes infrastructure
          # (iam-apply.tf) accepts main only.
          "StringLike" : {
            "token.actions.githubusercontent.com:sub" : "repo:${var.github_owner}/${var.github_repo}:*"
          }
        }
      }
    ]
  })
}

# ------------------------------------------------------------------------------
# 4. Allow the role to read AWS resources
#
# terraform plan compares the configuration with what already exists in AWS, so
# it has to read every resource it manages.
#
# ReadOnlyAccess, a policy AWS provides, lets it look at everything but create,
# change or delete nothing.


resource "aws_iam_role_policy_attachment" "read_only" {
  role       = aws_iam_role.github_actions.name
  policy_arn = "arn:aws:iam::aws:policy/ReadOnlyAccess"
}

# ------------------------------------------------------------------------------
# 5. Allow the role to use the Terraform state
#
# The state file lives in the S3 bucket. Because use_lockfile = true, Terraform
# also creates a .tflock file next to it while it works, and deletes it after.
#
# So the role may list the bucket, read the state, and create and delete the
# lock file.


resource "aws_iam_role_policy" "state_access" {
  name = "terraform-state-access"
  role = aws_iam_role.github_actions.id

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        # Allow Terraform to list the files inside the state bucket.
        "Sid" : "ListStateBucket",
        "Effect" : "Allow",
        "Action" : ["s3:ListBucket"],
        "Resource" : local.state_bucket_arn
      },
      {
        # Allow reading each tutorial's state file.
        "Sid" : "ReadState",
        "Effect" : "Allow",
        "Action" : ["s3:GetObject"],
        "Resource" : "${local.state_bucket_arn}/*.tfstate"
      },
      {
        # Allow creating, reading and deleting temporary lock files.
        "Sid" : "ManageStateLocks",
        "Effect" : "Allow",
        "Action" : [
          "s3:GetObject",
          "s3:PutObject",
          "s3:DeleteObject"
        ],
        "Resource" : "${local.state_bucket_arn}/*.tflock"
      }
    ]
  })
}
