# AGENTS.md

## What this repo is

Hands-on AWS learning — one numbered tutorial folder per topic (`01-`, `02-`, …). Each folder is self-contained with its own source code, deploy scripts, and notes.

`aws-skill-builder/` is the one unnumbered folder: my notes from AWS Skill Builder courses, with the courses' own sample code, kept to read, not to run. It has its own `AGENTS.md`. My real implementation of that coursework is `06-`.

## Conventions

- Folders are numbered in order, `01-` to `06-` so far; the next one is `07-`.
- `README.md` stays at the tutorial root.
- Tutorial docs live in `docs/`, unnumbered by default.
- `docs/steps/` with `01-` prefixes is only for a walkthrough that must be followed in order — the reader has to do step 01 before step 02.
- A number in `docs/` itself is a weaker claim: it records the order I worked through them, not an order the reader must follow. Use it for a set of write-ups covering the same ground different ways (e.g. the same tutorial in Python, then Node, then Go). Reference notes and one-off alternatives stay unnumbered.
- Number prefixes are always `01-`, never `01_`.
- Runnable scripts go in `scripts/`, not in `docs/`.
- Source code sits at the top level of its runtime folder (e.g. `golang/main.go`).
- Terraform configuration sits in a `terraform/` subdirectory inside the relevant tutorial.

## AWS / tooling notes

- Go Lambdas use the `provided.al2023` runtime. Build: `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap main.go`, zip the `bootstrap` binary, set handler to `bootstrap`.
- AWS CLI profile in use: `developer`.
- Terraform uses the `developer` AWS profile and must not commit state files, `.terraform/`, plans, or local `.tfvars` files.
- All state lives in S3 (`aws-hands-on-tfstate-<account-id>`, `use_lockfile = true`) — every tutorial and both `00-setup/` folders. `00-setup/remote-state-aws-buket` creates that bucket and keeps its own state in it, which only matters when bootstrapping a fresh account or tearing everything down; the ordering for both is commented in its `provider.tf`.
- The state bucket is protected two ways: `prevent_destroy` in the Terraform config, and a bucket policy denying `s3:DeleteBucket`. Both have to be removed by hand before it can ever be deleted.
- 05's `terraform/providers.tf` has `profile` commented out on purpose: CI runners have no named profile. Do not uncomment it.
- **Terraform zips Go binaries but never compiles them.** Deploying by hand is always `./build.sh` then `terraform apply`, in that order. Skip the build and Terraform re-zips the old binary, sees an unchanged `source_code_hash`, reports "No changes" and ships nothing — a deploy that looks successful and is not.
- **Never run `terraform apply` or `terraform destroy`.** Same rule as git: I run those myself, against my own AWS account. Explain what a change will do and let me apply it. Read-only commands (`terraform plan`, `state list`, `state show`, and read-only `aws ... describe/list/get` calls for debugging) are fine without asking.
- Invoking Lambda via CLI requires `--cli-binary-format raw-in-base64-out` for raw JSON payloads.
- IAM execution role: `lambda-basic-execution` with `AWSLambdaBasicExecutionRole` attached.

## CI/CD

- Workflows live in `.github/workflows/`, one file per tutorial, each with a `paths:` filter so it only runs for its own folder.
- **Deploying tutorial 05 is manual** — the `workflow_dispatch` button on `main`. A push runs build, validate and plan only, and never changes AWS. The apply job builds the Go binaries and runs `terraform apply -auto-approve` in the same job — that pairing is deliberate, since Terraform zips the binaries but never compiles them.
- Auth is OIDC — no AWS keys in the repo. Two roles, both in `00-setup/github-oidc/`: `aws-hands-on-github-actions` (read-only, any branch, used by plan) and `aws-hands-on-github-actions-apply` (write, `refs/heads/main` only).
- The pipeline is documented in `05-multi_lambda_crud_with_api_gateway/README.md` — the four jobs, the IAM roles, and the supporting setup. OIDC itself is explained in `00-setup/github-oidc/README.md`.
- What is still planned: `05-multi_lambda_crud_with_api_gateway/docs/next-steps.md`. That file is to-do only; finished work moves into the README.
- `02b-s3_trigger_to_create_thumbnail_images` also has a workflow, reusing the same two OIDC roles. It's still in progress — see `02b-s3_trigger_to_create_thumbnail_images/docs/next-steps.md`.
- `06-online_store_product_catalog_api` has a workflow too, same two roles: test and plan on push; apply (build, apply, seed, end-to-end tests) and destroy are `workflow_dispatch` choices on `main`. Documented in its README.

## 06 — Online store's product catalog API

