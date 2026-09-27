# 06 — Online store's product catalog API: build plan

My own implementation of the online store's product catalog API from the Skill Builder *AWS Developer* learning plan, built lesson by lesson in Go, Terraform and GitHub Actions. The lessons themselves, with the course's own sample code (Python, CDK), stay in `aws-skill-builder/` to read. This folder is the real thing.

## How I work on it

- One small step at a time, and I check each one works before moving on.
- I run `./build.sh` and every `terraform apply`/`destroy` myself.
- **Destroy at the end of every session**, and apply again next time. Later phases add services that bill by the hour even when idle.
- **Dev only until phase 5**, where the course teaches multi-environment deployment.
- Code stays simple and easy to read. Only the few tests that earn their place, no coverage target.

**New** marks the parts I haven't done before. **Seen in 05** marks the parts I already did in `05-multi_lambda_crud_with_api_gateway`, so I can look back there if I get stuck.

## Layout

Follows `05`'s layout, kept smaller, and grows as the phases add things:

```text
06-online_store_product_catalog_api/
  golang/
    cmd/<name>/main.go        one small entrypoint per Lambda
    internal/api/             ProductHandler (one method per route) and the response helpers
    internal/models/          the Product struct
    internal/repository/      where products come from: in-memory for now
    internal/logging/         copied from 05: JSON logs for CloudWatch
    http/products.http        requests for trying the API by hand
    build.sh
  terraform/                  the infrastructure
  scripts/                    seed-products.sh: puts the three products into the table
  docs/                       this plan and my notes
```

---

## Phase 1 — Build an API

From the course: a serverless product catalog with Lambda, API Gateway and DynamoDB. Product endpoints, data validation and error handling, API keys, and the DynamoDB table design.

### Lesson 3 — Building your first serverless API

The course's version: [`aws-skill-builder/.../03-building_your_first_serverless_api`](../../aws-skill-builder/training/aws_developer/03-building_your_first_serverless_api/sample_code/).

```text
API Gateway (REST API, stage: dev)
  ├─ GET     /products            → query_products   (list, optional ?category=)
  ├─ POST    /products            → insert_product   (501 for now)
  ├─ OPTIONS /products            → options          (CORS preflight)
  ├─ GET     /products/{id}       → get_product
  ├─ PUT     /products/{id}       → update_product   (501 for now)
  └─ OPTIONS /products/{id}       → options
```

The data is an in-memory catalog, exactly as in the course. Real storage comes in a later lesson.

#### Part A — The handlers, on my machine only (no AWS)

- [x] **1. Skeleton.** Create `golang/`, run `go mod init`, and copy `internal/logging` from 05. Dependencies like `aws-lambda-go` get added in the step that first uses them.
  *Check:* `go build ./...` and `go vet ./...` run clean. *Seen in 05.*

- [x] **2. Product model and in-memory catalog.** The `Product` struct in `models`, and the course's three products (`prod_001`–`prod_003`) in `repository`, with `GetProduct`, `GetAllProducts` and `GetProductsByCategory`.
  *Check:* `go vet ./...` runs clean. *New:* the in-memory stand-in.

- [x] **3. Response and error helpers.** In `internal/api`: the Go version of the course's `create_response` — status code, JSON body, and the CORS headers on every response. No body means an empty string, which 204 needs later. Plus a small error helper, so every error has the course's shape: `{"error": "Product not found"}`.
  *Check:* `go vet ./...` runs clean. *New:* CORS headers.

