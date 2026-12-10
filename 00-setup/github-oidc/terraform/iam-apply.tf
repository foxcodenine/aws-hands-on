# ------------------------------------------------------------------------------
# The apply role
#
# main.tf makes a role that can only read - enough for terraform plan, and safe
# to let any branch use. terraform apply creates and deletes real things, so it
# gets a second role, which only main can use:
#
#  ┌───────────────────────────────────┬───────────────────────┬────────────────┐
#  │ role                              │ permissions           │ who may use it │
#  ├───────────────────────────────────┼───────────────────────┼────────────────┤
#  │ aws-hands-on-github-actions       │ read + state          │ any branch     │
#  │ aws-hands-on-github-actions-apply │ read + write + state  │ main only      │
#  └───────────────────────────────────┴───────────────────────┴────────────────┘
#
# Two roles keep the open door (any branch) and the dangerous permissions
# (write) apart: no role has both.

# ------------------------------------------------------------------------------
# 1. Create the role the apply job will use
#
# Same idea as the role in main.tf: GitHub Actions assumes it and receives
# temporary AWS credentials.
#
# The difference is in the condition below, which decides who may assume it.


resource "aws_iam_role" "github_actions_apply" {
  name = "aws-hands-on-github-actions-apply"

  assume_role_policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",

        # Trust tokens created by the GitHub identity provider in main.tf.
        # Both roles share it - an account has only one per URL.
        "Principal" : {
          "Federated" : aws_iam_openid_connect_provider.github.arn
        },

        "Action" : "sts:AssumeRoleWithWebIdentity",

        "Condition" : {
          "StringEquals" : {
            # The GitHub token must have been created for AWS.
            "token.actions.githubusercontent.com:aud" : "sts.amazonaws.com",

            # This is the whole point of the second role.
            #
            # The role in main.tf ends in :* so any branch, tag or pull request
            # can use it. This one names one exact branch, so a workflow running
            # anywhere else is refused by AWS before it gets credentials.
            #
            # StringEquals, not StringLike: there is no wildcard left to match.
            "token.actions.githubusercontent.com:sub" : "repo:${var.github_owner}/${var.github_repo}:ref:refs/heads/main"
          }
        }
      }
    ]
  })
}

# ------------------------------------------------------------------------------
# 2. Allow the role to read AWS resources
#
# apply reads before it writes: first it looks at every resource it manages, to
# see what changed. So this role needs the same read access as the plan role.
#
# ReadOnlyAccess is a policy AWS already provides; this only attaches it.


resource "aws_iam_role_policy_attachment" "apply_read_only" {
  role       = aws_iam_role.github_actions_apply.name
  policy_arn = "arn:aws:iam::aws:policy/ReadOnlyAccess"
}

# ------------------------------------------------------------------------------
# 3. Allow the role to use the Terraform state
#
# The same as the plan role's in main.tf: list the bucket, read the state, and
# create and delete the .tflock file that use_lockfile = true needs.
#
# An inline policy: it's written into the role itself, so it has no ARN and is
# deleted with the role. That suits a policy only this role uses - unlike
# ReadOnlyAccess in step 2, which exists on its own for any role to attach.


resource "aws_iam_role_policy" "apply_state_access" {
  name = "terraform-state-access"
  role = aws_iam_role.github_actions_apply.id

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
        # Allow Terraform to read the state file and create or delete the
        # temporary lock file.
        "Sid" : "ReadWriteStateAndLock",
        "Effect" : "Allow",
        "Action" : ["s3:GetObject", "s3:PutObject", "s3:DeleteObject"],
        "Resource" : "${local.state_bucket_arn}/*"
      }
    ]
  })
}

# ------------------------------------------------------------------------------
# 4. Allow the role to create and delete the tutorials' resources
#
# The apply policy lists which AWS services CI can manage, limits tutorial IAM
# resources by name, and lets CI trigger creation of specific service-linked roles.