- My real implementation of the Skill Builder *AWS Developer* plan, in Go and Terraform, with its own GitHub Actions workflow. The course notes and the course's own code stay in `aws-skill-builder/`. The plan and progress live in `06-online_store_product_catalog_api/docs/plan.md`.
- Built one small step at a time. By default Claude writes the code — an exception to the Preferences rule below — and explains each step. Keep it simple and follow 05's layout. But I choose per lesson: I wrote the CI interlude myself with Claude guiding (explain the step, I write it, Claude reviews), and I may do the same for other parts. When `plan.md` says who writes a part, follow it.
- In 06, once a step is explained, "do it" or "proceed" means Claude writes it. If I write a step myself, review it instead of rewriting it.
- Claude ticks a step in `plan.md` when its *Check* passes. A *Check* that's mine (reading code, looking at test output, a `terraform plan`, a deploy) stays unticked until I say I've done it.
- I run every Terraform command myself here, including `init`, `validate` and `plan`. Give me the commands and the output to expect. `terraform fmt` and reading files are fine.
- Every `go mod init`, `go get` and `go mod tidy` gets recorded in `docs/go-setup.md`.
- Dev only until phase 5. Destroy at the end of every session: the **destroy** button in Actions, or `terraform destroy` locally.
- `providers.tf` has `profile` commented out, as in 05: CI runners have no named profile. Locally, `export AWS_PROFILE=developer` before Terraform or the seed script. Do not uncomment it.
- Every CloudWatch Logs Insights query used on 06 goes in `docs/logs-insights.md`: one that has been run goes under "Queries I've used", with what it's for and the step it came from; one from "Queries to try" moves up once it has run (fixed if it needed fixing). When a log line gains, loses or renames a field, update that file's fields table and its queries in the same step. Check the file whenever a Logs Insights query comes up.
- What I learn goes in `docs/notes/`, one file per topic, its name starting with the lesson and module in `plan.md` it comes from (`06-2-vpc.md` = lesson 6, module 2). So far `05-1-testing.md`, `05-2-error-handling.md`, `06-1-s3.md`, `06-2-vpc.md`, `06-2-security-groups.md` and `06-2-caching.md`, plus `05-3-checklist.md`, lesson 5 as a list to go through on a new project. Notes are first person, easy to read, simple, but nothing from the lesson dropped. Each point says how it applies to 06 in Go.

### How a new lesson goes