- [x] **4. First handler: `get_product`.** The `Get` method on `ProductHandler`, and `cmd/get_product/main.go`. (05's `main()` → `run()` split comes back with DynamoDB, when startup can fail.) `GET /products/{id}` returns 400 when the id is missing, 404 when the product doesn't exist, and 200 with the product.
  *Check:* `go build ./...` runs clean. The real proof is the curl in step 9. *Seen in 05.*

- [x] **5. `build.sh`.** Compiles each handler in `cmd/` into its own `bootstrap` binary. Terraform zips the binary but never compiles it, so this always runs before an apply.
  *Check:* `./build.sh` produces `build/get_product/bootstrap`. *Seen in 05.*

#### Part B — Terraform, and deploy one endpoint

- [x] **6. Terraform base.** `providers.tf` (state in the shared S3 bucket), variables (including the stage name, `dev`), and the IAM role the Lambdas run as.
  *Check:* `terraform init` and `terraform plan` run clean. *Seen in 05.*

- [x] **7. The `get_product` Lambda.** Zip the binary and create the function (`provided.al2023`, handler `bootstrap`).
  *Check:* the plan shows one Lambda to create. *Seen in 05.*

- [x] **8. API Gateway for that one route.** REST API, the `/products` and `/products/{id}` resources, `GET` with a Lambda proxy integration, the invoke permission, the deployment, the `dev` stage, and the URL as an output.
  *Check:* the plan shows the API resources and a stage called `dev`. *Seen in 05.*

- [x] **9. First deploy.** `./build.sh`, then `terraform apply`.
  *Check:* `curl $API_URL/products/prod_001` returns the product, a bad id returns 404, and the URL ends in `/dev`.

#### Part C — The rest of the endpoints

Each step adds the handler in `golang/` and its Lambda and route in `terraform/`.

- [x] **10. `query_products`.** `GET /products` lists everything, and `?category=Electronics` filters.
  *Check:* both curls return the right products. *New:* query-string filtering.

- [x] **11. `options` and CORS preflight.** One Lambda, wired to `OPTIONS` on both resources.
  *Check:* `curl -X OPTIONS $API_URL/products -v` shows the CORS headers. *New.*

- [x] **12. `insert_product` and `update_product` as placeholders.** `POST` and `PUT` return 501 Not Implemented, exactly as the course does, until there's real storage.
  *Check:* both curls return 501. *New:* 501 as a deliberate "not built yet".

#### Part D — Finish the lesson

- [x] **13. Minimal tests.** Only:
  - the response helpers: CORS headers, the `{"error": ...}` shape, the empty body
  - `get_product`: 400, 404 and 200
  - the category filter

  They use the in-memory catalog as their data, so they need no fakes and no AWS.
  *Check:* `go test ./...` passes.

- [x] **14. Notes and clean-up.** A short `README.md` (what I built, what tripped me up), then `terraform destroy`.
  *Check:* the URL no longer answers.

### Lesson 4 — Adding data to your API

The course's version: [`aws-skill-builder/.../04-adding_data_to_your_api`](../../aws-skill-builder/training/aws_developer/04-adding_data_to_your_api/sample_code/).

Two modules: *DynamoDB Fundamentals* moves the reads to a real `Products` table, and *Implementing Data Operations* makes `POST` and `PUT` write to it, with validation. The in-memory catalog stays as test data.

#### Module 1 — DynamoDB Fundamentals

The reads (`GET /products`, `GET /products/{id}`) move from the in-memory catalog to a real `Products` table. Writes stay 501 until module 2.

Two of the module's Python topics don't carry over to Go: converting prices between `Decimal` and JSON (the Go SDK turns a `float64` into a DynamoDB number and back by itself), and boto3's "resource vs client" choice (the Go SDK only has a client). The three layers the module ends with — handlers, database operations, response helpers — are what 06 already has: `api`, `repository` and `api/response.go`.

##### Part A — Go, on my machine only

- [x] **1. The stored product.** The model becomes the product as the course stores it, done once for both modules: `title` instead of `name` (the course renames it because `name` is a reserved word in DynamoDB expressions), plus `description` and the four audit fields `created_at`, `created_by`, `updated_at`, `updated_by`. Add `dynamodbav` tags, and update the in-memory catalog and the tests.
  *Check:* `go test ./...` passes. *New:* DynamoDB reserved words.

- [x] **2. A small interface for the handlers.** `ProductHandler` depends on an interface with the three read methods, now taking a `ctx` and returning an `error`, since a database call can fail. The in-memory repository satisfies it, so the tests keep using it.
  *Check:* `go test ./...` passes. *New.*

- [x] **3. DynamoDB repository.** The DynamoDB client (from 05's `internal/db`) and a DynamoDB version of the three methods: `GetItem` by id, `Scan` for all products (as the course does — fine for three items, never for a real catalog), and `Query` on `category-index`. The table name comes from `PRODUCTS_TABLE`. Named `ProductRepository` (and the in-memory one `MemoryProductRepository`), so later tables can have their own, like `OrderRepository`.
  *Check:* `go vet ./...` runs clean. *Seen in 05; new:* querying a GSI.

- [x] **4. 500 for errors.** Now that a call can fail, 05's `fail` helper logs the real error and sends the caller a plain "Internal server error". (The course's own handler puts the exception text in the response; its demo warns against exactly that.) The `main()` → `run()` split comes back, because creating the client can fail at startup.
  *Check:* `go build ./...` runs clean. *Seen in 05.*

##### Part B — Terraform, and deploy

- [x] **5. Products table.** `aws-hands-on-06-dev-products` in Terraform: `id` (string) as the partition key, a `category-index` GSI on `category`, on-demand billing.
  *Check:* `terraform plan` shows the table and its index. *Seen in 05; new:* the GSI.

- [x] **6. Connect the Lambdas to the table.** `PRODUCTS_TABLE` as an environment variable, and read permissions (`GetItem`, `Query`, `Scan`) on the table *and* its indexes.
  *Check:* `terraform plan` shows the policy and the updated functions. *Seen in 05.*

- [x] **7. Seed script.** `scripts/seed-products.sh` puts the three products into the table. The table goes with every `destroy`, so this runs after every `apply`.
  *Check:* `aws dynamodb scan` shows three items.

- [x] **8. Deploy.** `./build.sh`, `terraform apply`, then the seed script.
  *Check:* the `GET` requests in `products.http` return the same products as in lesson 3 — now from DynamoDB, with `title`.

#### Module 2 — Implementing Data Operations

`POST` and `PUT` stop returning 501 and write to the table, with input validation. The reads were already done in module 1.

The course validates with Pydantic, a Python library. Go has no direct equivalent built in; for four fields, a plain `Validate` method is simpler to read than a validation library. The course's Powertools parser and its CDK stack have no counterpart here either: the Terraform from module 1 covers the table, and step 13 covers the permissions.

##### Part C — Writes, on my machine only

- [x] **9. Input and validation.** A `ProductInput` struct (`title`, `category`, `description`, `price`) and a `Validate` method returning one message per bad field, following the course's rules: title 1–200 characters, description 1–1000, price above zero, and category one of `Electronics`, `Audio`, `Computers`, `Accessories`, `Home`.
  The course's own seed data puts the mug in "Home Goods", which isn't in that list, so 06 re-seeds it as "Home".
  *Check:* `go vet ./...` runs clean. *New.*

- [x] **10. Real `POST`.** Parse the JSON body (400 if it isn't JSON), reject a client-sent `id` (400), validate (400 with the field messages), generate a UUID, fill in the audit fields — the user ARN from the request context, or `unknown` — and `PutItem` with `attribute_not_exists(id)`, so a clash gives 409 instead of an overwrite. Answer 201 with the stored product.
  *Check:* `go build ./...` runs clean. *Seen in 05; new:* the conditional write, and 201.

- [x] **11. Real `PUT`.** Validate the body, then `UpdateItem` with `SET` on the four fields plus `updated_at`/`updated_by`, and `attribute_exists(id)`, so a missing product gives 404 instead of being created. `ReturnValues: ALL_NEW` returns the product as stored, with 200. `created_at`/`created_by` are never touched.
  *Check:* `go build ./...` runs clean. *Seen in 05.*

- [x] **12. (Optional) Optimistic locking.** A `version` number on each product. `PUT` sends the version it read, and the update only succeeds if the product is still at that version; otherwise 409 "modified by another user". The course only describes this, and leaves it out of its own code.
  *Check:* two `PUT`s with the same old version: the second gets 409. *New.*

##### Part D — Terraform, deploy, and finish

- [x] **13. Least-privilege roles.** Split the one Lambda role in two, like the course's `grant_read_data` and `grant_read_write_data`: a read role (`GetItem`, `Query`, `Scan`) for the read Lambdas, and a read-write role (plus `PutItem`, `UpdateItem`) for `insert_product` and `update_product`.
  *Check:* `terraform plan` shows the two roles, and each function on the right one. *New:* a role per kind of Lambda.

- [x] **14. Deploy and try the writes.** `./build.sh`, `terraform apply`, the seed script, then new requests in `products.http`: a valid `POST` (201), the course's bad example (400 with four field messages), a `POST` with an `id` (400), a `PUT` with the current version (200), the same `PUT` again with the now-stale version (409), one with no version (400), one on a missing product (404), and a `GET` of the new product. The seed script gives every product `version: 1`.
  *Check:* every request answers as listed.

- [x] **15. Minimal tests.** Only the validation: a valid input passes, and the course's bad example fails on exactly four fields: title, category, description and price. (The course shows three, but its example leaves out description, which its own schema requires.)
  *Check:* `go test ./...` passes.

- [x] **16. Notes and clean-up.** Add lesson 4 to the README (what I built, what tripped me up), then `terraform destroy`.
  *Check:* the URL no longer answers.

### Interlude — A pipeline for 06

Not a course lesson: every other tutorial here has its own workflow, and on a real job CI comes first, not last. So 06 gets one now, shaped like 05's and 02b's. Every push checks the code and runs `terraform plan` with the read-only role; applying and destroying are manual buttons on `main`, with the apply role. Phase 5 then extends it rather than starting from nothing.

- [x] **1. No named profile.** Remove `profile = "developer"` from `providers.tf` (as 05 did), and the `AWS_PROFILE` export from `seed-products.sh`: CI runners have no named profile, so both would fail there. Locally, `export AWS_PROFILE=developer` before Terraform or the seed script instead.
  *Check:* with the export, `terraform plan` still works locally. *Seen in 05.*

- [x] **2. Workflow and the test job.** `.github/workflows/06-online_store_product_catalog_api.yaml`, running on every push that touches the 06 folder or the workflow itself (a `paths:` filter): `go vet`, `go test` and `./build.sh`.
  *Check:* a push shows a green run in the Actions tab. *Seen in 05.*

- [x] **3. The plan job.** On every push too: `terraform fmt -check`, `init`, `validate` and `plan`, with the read-only OIDC role. It builds the binaries first, because `archive_file` zips them during `plan`.
  *Check:* the job's plan output matches what I see locally. *Seen in 05.*

- [x] **4. The apply button.** A `workflow_dispatch` with a choice of **apply** or **destroy**. **apply**: build, `terraform apply`, then the seed script, with the apply role, on `main` only. Before the first run, check the apply role's policy in `00-setup/github-oidc` covers every 06 resource: IAM names starting `aws-hands-on-`, DynamoDB, Lambda, API Gateway and logs.
  *Check:* after the button, the `GET` requests in `products.http` answer. *Seen in 02b.*

- [ ] **5. Smoke test.** At the end of the apply job, a few real requests to the deployed API: `GET /products` and `GET /products/prod_001` must answer 200 (`curl --fail`), with a few retries for the seconds API Gateway needs after a deploy. If they don't, the job goes red — so "Apply complete" can't hide a broken API, like a Lambda without permission to read the table.
  *Check:* a normal run is green; with the `PRODUCTS_TABLE` variable briefly removed from `lambda.tf`, the job goes red. *New.*

- [x] **6. The destroy button.** **destroy**: `terraform destroy` with the apply role — the end-of-session clean-up without a terminal.
  *Check:* the URL no longer answers. *Seen in 02b.*

- [x] **7. Notes.** A short pipeline section in the README, and the places that still say "pipeline in phase 5": the root `README.md` and the 06 section of `AGENTS.md`.
  *Check:* nothing in the repo still describes 06 without a pipeline.

### Lesson 5 — Testing and error handling

The course's *Testing and Error Handling*, two modules. What I learnt from module 1 is in [`notes/testing.md`](./notes/testing.md). The course's Python code is in `aws-skill-builder/training/aws_developer/05-testing_and_error_handling/`.

#### Module 1 — Unit Testing Lambda Functions

**Proposed, not agreed yet.** Still to decide: is this the right plan, and who writes Part A. The suggestion is that I write Part A, directing Claude the way the course's AI demo does: I name the cases, Claude writes the tests, I review them with the three questions from the notes. Claude writes and explains Part B.

##### Part A — Unit tests, on my machine only

- [ ] **1. Event helpers.** Small functions in the handler tests that build a request, the Go version of the course's event factory: `getEvent(id)`, `postEvent(body)`, `putEvent(id, body)`, `queryEvent(category)`.
  *Check:* the existing `Get` tests use them and still pass. *New.*

- [ ] **2. `Insert` tests.** 201 with a new id and `version` 1; 400 on the course's bad example, and the catalog is unchanged (the Go version of `assert_not_called`).
  *Check:* `go test ./...` passes.

- [ ] **3. `Update` tests.** 200 with the version bumped; 404 for a missing product; 409 on a stale version; 400 without a version.
  *Check:* `go test ./...` passes.

- [ ] **4. `Query` tests.** All products; one category; `[]` for an unknown category.
  *Check:* `go test ./...` passes.

- [ ] **5. CORS on every answer.** One table-driven test: the CORS headers are on 200, 201, 400, 404 and 409, not only on success. A header missing on errors breaks a browser.
  *Check:* `go test ./...` passes. *New.*

- [ ] **6. Validation as a table.** The course's lists of valid and invalid products, each case run with `t.Run`, Go's version of `subTest`.
  *Check:* `go test -v` names each case. *New.*

- [ ] **7. The 500 path.** A small `brokenStore` whose methods all return an error. The handler must answer 500 with the generic message, never the real error. A plain struct, not a mock library.
  *Check:* `go test ./...` passes. *New.*

- [ ] **8. Coverage report.** `go test -coverprofile=cover.out ./...`, then `go tool cover -html=cover.out` to see which lines no test reaches. `cover.out` goes in `.gitignore`.
  *Check:* the missing lines make sense, and I know why each is untested. *New.*

##### Part B — Integration tests against DynamoDB Local

- [ ] **9. DynamoDB Local.** Amazon's Docker image, and tests for the real `ProductRepository`: the insert and update conditions, the version check, the `category-index` query. The test creates the table with the same keys and index as `dynamodb.tf`. Behind a build tag, so plain `go test` stays fast: `go test -tags integration ./...`.
  *Check:* with DynamoDB Local running, the integration tests pass; with a typo in a condition expression, they fail. *New.*

- [ ] **10. In CI.** DynamoDB Local as a *service container* in the `test` job, and the integration tests as one more step.
  *Check:* the `test` job shows the integration step green. *New.*

Left out on purpose:
- **SAM CLI:** built around SAM templates; 06 is Terraform.
- **flake8/mypy:** the compiler, `go vet` and `gofmt` already cover them.
- **`patch.dict(os.environ)`:** Go's `t.Setenv`, not needed, because the table name is passed into `NewProductRepository`.

#### Module 2 — Error Handling and Resilience

Not started: waiting for the lesson text. The course's summary says it covers error patterns that give customers useful feedback, dead-letter queues, and Lambda Destinations for failed runs.

### Later in phase 1

- Basic API security with API keys.

### Resources from the course's setup

Each gets added here, in Terraform, when its lesson arrives.

| Resource | Used by later lessons for |
|---|---|
| `Products` table | the product catalog (lesson 4) |
| `Customers` table | data masking |
| `Orders` table | authorization |
| `AnalyticsEvents` table | event-driven workflows |
| `CustomerAnalytics` table | role assumption |
| `online-store-assets` bucket | assets and product images |

---

## Phase 2 — Add complexity

Product images (S3), caching (ElastiCache for Valkey), CloudFront, SQS, SNS, EventBridge, Kinesis, and Lambda layers and concurrency. Several of these bill by the hour: destroy after every session.

## Phase 3 — Expand your toolkit

The API in containers (ECS on Fargate) and on EC2 behind a load balancer, resiliency patterns, and integration tests with mocking.

## Phase 4 — Security

Cognito, IAM roles for access control, Secrets Manager, KMS encryption, and audit logging.

## Phase 5 — Infrastructure & deployment

The course uses AWS CDK and CodePipeline. I do the same ideas with Terraform and GitHub Actions, and the course's CDK code stays in the lesson notes to read:

- Build on the pipeline from the interlude after lesson 4.
- Dev and prod as separate environments, and promoting from one to the other.
- Blue-green deployments.

## Phase 6 — Operations

CloudWatch dashboards and alarms, X-Ray and OpenTelemetry tracing, and cost optimisation.