resource "aws_iam_role_policy" "apply_write" {
  name = "terraform-apply"
  role = aws_iam_role.github_actions_apply.id

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        # What the apply job may build and delete: everything in these services
        # ("lambda:*" = every Lambda action), on any resource ("*").
        #
        # Whole services, not single actions: each lesson needs new actions, and
        # a short list would make the apply fail every time. Any resource,
        # because many can't be limited by name (AWS picks IDs like vpc-0a1b2c).
        # The strict limit is on IAM, in the next statement.
        #
        # s3:* also reaches the Terraform state bucket, but that bucket's own
        # policy forbids deleting it, and a Deny always beats an Allow.
        "Sid" : "ManageTutorialResources",
        "Effect" : "Allow",
        "Action" : [
          "lambda:*",
          "dynamodb:*",
          "apigateway:*",
          "logs:*",
          "s3:*",

          # Services added as the tutorial grows.
          "ec2:*",         # lesson 6: the VPC and everything in it
          "elasticache:*", # lesson 6: the cache
          "ssm:*",         # lesson 7: settings in Parameter Store
          "sqs:*",         # lesson 8: queues
          "sns:*",         # lesson 8: topics, for the email
          "events:*",      # lesson 8: EventBridge
          "pipes:*",       # lesson 8: EventBridge Pipes
          "firehose:*",    # lesson 9: the stream of product views

          # Lessons 10 and 11 deploy the recommendations service.
          "ecr:*",                  # Create the repository and push container images.
          "ecs:*",                  # Register task definitions and run the Fargate service.
          "elasticloadbalancing:*", # Route traffic through the shared load balancer.
          "autoscaling:*"           # Manage the EC2 instance group in lesson 11.
        ],
        "Resource" : "*"
      },
      {
        # Limit IAM access to roles, policies, and instance profiles whose names
        # start with aws-hands-on-.
        #
        # Without that limit, a role allowed iam:* could simply create itself an
        # administrator role and step around every other restriction here.
        #
        # iam:PassRole is the one that is easy to miss: creating a Lambda means
        # handing it an execution role, and AWS treats handing over a role as a
        # separate permission from creating one.
        "Sid" : "ManageTutorialIAM",
        "Effect" : "Allow",
        "Action" : [
          "iam:CreateRole",
          "iam:DeleteRole",
          "iam:GetRole",
          "iam:PassRole",
          "iam:TagRole",
          "iam:UntagRole",
          "iam:AttachRolePolicy",
          "iam:DetachRolePolicy",
          "iam:ListRolePolicies",
          "iam:ListAttachedRolePolicies",
          "iam:CreatePolicy",
          "iam:DeletePolicy",
          "iam:GetPolicy",
          "iam:GetPolicyVersion",
          "iam:CreatePolicyVersion",
          "iam:DeletePolicyVersion",
          "iam:ListPolicyVersions",
          "iam:TagPolicy",
          "iam:UntagPolicy",

          # An instance profile gives the Lesson 11 EC2 instances their IAM role.
          "iam:CreateInstanceProfile",
          "iam:DeleteInstanceProfile",
          "iam:GetInstanceProfile",
          "iam:AddRoleToInstanceProfile",
          "iam:RemoveRoleFromInstanceProfile",
          "iam:TagInstanceProfile",
          "iam:UntagInstanceProfile"
        ],
        "Resource" : [
          "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/aws-hands-on-*",
          "arn:aws:iam::${data.aws_caller_identity.current.account_id}:policy/aws-hands-on-*",
          "arn:aws:iam::${data.aws_caller_identity.current.account_id}:instance-profile/aws-hands-on-*"
        ]
      },
      {
        # AWS uses service-linked roles to let services manage resources on our behalf.
        # CI needs permission to trigger role creation the first time a service needs it.
        # These roles use AWS names, so list their exact ARNs here.
        "Sid" : "CreateServiceLinkedRoles",
        "Effect" : "Allow",
        "Action" : ["iam:CreateServiceLinkedRole"],
        "Resource" : [
          "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/aws-service-role/elasticache.amazonaws.com/AWSServiceRoleForElastiCache",
          "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/aws-service-role/ecs.amazonaws.com/AWSServiceRoleForECS",
          "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/aws-service-role/elasticloadbalancing.amazonaws.com/AWSServiceRoleForElasticLoadBalancing",
          "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/aws-service-role/autoscaling.amazonaws.com/AWSServiceRoleForAutoScaling"
        ]
      }
    ]
  })
}
