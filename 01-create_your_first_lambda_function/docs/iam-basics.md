# IAM in plain terms

I wrote this because the words **user**, **group**, **role**, and **policy** kept
blurring together. This explanation only uses resources created in tutorial 01.

There are two different actors in this tutorial:

1. **Me** — I use the AWS CLI to create and deploy the Lambda function.
2. **The Lambda function** — AWS runs it later, after I have finished deploying.

Both actors need permission, but they do not use the same AWS identity.

```text
Me deploying                         Lambda running

IAM user: developer                  IAM role: lambda-basic-execution
        │                                      │
        ▼                                      ▼
May create the function              May write its CloudWatch logs
```

Understanding that these are two separate actors is the key to this tutorial.

## A note about the step numbers

The `docs/steps/` directory contains two walkthrough files:

- `steps/01` means `steps/01-deploy-lambda-from-aws-dashboard.md`.
- `steps/02` means `steps/02-create-a-new-user.md`.

The `steps/02` file also contains headings named **Step 1** to **Step 4**. In
this document, a path such as `steps/02` means the file, while bold text such as
**Step 3** means a heading inside that file.

## The basic IAM idea

IAM answers two questions:

```text
Who or what is making the request?   → user or role
What is it allowed to do?            → policy
```

A permissions policy is a list of permissions. It does nothing by itself. AWS
only uses those permissions after the policy is attached to a user, group, or
role. Roles also have a different policy called a **trust policy**, which is
explained later.

The four words used in this tutorial are:

| Word | Simple meaning | Tutorial 01 example |
|---|---|---|
| **User** | A long-lived identity, usually for a person | `developer` |
| **Group** | A way to give the same policies to several users | `developers` |
| **Role** | An identity that a service or user temporarily assumes | `lambda-basic-execution` |
| **Policy** | A document listing allowed or denied actions | `AWSLambdaBasicExecutionRole` |

The rest of this document explains each one and then joins them together.

## Policy: a list of permissions

A policy says:

```text
Effect     Allow or deny?
Action     Which AWS operations?
Resource   Which AWS resources?
```

For example, the custom policy in `steps/02` allows IAM operations such as:

```json
{
  "Effect": "Allow",
  "Action": ["iam:CreateRole", "iam:AttachRolePolicy", "iam:PassRole", "..."],
  "Resource": "*"
}
```

There are two kinds of managed policy in this tutorial.

### AWS-managed policy

AWS writes and maintains it. It already exists, so I only attach it. Its ARN
does not contain my account number:

```text
arn:aws:iam::aws:policy/AWSLambda_FullAccess
```

In **Step 1** of `steps/02`, I attach five AWS-managed policies to the
`developers` group. Each policy takes one `attach-group-policy` command.

### Customer-managed policy

I write and maintain it inside my AWS account. Its ARN contains my account
number:

```text
arn:aws:iam::<account-id>:policy/LambdaRoleManagement
```

The custom `LambdaRoleManagement` policy needs three actions:

```text
Write its JSON file → create the policy in AWS → attach it to the group
```

These are separate actions:

- In **Step 2**, the JSON file only exists on my computer. It grants nothing.
- In **Step 3**, `create-policy` sends the document to AWS. The policy now
  exists and has an ARN.
- In **Step 4**, I attach the policy to the `developers` group. The group now
  receives those permissions.

The group ends up with six policies: five AWS-managed policies and one
customer-managed policy.

## User: my permanent AWS identity

`developer` is the IAM user I use from my computer.

It has an access key and secret access key stored in my local AWS credentials.
Those are long-lived credentials: they keep working until I deactivate or
delete them. That is why they must be kept private.

Every command containing this option uses that identity:

```bash
--profile developer
```

The profile tells the AWS CLI which local credentials to use. It does not refer
to the Lambda function or its execution role.

## Group: a reusable set of permissions for users

`developers` is an IAM group. I attach policies to the group and add the
`developer` user to it. The user then receives the group's permissions.

If I create another user later, I can add that user to the same group instead
of attaching all six policies again.

A group has important limits:

- A group can contain users only.
- A group cannot contain another group.
- A group cannot be attached to a role.
- A group has no credentials and cannot log in.
- A group is not an identity that AWS services can assume.

It is only a convenient way to give several users the same policies.

## Role: an identity that is borrowed temporarily

`lambda-basic-execution` is an IAM role. Unlike the `developer` user, it has no
password and no permanent access keys.

Another AWS service or identity **assumes** a role. AWS then provides temporary
credentials for that role. In this tutorial, the Lambda service assumes the
role whenever it runs my function.

