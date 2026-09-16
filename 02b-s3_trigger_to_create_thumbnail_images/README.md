# 02b — S3 Trigger to Create Thumbnail Images

A follow-up to 02a: same idea (S3 upload → Lambda), but this time the Lambda
resizes the image and writes a thumbnail to a second bucket.

Tutorial: [Using an Amazon S3 trigger to create thumbnail images](https://docs.aws.amazon.com/lambda/latest/dg/with-s3-tutorial.html)

## What I am building

```text
image upload → source bucket → Lambda (resize) → resized bucket
```

## Project structure

- `01-create_s3_buckets/terraform/` — creates the two buckets, then hands them
  off with a `removed` block so I can manage them by hand in the console
  tutorials below
- `02-python/` — Python Lambda, from the console
- `03-node/` — Node.js Lambda, from the console
- `04-golang/` — Go Lambda, source only — no console step this time
- `05-terraform/` — imports the same two buckets back into state, builds and
  deploys the Go Lambda, and wires up the S3 trigger

## Status

- [x] Buckets created in Terraform (`aws-hands-on-<account-id>-source` and
      `...-source-resized`), then dropped from state with `removed` —
      practice for the `import` I'll need later
- [x] Python version — Pillow, tested via console then a real upload
- [x] Node version — sharp, tested via console then a real upload
- [x] Go version — full Terraform config in `05-terraform` that imports the
      same two buckets back into state, builds/zips the binary, and deploys
      the function; tested with a real upload
- [x] GitHub Actions pipeline (`.github/workflows/02b-…yaml`) — manual
      `workflow_dispatch` on `main`, reusing tutorial 05's OIDC roles. Pick
      `apply` (test → build → apply) or `destroy`
- [ ] Push trigger and a smoke test — see [next steps](docs/next-steps.md)

## What tripped me up

- **`No module named 'PIL'`** — Pillow isn't in the Lambda Python runtime.
  Had to install it into a `package/` folder and zip it in alongside the
  code, matching AWS's own packaging steps.
- **`cannot import name '_imaging' from 'PIL'`** — the zip had Pillow, but
  built for a different Python version than the function's runtime. Pillow's
  compiled part is tied to a specific Python version and CPU architecture, so
  both have to match the function's settings exactly.
- **`Configurations overlap`** adding the Node trigger — deleting the Python
  Lambda doesn't remove the S3 event notification pointing at it. That's a
  separate setting on the bucket; had to delete it by hand before adding the
  new one.
- **`PermanentRedirect` in Node** — the S3 client was hardcoded to
  `us-east-1`, but the bucket lives in `eu-west-1`. Fixed by matching the
  region.
- **`destroy` denied on `s3:PutBucketNotification` / `s3:DeleteBucket`** — the
  GitHub Actions apply role (`aws-hands-on-github-actions-apply`) only had
  `lambda:*`, `dynamodb:*`, `apigateway:*`, `logs:*` on the tutorial
  resources. 02b was the first tutorial whose apply role has to touch S3
  buckets directly, so the gap had never been hit. Fixed by adding an `s3:*`
  statement scoped to the `aws-hands-on-*` bucket name prefix in
  `00-setup/github-oidc/terraform/iam-apply.tf`.
- **`BucketNotEmpty` on destroy** — both buckets were left at Terraform's
  `force_destroy = false` default from the generated import file. Set to
  `true` on both, matching 02a's bucket.