1. I do the lesson on Skill Builder, then either paste its text, code and transcripts, or let Claude read it through Claude in Chrome (the pages are behind my login, so plain web fetches don't work). The Chrome way is in `aws-skill-builder/AGENTS.md`.
2. The course's code goes into `aws-skill-builder/` as read-only samples, following `aws-skill-builder/AGENTS.md`, and the course gets a row in `aws-skill-builder/README.md`.
3. Claude proposes the lesson as small steps in `plan.md`, mapped from Python/CDK to Go/Terraform/GitHub Actions, with a *Check* for each and **New** / **Seen in 05** marks. A step that would touch more than 3 files or bring more than two new ideas is split into sub-steps (`6a`, `6b`, …) up front, each built, checked and committed on its own - it's easier to follow and understand than many files at once. One identical change across many files can stay one sub-step. I agree it before anything is built.
4. We build it one step at a time; I deploy with the apply button (or by hand) and test it.
5. At the end: the README gets what I built and what tripped me up, notes go in `docs/notes/`, and I destroy.

## Git

- **Never run `git commit`, `git push`, or create branches.** I do all of that
  myself. Propose the commits instead: a one-line message plus the files that
  belong in each, and I will run them.
- Give the message as **bare text**, not wrapped in a `git commit -m "…"`
  command. I paste it into my own `-m '…'`, so a full command ends up nested
  inside the quotes and becomes the commit message.
- When I ask for the commands instead, give `git add <files>` and
  `git commit -m '…'` in single quotes, or double quotes when the message has
  an apostrophe. Still never run them.
- No `Co-Authored-By` or `Claude-Session` (or any other attribution) lines,
  ever — not in the proposed message, not added by any tool. This is a
  learning repo of my own work; a tool is not a co-author.

## Preferences

- Docs written from a first-person learner perspective (what I built, what I learnt, what tripped me up).
- Keep READMEs short — this is a learning repo, not a product.
- No unnecessary comments in code; only add one when the why is non-obvious.
- Do not write tutorial implementation code unless explicitly asked. Prefer reviewing the learner's work, explaining errors, and providing guidance. "Yes", "proceed" or "go ahead" on a plan confirms the direction, not permission to write a new file for me; only "write it", "fix", "do it" and the like are.

## Working with me

- I'm a software developer (about two years of Go, on and off) and newer to cloud. Explain the cloud *why* in plain words — IAM trust policies, OIDC, Terraform state, GitHub Actions job rules — don't assume it has clicked.
- New ideas in small doses. Lesson 5 had too many new things at once and was a steep learning curve. Keep each step to one or two new things, and give a short recap when an earlier idea comes back.
- One issue at a time. Explain it short and simple first, with the exact spot, then wait for a clear go-ahead before editing. A bare number or "next" after a list means "explain that one", not "apply it".
- Code comments: short, plain words, step comments where they help. Complex comments confuse me more than they help.
- Go style: one action per line, a blank line between a call and its `if err != nil`, no `if x := …; cond` short forms, `// ----` dividers between functions.
- Testing in Go (fakes, interfaces for injection, functions as struct fields) is still hard for me. Prefer plain-data test doubles (a struct with an `error` field, or the in-memory repository) over closures, and label Arrange / Act / Assert the first time a pattern appears.
- When I say "give me a commit message", give the bare message and the files (see Git).

## Where I left off (2026-10-02)

Update this section at the end of each session.

- **06:** phase 1, lessons 3, 4 and 5 are done, deployed, tested and destroyed. The stack is **destroyed** (the destroy button, 2026-10-02).
- **Lesson 5, *Testing and Error Handling*, is built** (all 23 steps in `plan.md`):
  - *Testing, three tiers:* unit tests (`go test ./...`, locally and on every push); integration tests of the real `ProductRepository` against DynamoDB Local (`-tags integration`, GitHub Actions only, a service container); end-to-end tests in Go in `golang/e2e/` (`-tags e2e`, run by the apply job against the deployed API). The bash smoke test is gone; step 12 became Go instead of `scripts/e2e-test.sh`.
  - *Error handling:* every error answers `{"error": {"code", "message", "request_id"}}`, validation problems as `details`; 503 `service_unavailable` when DynamoDB is still throttling after the SDK's retries (`ErrUnavailable`, `isThrottled`); `request_id` on every log line, `op` and `id` on ERROR lines; every Lambda has `timeout = 10`.
  - Checked for real: a 404's `request_id` was found with one Logs Insights query.
  - I skipped a "what tripped me up" list for lesson 5: nearly everything in it was new, and the learning curve was steep. Pace the next lesson with fewer new things per step.
- **The interlude's last check is done** (2026-10-03): with `PRODUCTS_TABLE` commented out the end-to-end tests went red, and green again once it was back. Every step in `plan.md` up to lesson 5 is ticked.
- **Next: lesson 6, *Scaling with Data Storage*** (phase 2): module 1 is S3 for product images (10 steps), module 2 is caching (12 steps, in two halves: half 1 is the code tested against a Valkey service container in CI, no AWS cost; half 2 is the VPC and the real cache). Both modules' samples are in `aws-skill-builder/`; the steps are in `plan.md`, proposed, not agreed yet. Step 0, before the lesson, is mine: `ec2:*`, `elasticache:*`, `ssm:*`, `sqs:*`, `sns:*`, `events:*`, `pipes:*`, `firehose:*` and ElastiCache's service-linked role for the CI apply role in `00-setup/github-oidc`.
- **Doing the course ahead of the build** (since 2026-10-03): course 07, *Advanced Lambda Patterns*, is in progress on Skill Builder. Module 1 (layers and Parameter Store) is planned as lesson 7, module 1 in `plan.md`, proposed: no layers, since Go doesn't need them (explained in the plan); two cache settings in Parameter Store, read with the Go SDK and kept for 5 minutes. Module 2 (circuit breakers and retries) is planned as lesson 7, module 2, proposed: **no circuit breaker** (decided 2026-10-03, as in lesson 5), and instead explicit SDK retry settings, a 2-second limit per attempt, a deadline 1 second before Lambda's, timeouts answering 503, and a written table of the decisions. What isn't built is listed with the reason under "Not built, and why". I build on weekdays, in lesson order. Claude writes them; I'll say if I want to write a step myself.
- **Course 08, *Adding Asynchronous Processing*, module 1 (queues and topics)** is planned as lesson 8, module 1, proposed: the photo trigger goes through a queue (S3 → SQS → Lambda) with a dead-letter queue and partial batch responses. **No SNS topic yet** (decided 2026-10-04): it waits for module 2's event-driven way, and if module 2 doesn't use SNS, SNS is built there. Module 2 (event-driven architecture) is planned as lesson 8, module 2, proposed: a "Product Changed" event made from the DynamoDB save itself (Streams + EventBridge Pipes, not the API calling EventBridge, so no event is lost), a custom bus with a catch-all log, and a rule that emails me through SNS. The change-history listener waits in "After the course". Both modules were read through Chrome, not pasted.
- **Course 09, *Real-time Data Streaming*** (2026-10-04): both modules' samples are in `aws-skill-builder/`, read through Chrome. Planned as lesson 9 in `plan.md`, scope and steps **proposed, not agreed yet**: `GET /products/{id}` sends a `product_view` event to a Firehose stream that writes gzipped JSON lines to an S3 bucket (module 1; a failed send never fails the request), then a Go transform Lambda in the stream that drops end-to-end test views (marked by an `X-Traffic-Source: e2e` header), fails broken records into `errors/`, and adds the product's name and category (module 2). No Kinesis Data Streams, Redshift, OpenSearch or SNS fanout, with the reasons under "Not built, and why".
- **API keys moved** to "After the course — things it mentions but never builds", at the end of `plan.md`: no phase 1 lesson taught them. The DLQ for the S3 trigger is listed there too, now planned in lesson 8.
- **Optional tidy, not planned:** the editor suggests Go 1.26's `errors.AsType` for the two `ConditionalCheckFailedException` checks in `internal/repository/product_repo.go`. A style hint, not a bug.
- **Before starting:** `git status` and `git pull` on the other machine. Before any Terraform: `export AWS_PROFILE=developer` and `aws login --profile developer`.
- Separately, before 06 I was revising the older tutorials in folder order (01, 02a and 02b done). That's paused, not finished.
