# AGENTS.md

## What this repo is

Hands-on AWS learning — one numbered tutorial folder per topic (`01-`, `02-`, …). Each folder is self-contained with its own source code, deploy scripts, and notes.

`aws-skill-builder/` is the one unnumbered folder: my notes from AWS Skill Builder courses, with the courses' own sample code, kept to read, not to run. It has its own `AGENTS.md`. My real implementation of that coursework is `06-`.

## Resuming a session

For work on 06, read [docs/handover.md](06-online_store_product_catalog_api/docs/handover.md) before choosing the next step. It records the current code, decisions, validation results and checks still waiting for me. [plan.md](06-online_store_product_catalog_api/docs/plan.md) remains the record of step checks; this file defines the working rules.

[handover-prompt.txt](handover-prompt.txt) is the reusable prompt for opening a new agent. Update the handover and "Where I left off" when the stopping point changes; keep the prompt focused on where to read the current facts.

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
- Built one small step at a time. By default the assistant writes the code — an exception to the Preferences rule below — and explains each step. Keep it simple and follow 05's layout. But I choose per lesson: I wrote the CI interlude myself with guidance (explain the step, I write it, the assistant reviews), and I may do the same for other parts. When `plan.md` says who writes a part, follow it.
- In 06, once a step is explained, "do it" or "proceed" means the assistant writes it. If I write a step myself, review it instead of rewriting it.
- The assistant ticks a step in `plan.md` when its *Check* passes. A *Check* that's mine (reading code, looking at test output, a `terraform plan`, a deploy) stays unticked until I say I've done it.
- I run every Terraform command myself here, including `init`, `validate` and `plan`. Give me the commands and the output to expect. `terraform fmt` and reading files are fine.
- Every Go test file has a `unit`, `integration` or `e2e` build tag. From `golang/`, run one group at a time: `go test -tags unit ./...`, `go test -tags integration ./...`, or `go test -tags e2e ./...`. Plain `go test ./...` runs no tests. Integration tests run in CI with DynamoDB Local and Valkey; end-to-end tests need the deployed API's `API_URL`.
- Every `go mod init`, `go get` and `go mod tidy` gets recorded in `docs/go-setup.md`.
- Dev only until phase 5. Destroy at the end of every session: the **destroy** button in Actions, or `terraform destroy` locally.
- `providers.tf` has `profile` commented out, as in 05: CI runners have no named profile. Locally, `export AWS_PROFILE=developer` before Terraform or the seed script. Do not uncomment it.
- Every CloudWatch Logs Insights query used on 06 goes in `docs/logs-insights.md`: one that has been run goes under "Queries I've used", with what it's for and the step it came from; one from "Queries to try" moves up once it has run (fixed if it needed fixing). When a log line gains, loses or renames a field, update that file's fields table and its queries in the same step. Check the file whenever a Logs Insights query comes up.
- What I learn goes in `docs/notes/`, one file per topic, its name starting with the lesson and module in `plan.md` it comes from (`06-2-vpc.md` = lesson 6, module 2). So far `05-1-testing.md`, `05-2-error-handling.md`, `06-1-s3.md`, `06-2-vpc.md`, `06-2-security-groups.md` and `06-2-caching.md`, plus `05-3-checklist.md`, lesson 5 as a list to go through on a new project. Notes are first person, easy to read, simple, but nothing from the lesson dropped. Each point says how it applies to 06 in Go.

### How a new lesson goes

1. I do the lesson on Skill Builder, then either paste its text, code and transcripts, or use the logged-in browser workflow described in `aws-skill-builder/AGENTS.md`. The course pages require my login, so plain web fetches do not work.
2. The course's code goes into `aws-skill-builder/` as read-only samples, following `aws-skill-builder/AGENTS.md`, and the course gets a row in `aws-skill-builder/README.md`.
3. The assistant proposes the lesson as small steps in `plan.md`, mapped from Python/CDK to Go/Terraform/GitHub Actions, with a *Check* for each and **New** / **Seen in 05** marks. A step that would touch more than 3 files or bring more than two new ideas is split into sub-steps (`6a`, `6b`, …) up front, each built, checked and committed on its own - it's easier to follow and understand than many files at once. One identical change across many files can stay one sub-step. I agree it before anything is built.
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
- No `Co-Authored-By` or other author or session attribution lines,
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

## Where I left off (2026-11-08)

Update this section at the end of each session.

