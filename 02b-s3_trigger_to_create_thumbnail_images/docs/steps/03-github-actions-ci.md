# Step 3: CI with GitHub Actions

`05-multi_lambda_crud_with_api_gateway` already has a working pipeline —
`.github/workflows/05-multi_lambda_crud_with_api_gateway.yaml`. This step
builds the same kind of thing for `02b`, one layer at a time, starting with
the layer that needs the least trust: running the Go tests on every push,
with no AWS involved at all.

## 1. A new workflow file

`.github/workflows/02b-s3_trigger_to_create_thumbnail_images.yaml` — the
naming convention this repo already uses, one file per tutorial.

The trigger needs two things, same shape as 05's:

- `push`, with a `paths:` filter scoped to
  `02b-s3_trigger_to_create_thumbnail_images/04-golang/**` and the workflow
  file itself. Without the filter, every push to *any* tutorial in the repo
  would fire this job.
- `workflow_dispatch`, so it can also be run by hand from the Actions tab.

## 2. One job: run the Go tests

Just three real things need to happen: get the code, get Go, run the tests.
`04-golang`'s module doesn't live at the repo root, so two things need
pointing at it explicitly:

- the job's working directory (`defaults.run.working-directory` or a
  `working-directory:` per step) — otherwise every `go` command runs from
  the repo root and finds no module.
- `actions/setup-go`'s `cache-dependency-path` — its dependency cache looks
  for `go.mod` at the repo root by default. 05 hit this already: without
  pointing it at the real `go.mod`, the cache silently misses every run and
  the AWS SDK gets re-downloaded from scratch each time. Same fix applies
  here (`go-version-file` too, so it's not hardcoding a Go version).

After that: `go vet ./...`, then `go test ./...`. `04-golang` already has
real tests in `internal/handlers/handler_test.go` using a fake S3 client —
nothing new needs writing there, this step is purely about running what
already exists, automatically, on every push.

## 3. What's deliberately not here yet

No AWS credentials and no Terraform in this job — which is exactly why it's
safe to let it run unattended on every push, unlike the layers still to come:

- A `terraform-plan` job, using the existing read-only OIDC role
  (`aws-hands-on-github-actions`) — safe to run on every push too, since
  `plan` never changes anything.
- A `terraform-apply` job, gated to manual `workflow_dispatch` on `main`
  only, using the write OIDC role (`aws-hands-on-github-actions-apply`) —
  mirrors 05's `if: github.ref == 'refs/heads/main' && github.event_name ==
  'workflow_dispatch'` guard.
- A smoke-test job, unique to this tutorial: after `apply`, upload a real
  image to the source bucket and poll the resized bucket until the output
  shows up (or a timeout is hit), then clean up both test objects. 05 has no
  equivalent of this — it's the automated version of the manual test from
  step 2, and the kind of check that would have caught the Lambda timeout
  bug from that step without needing to find it by hand.

## 4. Test it

Push a trivial change touching `04-golang/**`, or use the Actions tab's
"Run workflow" button, and confirm the job goes green.
