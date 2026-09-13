# Step 2: Deploy with Terraform in `05-terraform`

Same job as `02a`'s `terraform/main.tf` — bucket(s), policy, role, function,
trigger, all in one config. Two things are different here: the buckets
already exist, so this config has to reclaim them instead of creating them,
and the function writes to a second bucket instead of just reading from one.

## 1. Import the two existing buckets

`01-create_s3_buckets` created `aws-hands-on-725211237961-source` and
`aws-hands-on-725211237961-source-resized`, then dropped them from state on
purpose with `removed {}` blocks. This is where they come back.

Terraform 1.5+'s `import {}` block is the way to do this now, instead of the
older `terraform import <addr> <id>` CLI command — write the blocks, then let
Terraform generate the resource config for you rather than hand-writing a
bare resource first:

```hcl
import {
  to = aws_s3_bucket.source
  id = "aws-hands-on-725211237961-source"
}

import {
  to = aws_s3_bucket.source-resized
  id = "aws-hands-on-725211237961-source-resized"
}
```

```bash
terraform plan -generate-config-out=generated-s3_bucket.tf
terraform apply
```

`-generate-config-out` writes a `generated-s3_bucket.tf` with the resource
blocks it inferred from the real buckets. Only the bucket resource itself
comes in this way — nothing about it beyond what the provider reads back
(tags, versioning, `force_destroy` defaulting to `false`) is inferred, and
nothing else in this config depends on the import beyond having something to
point `aws_lambda_permission` and `aws_s3_bucket_notification` at later. The
`import {}` blocks are one-time and safe to leave — Terraform skips them once
a resource is already in state — but tidiest to delete them once you've
folded the generated config into `main.tf`.

## 2. Build the Go binary

`04-golang`'s entrypoint is `cmd/app/main.go`, not a flat `main.go` like the
other Go lambdas in this repo — the build command's source path and output
location both need adjusting:

```bash
cd 04-golang
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ../05-terraform/bootstrap ./cmd/app
```

Same rule as everywhere else in this repo: Terraform zips the binary but
never compiles it. Build first, `terraform apply` second — skip the build
and Terraform re-zips whatever `bootstrap` was already sitting there,
reports "No changes", and ships nothing.

## 3. Zip it

Same `data "archive_file"` data source as `02a` — point `source_file` at the
`bootstrap` binary from step 2.

## 4. Policy — two actions this time, not one

`02a`'s policy only needed `s3:GetObject` + `s3:ListBucket` — read-only, one
bucket. This function writes too:

- `s3:GetObject` on the **source** bucket ARN — to download the upload that
  triggered it
- `s3:PutObject` on the **resized** bucket ARN — to write the thumbnail back
- the same `logs:*` statement as `02a`, for CloudWatch

Two different bucket ARNs in the `Resource` list this time, not one.

## 5. Role

Same shape as `02a`'s `aws_iam_role` — the trust policy (who can assume it:
`lambda.amazonaws.com`) doesn't change between lessons, only the name.

## 6. Attach

`aws_iam_role_policy_attachment`, linking the role from step 5 to the policy
from step 4. Same as `02a`.

## 7. Create the function

`aws_lambda_function` pointed at the zip from step 3: `handler = "bootstrap"`,
`runtime = "provided.al2023"`, `role` = the role's ARN from step 5.

## 8. Configure the trigger

`aws_lambda_permission` (allow `s3.amazonaws.com` to invoke — `source_arn` is
the **source** bucket only, since the resized bucket never triggers
anything) plus `aws_s3_bucket_notification` on the source bucket. Same
`depends_on` as `02a`, so the permission exists before the notification
tries to use it.

## 9. Test

`terraform apply`, then a real upload to the source bucket — no
Terraform-managed `aws_s3_object` needed here, unlike `02a`, since real test
images already exist from the Python and Node testing. Confirm a
`resized-*` object shows up in the `-resized` bucket; if it doesn't, check
CloudWatch logs before anything else.