Useful wording to remember:

- A user **joins** a group.
- A service or user **assumes** a role.
- A policy is **attached** to a user, group, or role.
- A policy is not an identity.

## A role needs two different policy types

This is the part I found most confusing. A role needs answers to two different
questions:

```text
Trust policy         WHO may assume this role?
Permissions policy   WHAT may the role do after it is assumed?
```

Both belong to the same role, but they have different jobs.

### 1. Trust policy: who can use the role?

`scripts/01-create-execution-role.sh` creates this trust policy:

```json
{
  "Effect": "Allow",
  "Principal": { "Service": "lambda.amazonaws.com" },
  "Action": "sts:AssumeRole"
}
```

Read it as a sentence:

> The AWS Lambda service is allowed to assume this role.

`Principal` identifies **who** is trusted. `sts:AssumeRole` is the action of
temporarily using the role.

The script passes this document to `create-role` using
`--assume-role-policy-document`. A role cannot be created without a trust
policy.

The `Principal` field also appears later in resource policies, such as bucket
policies, because those policies also need to say who they apply to. It does
not appear in a normal permissions policy attached to an identity.

If the role does not trust Lambda, Lambda cannot assume it and cannot use it.

### 2. Permissions policy: what can the role do?

The same script attaches this AWS-managed policy to the role:

```bash
aws iam attach-role-policy \
  --role-name lambda-basic-execution \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole
```

`AWSLambdaBasicExecutionRole` allows the running function to write logs to
CloudWatch.

If the trust policy exists but this permissions policy is missing, Lambda can
assume the role, but the function cannot save its logs.

The complete role therefore looks like this:

```text
role: lambda-basic-execution
  │
  ├─ Trust policy
  │    Lambda is allowed to assume the role
  │
  └─ Permissions policy: AWSLambdaBasicExecutionRole
       The role is allowed to write CloudWatch logs
```

I create the role while using `--profile developer`, but that does not make me
the trusted service. It only means my `developer` user is making the
`create-role` request.

## The two complete permission chains

### Chain 1: I deploy the function

```text
Me at the terminal
  └─ AWS CLI profile: developer
       └─ IAM user: developer
            └─ Member of group: developers
                 └─ Six attached policies
                      └─ I may create Lambdas and supporting AWS resources
```

This chain uses my long-lived local access keys.

### Chain 2: AWS runs the function

```text
AWS Lambda service
  └─ Trust policy allows Lambda to assume the role
       └─ IAM role: lambda-basic-execution
            └─ AWSLambdaBasicExecutionRole policy
                 └─ The function may write CloudWatch logs
```

This chain uses temporary role credentials. It can run later without me being
logged in or using my local AWS profile.

## Where the two chains meet

They meet when I create the function in
`scripts/02-create-lambda-function.sh`:

```bash
ROLE_ARN=$(aws iam get-role \
  --role-name lambda-basic-execution \
  --query 'Role.Arn' \
  --profile developer)

aws lambda create-function \
  --role "$ROLE_ARN" \
  --profile developer
```

Using my `developer` identity, I tell Lambda which execution role the function
must use when it runs.

This is why the custom `LambdaRoleManagement` policy includes `iam:PassRole`.
Giving a role to an AWS service is called **passing the role**, and AWS checks
that I have permission to do it.

This is an important security boundary. Without `iam:PassRole`, somebody who
could create a Lambda function might attach a more powerful role to it and use
the function to gain those extra permissions.

## Why the AWS console appeared simpler

In `steps/01-deploy-lambda-from-aws-dashboard.md`, I selected **Create a new
role with basic Lambda permissions**.

The console then created the execution role, created its trust relationship,
and attached the basic logging policy for me. The IAM work still happened; the
console simply hid the individual operations.

The CLI path makes each operation visible:

```text
Create trust policy
  → create role
  → attach permissions policy
  → read role ARN
  → pass role ARN when creating the Lambda function
```

## Commands for checking the setup

When a command is denied, I first check which identity AWS is seeing:

```bash
aws sts get-caller-identity --profile developer
```

I can inspect the other parts with:

```bash
# Policies attached to my group
aws iam list-attached-group-policies \
  --group-name developers \
  --profile developer

# The role and its trust policy
aws iam get-role \
  --role-name lambda-basic-execution \
  --profile developer

# Permissions policies attached to the role
aws iam list-attached-role-policies \
  --role-name lambda-basic-execution \
  --profile developer
```

## The main lesson

```text
First identify WHO is making the request.
Then find the POLICY that says WHAT that identity may do.
```
