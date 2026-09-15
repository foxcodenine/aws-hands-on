#!/usr/bin/env bash
set -euo pipefail

# A role needs two things: WHO can use it, and WHAT it can do.
# This script sets the WHO first, then the WHAT.
#
# Every command below ends with --profile developer. That says who is typing:
# my own IAM user, using the access key in ~/.aws/credentials. Not the Lambda.

# WHO. "Principal" is the who, and here it is the Lambda service - not me.
# So this file says: Lambda is allowed to use this role.
cat > lambda-trust-policy.json << 'EOF'
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
EOF

# Make the role and hand it the WHO file at the same time.
# A role cannot be created without one, so this is not a separate step.
aws iam create-role \
  --role-name lambda-basic-execution \
  --assume-role-policy-document file://lambda-trust-policy.json \
  --profile developer

# WHAT. This policy lets the role write logs to CloudWatch.
# Without it the function still runs, but it saves no logs.
# I did not write this policy. The "aws" in the ARN below means AWS made it.
aws iam attach-role-policy \
  --role-name lambda-basic-execution \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole \
  --profile developer

# AWS kept its own copy of the WHO file, so this one is finished.
# Deleting it changes nothing on the role.
rm lambda-trust-policy.json
