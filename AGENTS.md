# AGENTS.md

## What this repo is

Hands-on AWS learning — one numbered tutorial folder per topic (`01-`, `02-`, …). Each folder is self-contained with its own source code, deploy scripts, and notes.

`aws-skill-builder/` is the one unnumbered folder: my notes from AWS Skill Builder courses, with the courses' own sample code, kept to read, not to run. It has its own `AGENTS.md`. My real implementation of that coursework is `06-`.

## Resuming a session

For work on 06, read [docs/handover.md](06-online_store_product_catalog_api/docs/handover.md) before choosing the next step. It gives the current stopping point, last confirmed deployment and outstanding checks. [plan.md](06-online_store_product_catalog_api/docs/plan.md) records step progress and check results. This file defines the working rules.

[handover-prompt.txt](handover-prompt.txt) is the reusable prompt for opening a new agent. Keep it focused on where to read the current facts.

### When to update documentation

- Update `AGENTS.md` only when I agree on a lasting rule, preference or workflow change. Keep session progress out of it.
- Prepare a handover only when I say **“agent prepare handover”** or explicitly request one. At that time, read and follow [AGENTS_PREPARE_HANDOVER.md](AGENTS_PREPARE_HANDOVER.md). Do not read or run that checklist on ordinary prompts or automatically at session end.
- Update `docs/plan.md` when a step's status changes, with a brief result and the evidence for its check. Keep user-owned checks unticked until I confirm them.
- Keep a **Continue here** link at the top of [06's plan](06-online_store_product_catalog_api/docs/plan.md), pointing to a `current-step` anchor just above the active step. Whenever a step is checked off or the active step changes, update the link's description and move the anchor to the next step being worked on.
- Ordinary questions, explanations and prompts need no progress-document update. Do not copy the same progress report into all three files. Lesson notes, README wrap-ups and the dependency/query records below still get updated when their relevant work is done.

Before moving to another computer, I commit and push the work I want to carry over. A handover commit alone does not transfer uncommitted implementation or test changes. The next agent checks Git and the actual files against the handover, including any difference between local source and the last confirmed AWS deployment.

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
- I run `./build.sh` and every Terraform command myself here, including `init`, `validate` and `plan`. Give me the commands and the output to expect. `terraform fmt` and reading files are fine.
- Every Go test file has a `unit`, `integration` or `e2e` build tag. From `golang/`, run one group at a time: `go test -tags unit ./...`, `go test -tags integration ./...`, or `go test -tags e2e ./...`. Plain `go test ./...` runs no tests. Integration tests run in CI with DynamoDB Local and Valkey; end-to-end tests need the deployed API's `API_URL`.
- Every `go mod init`, `go get` and `go mod tidy` gets recorded in `docs/go-setup.md`.
- Dev only until phase 5. By default, destroy at the end of every session: the **destroy** button in Actions, or `terraform destroy` locally. An explicit continuation exception recorded in the handover takes precedence; do not require destruction between lessons while it applies. Deferred cleanup is not confirmed destruction.
- `providers.tf` has `profile` commented out, as in 05: CI runners have no named profile. Locally, `export AWS_PROFILE=developer` and `aws login --profile developer` before Terraform or the seed script. Do not uncomment it.
- Every CloudWatch Logs Insights query used on 06 goes in `docs/logs-insights.md`: one that has been run goes under "Queries I've used", with what it's for and the step it came from; one from "Queries to try" moves up once it has run (fixed if it needed fixing). When a log line gains, loses or renames a field, update that file's fields table and its queries in the same step. Check the file whenever a Logs Insights query comes up.
- What I learn goes in `docs/notes/`, one file per topic, its name starting with the lesson and module in `plan.md` it comes from (`06-2-vpc.md` = lesson 6, module 2). So far `05-1-testing.md`, `05-2-error-handling.md`, `06-1-s3.md`, `06-2-vpc.md`, `06-2-security-groups.md` and `06-2-caching.md`, plus `05-3-checklist.md`, lesson 5 as a list to go through on a new project. Notes are first person, easy to read, simple, but nothing from the lesson dropped. Each point says how it applies to 06 in Go.

### How a new lesson goes

1. I do the lesson on Skill Builder, then either paste its text, code and transcripts, or use the logged-in browser workflow described in `aws-skill-builder/AGENTS.md`. The course pages require my login, so plain web fetches do not work.
2. The course's code goes into `aws-skill-builder/` as read-only samples, following `aws-skill-builder/AGENTS.md`, and the course gets a row in `aws-skill-builder/README.md`. Course downloads land in `~/foxfiles/AWS Skill Builder Plans/`, not the repo root.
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
- **Prioritise human readability.** Write code so I can return months later and understand it without remembering the lesson or conversation. Apply this across all languages, including Go, Terraform, YAML and shell scripts. Use meaningful names, group related code and resources together, and put them in a logical reading order. Use whitespace, section headings and dividers where helpful. Prefer straightforward code over clever shortcuts. Keep comments short and explain decisions or relationships that are hard to see from the code alone.
- **Make diagrams self-contained.** Explain what each diagram shows, how it works and why it matters. Make the labels, arrows and colours easy to interpret. Leave out lesson and step references so I can understand the diagram months later without knowing the course or implementation history.
- **Choose the easiest layout to follow.** Prefer left-to-right diagrams for sequential workflows and timelines on landscape screens. Use a vertical layout when it makes hierarchies, nested resources or branching paths easier to follow. Avoid excessive width, crossed arrows and clipped labels.
- Do not write tutorial implementation code unless explicitly asked. Prefer reviewing the learner's work, explaining errors, and providing guidance. "Yes", "proceed" or "go ahead" on a plan confirms the direction, not permission to write a new file for me; only "write it", "fix", "do it" and the like are.

## Working with me

- I'm a software developer (about two years of Go, on and off) and newer to cloud. Explain the cloud *why* in plain words — IAM trust policies, OIDC, Terraform state, GitHub Actions job rules — don't assume it has clicked.
- New ideas in small doses. Lesson 5 had too many new things at once and was a steep learning curve. Keep each step to one or two new things, and give a short recap when an earlier idea comes back.
- One issue at a time. Explain it short and simple first, with the exact spot, then wait for a clear go-ahead before editing. A bare number or "next" after a list means "explain that one", not "apply it".
- Package reviews also go one file at a time. Review a small, straightforward type in one pass; take larger files one function, type or constant at a time.
- Keep plan instructions as actions to follow. Use simple first-person wording in learner notes, and avoid manual line wrapping in Markdown paragraphs and bullets.
- Code comments: short, plain words, step comments where they help. Complex comments confuse me more than they help.
- Go style: one action per line, a blank line between a call and its `if err != nil`, no `if x := …; cond` short forms, `// ----` dividers between functions.
- Testing in Go (fakes, interfaces for injection, functions as struct fields) is still hard for me. Prefer plain-data test doubles (a struct with an `error` field, or the in-memory repository) over closures, and label Arrange / Act / Assert the first time a pattern appears.
- When I say "give me a commit message", give the bare message and the files (see Git).

## Current progress

Read [the 06 handover](06-online_store_product_catalog_api/docs/handover.md) for where I left off and [the plan](06-online_store_product_catalog_api/docs/plan.md) for step checks and future lesson scope.
