# AGENTS.md — aws-skill-builder

Notes from my [AWS Skill Builder](https://skillbuilder.aws/learn) courses, with the courses' own sample code, kept to **read, not to run**. My real implementation of the AWS Developer plan, in Go and Terraform, is `../06-online_store_product_catalog_api/`.

What to do when I paste a new lesson (samples here, then a plan and the build in 06) is in `../AGENTS.md`, under "How a new lesson goes". Where I left off is at the end of that file.

The repo-wide rules in `../AGENTS.md` still apply here: never run `git commit`/`push`, never run `terraform apply`/`destroy`, and propose commit messages as bare text with no `Co-Authored-By`/`Claude-Session` lines. This file only adds what is specific to this folder.

## Layout

- `docs/notes/` — setup notes (AWS CLI, Python venv, SDK installs), `01-` prefixed
- `training/<learning_plan>/<NN>-<course_title>/` — one folder per learning plan (snake_case, unnumbered), holding its courses numbered in the order I started them
- `README.md` — the course list and what's in each. It is the one place for course status, so check it rather than assuming.

## Sample code

- One `sample_code/` folder per course, with a numbered subfolder per module (`01-lambda_functions_and_api_gateway_basics/`, …).
- Files are numbered `01-`, `02-`… in the lesson's order. When one snippet defines the same function twice, split it into separate files; `02a`/`02b`/`02c` for variations on one idea.
- Keep the course's code exactly as taught: no added logic, no fixes, no DynamoDB wiring the lesson didn't show. Short `#` comments only where they help understanding; docstrings become `#` comments.
- Course pages are behind a login. I paste the lesson text or screenshots; don't try to fetch them. If a tab or section's code isn't in what I pasted, say so rather than guess.

## Working rules

- Only read-only `aws` calls from you (`describe`, `list`, `get`, `sts get-caller-identity`).
- Region is `eu-west-1`, not the course's default `us-east-1`. Profile is `developer`.
- Login is `aws login --profile developer` (temporary credentials). `UnrecognizedClientException` or `InvalidAccessKeyId` usually means the session expired or the profile wasn't selected: `source scripts/00-env.sh` (it has to be sourced, not executed).
- Python packages go in a `.venv` (Ubuntu blocks `pip` on the system Python), never `--break-system-packages`. boto3 also needs `pip install "botocore[crt]"` to read `aws login` credentials.

## Course 01's scripts and Terraform

Course 01 created five DynamoDB tables and an S3 bucket with the CLI (`scripts/`), then adopted them into Terraform with `import` blocks and `-generate-config-out` (`terraform/`). They were destroyed on 2026-09-24. The code stays as a record of that setup and as a reference for the table shapes — don't run or apply it. `06` rebuilds each resource when its lesson needs it.

## Docs

- Notes in `docs/notes/` use one section per command: a short title, a one-line comment, the command in a code block, and `<!-- --------------------------------------------------------------- -->` between sections.
- Diagrams are SVG files in the course's `docs/`.