- **Session handover (2026-11-08):** module 2's steps 1a, 1b, 2, 3a and 3b are committed in `3508397`, `cf04c58`, `d3f3860`, `8171f10` and `060d921`. Before step 4, the worktree was clean and the branch was five commits ahead of `origin/main`. Step 4's repository change, repository and handler tests, package README edits and progress documentation remain uncommitted until I commit them. The prior application implementation is in `c61460b`; runtime results and reviewed notes are in `5e9a6d4`. Read [the handover](06-online_store_product_catalog_api/docs/handover.md), then use [handover-prompt.txt](handover-prompt.txt) to open a new session.
- **Latest work — module 2, step 4 (2026-11-08):** after an explanation, I authorized timeout-to-503 handling. `isTemporary` replaces `isThrottled` in all six DynamoDB repository methods, recognizing wrapped context deadlines, HTTP/network timeouts and AWS timeout codes alongside throttling. These map to `ErrUnavailable`, using the existing 503 response; other unexpected errors remain 500. Classifier tests, thirty repository mapping cases and two GET handler timeout cases passed with the build and full unit suite. The expired-request test makes no HTTP attempt. Review the classifier and one repository method before explaining step 5's user-run deployed test. I said I thought module 1's step 6 was complete in the other session, but the local README and plan still record wrap-up and cleanup pending; successful destruction is not explicitly confirmed. Keep that checkbox open until reconciled. Module 1's runtime checks are complete; do not repeat them or the deployment repair. No Terraform or AWS commands were run. Keep `/hands-on/06/<stage>` and the plain settings/defaults design.
- **Go implementation through step 3b:** all seven repository-using Lambda entrypoints pass `CONFIG_PATH` to `NewStore(ctx, tableName, cacheEndpoint, configPath)`; `options` needs no repository. With Valkey connected, startup selects plain `settings.Defaults()` for an empty path, or prepares an SSM client and `settings.Refresher` for a set path. Settings load only on reads; startup and writers do not fetch them. Prior `go build ./...` and unit tests with race detection passed. I confirmed all eight `./build.sh` builds with Go 1.26.5 on 2026-10-31, so step 3b is ticked. Keep defaults as a plain `Settings` value; do not restore the old API from checkpoint `6fa708c`. Pause for understanding between parts.
- **Package reviews:** these also continue one file at a time. `internal/storage`, `internal/models` and `internal/db` are reviewed, each with a short package README. Storage has simpler comments, two Content-Type helpers, `URLLifetime` for the link duration, and signing-failure unit tests. Models has clearer comments and five added validation cases: zero price, title lengths 200/201 and description lengths 1000/1001; its unit tests passed locally. Review a small, straightforward type in one pass; take larger files one function/type/constant at a time. Tests use explicit `unit`, `integration` and `e2e` tags, with the workflow and docs updated. The full unit suite passed locally with race checks and coverage before the models review; the rebuilt settings' integration and e2e checks still need confirmed runs.
- **06:** lessons 3–6 were previously built and tested. The user confirmed the corrected lesson 7 configuration applied successfully on 2026-11-05. Treat the stack as user-reported deployed; the assistant has not independently inspected AWS. The user still destroys the dev stack at session end.
- **Lesson 6, *Scaling with Data Storage*, is built** (2026-10-09): module 1, S3 for product images (presigned URLs, the S3 trigger saving `image_key` on the product); module 2, caching (cache-aside code tested against a Valkey service container in CI, then the VPC, two private subnets, a DynamoDB gateway endpoint, security groups, ElastiCache Serverless for Valkey, and the Lambdas inside the VPC). Checked for real: the cache's own counts matched the log lines, 7 hits and 15 misses. What I built and what tripped me up are in the README; notes in `docs/notes/06-1-s3.md`, `06-2-vpc.md`, `06-2-security-groups.md` and `06-2-caching.md`.
- **Lesson 5** (testing in three tiers, the error shape, 503 on throttling) and the CI interlude are done and ticked; the details are in `plan.md` and the README. I skipped its "what tripped me up" list: nearly everything was new, so keep fewer new things per step.
- **Lesson 7, *Advanced Lambda Patterns*:** step 0 and module 1 steps 1–5 are checked. Module 1 step 6 notes/cleanup remains unchecked pending confirmation. Module 2 steps 1a–4 are implemented and checked: build and unit tests passed for step 4 on 2026-11-08. Next is step 5's user-run deployed timeout test, then the decision table, notes and cleanup. No circuit breaker.
- **Then lessons 8 and 9, also proposed, not agreed yet.** Lesson 8: the photo trigger through a queue (S3 → SQS → Lambda) with a dead-letter queue and partial batch responses; then a "Product Changed" event from the DynamoDB save itself (Streams + EventBridge Pipes), a custom bus with a catch-all log, and a rule that emails me through SNS. No SNS topic in module 1 (decided 2026-10-04). Lesson 9: `GET /products/{id}` sends a `product_view` to a Firehose stream into S3, then a Go transform Lambda drops end-to-end test views (`X-Traffic-Source: e2e`), fails broken records into `errors/`, and adds the product's name and category. What isn't built, and why, is under "Not built, and why" in each lesson.
- **Doing the course ahead of the build** (since 2026-10-03): courses 07 to 12 are read and planned (through Chrome). Weekends I do the course on Skill Builder; weekdays I build, in lesson order. The assistant writes the 06 steps; I'll say if I want to write one myself.
- **Course 10, *Containerized Applications*** (2026-10-10), the start of phase 3: samples in `aws-skill-builder/`, planned as lesson 10 in `plan.md`. **Scope agreed** (2026-10-10): the full build, CI included, as a container on purpose though the feature would fit Lambda; the steps and the three choices are still proposed, to be agreed on the day lesson 10 starts. A small Go recommendations service (`GET /recommendations/{id}`) in a container on ECS Fargate behind a load balancer, 2 tasks in the private subnets, a NAT gateway for their way out. **One platform at a time** (agreed 2026-10-11): a variable `recommendations_platform` (`none`, `fargate`, `ec2`, default `none`) picks which is built, each platform its own Terraform module (`terraform/modules/recommendations-fargate/` and `-ec2/`), with the NAT and load balancer only built while one is on, and a dropdown on the apply button. It's in 33 small steps (1–24, some split), each with a **why**, because I found this lesson hard; the plan starts with the lesson in plain words. Three choices to agree first: the ECR repository in its own `terraform/registry/` kept between sessions, the NAT gateway rather than public IPs, and a new image tag every time (never `:latest`). About $0.10/h while up.
- **Course 11, *Building APIs on Amazon EC2*** (2026-10-10): samples in `aws-skill-builder/`, planned as lesson 11 in `plan.md`. **Scope agreed** (2026-10-11): the full build, CI included, though the store doesn't need EC2; the steps and choices are still proposed. Lesson 10's recommendations program again, same Go code, now on 2 `t3.micro` instances in an Auto Scaling group (private subnets, a Go binary from an S3 bucket in `terraform/registry/`, started by systemd from user data), behind lesson 10's load balancer on port 80, built when the switch is `ec2` (never with Fargate up). Session Manager only, no SSH. Choices to agree, including keeping `/health` shallow although the course argues for a deep check (the trade-off is written out). About $0.10/h. Its last step: choose the switch's default, Fargate or EC2.
- **Course 12, *Integration and Advanced Testing*** (2026-10-11): samples in `aws-skill-builder/`, planned as lesson 12 in `plan.md`, scope and steps **proposed, not agreed yet**. Small on purpose, because lesson 5 already built most of it. What's new: tflint and Checkov in the plan job, a coverage floor in the test job, and a k6 load test by hand (baseline, then stress), read with all three of the tech talk's tools: CloudWatch metrics, Logs Insights, and X-Ray (tried on one Lambda in the console first, then switched on in Terraform for the Lambdas and API Gateway; X-Ray inside the Go code waits for phase 6's OpenTelemetry). All three are read in the console (the paths are in step 9); Terraform only switches X-Ray on. Three choices to agree (k6, Checkov, load test by hand). Its event-driven tests are noted under lessons 8 and 9, to look at when those are agreed.
- **A gap found 2026-10-11, noted in lesson 12's step 2b:** the Lambdas' log groups aren't in Terraform. Lambda makes `/aws/lambda/<name>` itself, so they never expire and survive the destroy button; lessons 3 to 6's should still be in the account (not checked yet: `aws logs describe-log-groups --log-group-name-prefix /aws/lambda/`). The fix is an `aws_cloudwatch_log_group` per function with a retention period, after deleting or importing the old ones. Until then they're free to look at with Logs Insights, and CloudWatch keeps lesson 6's metrics for 15 months.
- **Next on Skill Builder:** course 13. Course downloads land in `~/foxfiles/AWS Skill Builder Plans/`, not the repo root. Courses 10 to 12's downloads there are read and can be deleted.
- **A showcase frontend, an idea for later** (2026-10-11): Vue 3, TypeScript, Vite and Vitest, written by the assistant, to show off the backend (products, photos and uploads, recommendations). Built after the whole course, so it shows the finished backend with Cognito's login from the start. Noted in `plan.md` under "After the course — A showcase frontend", with what it needs on the AWS side (S3 and CloudFront, CORS, HTTPS to the load balancer through CloudFront).
- **"After the course"** at the end of `plan.md` holds what the course mentions but never builds: API keys, the change-history listener, and others.
- **Optional tidy, not planned:** the editor suggests Go 1.26's `errors.AsType` for the `ConditionalCheckFailedException` checks in `internal/repository/product_repo.go`. A style hint, not a bug.
- **Before starting:** `git status` and `git pull` on the other machine. Before any Terraform: `export AWS_PROFILE=developer` and `aws login --profile developer`.
- Separately, before 06 I was revising the older tutorials in folder order (01, 02a and 02b done). That's paused, not finished.
