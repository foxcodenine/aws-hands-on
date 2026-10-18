# 06 — Online store's product catalog API: build plan

My own implementation of the online store's product catalog API from the Skill Builder *AWS Developer* learning plan, built lesson by lesson in Go, Terraform and GitHub Actions. The lessons themselves, with the course's own sample code (Python, CDK), stay in `aws-skill-builder/` to read. This folder is the real thing.

## How I work on it

- One small step at a time, and I check each one works before moving on.
- I run `./build.sh` and every `terraform apply`/`destroy` myself.
- **Destroy at the end of every session**, and apply again next time. Later phases add services that bill by the hour even when idle.
- **Dev only until phase 5**, where the course teaches multi-environment deployment.
- Code stays simple and easy to read. Tests cover every handler path, and a coverage report shows what's left untested. No fixed target.

**New** marks the parts I haven't done before. **Seen in 05** marks the parts I already did in `05-multi_lambda_crud_with_api_gateway`, so I can look back there if I get stuck.

## Layout

Follows `05`'s layout, kept smaller, and grows as the phases add things:

```text
06-online_store_product_catalog_api/
  golang/
    cmd/<name>/main.go        one small entrypoint per Lambda
    internal/api/             ProductHandler and ImageHandler (one method per route), and the response helpers
    internal/models/          the Product struct, and the input rules
    internal/repository/      DynamoDB, plus an in-memory copy for the unit tests
    internal/db/              the DynamoDB client
    internal/logging/         copied from 05: JSON logs for CloudWatch
    e2e/                      end-to-end tests against the deployed API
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
  *Check:* `go test -tags unit ./...` passes.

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
  *Check:* `go test -tags unit ./...` passes. *New:* DynamoDB reserved words.

- [x] **2. A small interface for the handlers.** `ProductHandler` depends on an interface with the three read methods, now taking a `ctx` and returning an `error`, since a database call can fail. The in-memory repository satisfies it, so the tests keep using it.
  *Check:* `go test -tags unit ./...` passes. *New.*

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
  *Check:* `go test -tags unit ./...` passes.

- [x] **16. Notes and clean-up.** Add lesson 4 to the README (what I built, what tripped me up), then `terraform destroy`.
  *Check:* the URL no longer answers.

### Interlude — A pipeline for 06

Not a course lesson: every other tutorial here has its own workflow, and on a real job CI comes first, not last. So 06 gets one now, shaped like 05's and 02b's. Every push checks the code and runs `terraform plan` with the read-only role; applying and destroying are manual buttons on `main`, with the apply role. Phase 5 then extends it rather than starting from nothing.

- [x] **1. No named profile.** Remove `profile = "developer"` from `providers.tf` (as 05 did), and the `AWS_PROFILE` export from `seed-products.sh`: CI runners have no named profile, so both would fail there. Locally, `export AWS_PROFILE=developer` before Terraform or the seed script instead.
  *Check:* with the export, `terraform plan` still works locally. *Seen in 05.*

- [x] **2. Workflow and the test job.** `.github/workflows/06-online_store_product_catalog_api.yaml`, running on every push that touches the 06 folder or the workflow itself (a `paths:` filter): `go vet -tags unit ./...`, `go test -tags unit ./...` and `./build.sh`.
  *Check:* a push shows a green run in the Actions tab. *Seen in 05.*

- [x] **3. The plan job.** On every push too: `terraform fmt -check`, `init`, `validate` and `plan`, with the read-only OIDC role. It builds the binaries first, because `archive_file` zips them during `plan`.
  *Check:* the job's plan output matches what I see locally. *Seen in 05.*

- [x] **4. The apply button.** A `workflow_dispatch` with a choice of **apply** or **destroy**. **apply**: build, `terraform apply`, then the seed script, with the apply role, on `main` only. Before the first run, check the apply role's policy in `00-setup/github-oidc` covers every 06 resource: IAM names starting `aws-hands-on-`, DynamoDB, Lambda, API Gateway and logs.
  *Check:* after the button, the `GET` requests in `products.http` answer. *Seen in 02b.*

- [x] **5. Smoke test.** At the end of the apply job, a few real requests to the deployed API: `GET /products` and `GET /products/prod_001` must answer 200 (`curl --fail`), with a few retries for the seconds API Gateway needs after a deploy. If they don't, the job goes red — so "Apply complete" can't hide a broken API, like a Lambda without permission to read the table. Lesson 5 replaced the `curl` lines with the Go end-to-end tests (steps 11–12), so the job's step is now called **End-to-end tests**.
  *Check:* a normal run is green; with the `PRODUCTS_TABLE` variable briefly removed from `lambda.tf`, the job goes red. *New.* Done with the end-to-end tests: without the variable the Lambdas fail at startup, API Gateway answers 502, and the first `GET /products` fails after about 30 seconds of retries. Green again once the variable was back.

- [x] **6. The destroy button.** **destroy**: `terraform destroy` with the apply role — the end-of-session clean-up without a terminal.
  *Check:* the URL no longer answers. *Seen in 02b.*

- [x] **7. Notes.** A short pipeline section in the README, and the places that still say "pipeline in phase 5": the root `README.md` and the 06 section of `AGENTS.md`.
  *Check:* nothing in the repo still describes 06 without a pipeline.

### Lesson 5 — Testing and error handling

The course's *Testing and Error Handling*, two modules. What I learnt is in [`notes/05-1-testing.md`](./notes/05-1-testing.md) and [`notes/05-2-error-handling.md`](./notes/05-2-error-handling.md). The course's Python code is in `aws-skill-builder/training/aws_developer/05-testing_and_error_handling/`.

**Done, 2026-10-02:** all 23 steps, deployed, checked for real, and destroyed. Both modules as a list to go through on a new project: [`notes/05-3-checklist.md`](./notes/05-3-checklist.md).

#### Module 1 — Testing, in three tiers

The testing pyramid from the course: many fast tests at the bottom, a few slow ones at the top. Each tier runs at a different stage:

| Tier | Tests | Runs where | Runs when |
|---|---|---|---|
| **Unit** | my Go logic, with the in-memory catalog instead of DynamoDB | my PC and GitHub Actions | `go test -tags unit ./...`, and every push |
| **Integration** | the real DynamoDB code, against DynamoDB Local | GitHub Actions only | every push |
| **End-to-end** | the deployed API, through API Gateway | GitHub Actions only | after every apply |

So locally I only ever run the unit tests. Nothing needs Docker on my machines. Each test file has a `unit`, `integration` or `e2e` tag; I pass that tag to choose one tier. A plain `go test ./...` runs no tests.

##### Unit tests

Check coverage at any point with `go test -tags unit ./... -race -cover`, run from `golang/`.

The aim is more coverage where unit tests make sense, not 100% everywhere:

| Package | Now | Aim |
|---|---|---|
| `internal/api` | 22.5% | high: every handler path |
| `internal/repository`, in-memory catalog | 7% | decent: the insert and update rules |
| `internal/models` | 100% | the same, reshaped into a table |
| `internal/repository`, DynamoDB code | 0% | left to the integration tests |
| `cmd/*`, `internal/db`, `internal/logging` | 0% | left alone: a few lines of setup, proven by the end-to-end tests |

The unit tests check status codes and the success bodies, and only lightly check error messages. Module 2 changes the error body's shape, so this way they won't need rewriting.

###### `internal/api` — high: every handler path

- [x] **1. Event helpers.** Small functions in the handler tests that build a request, the Go version of the course's event factory: `getEvent(id)`, `postEvent(body)`, `putEvent(id, body)`, `queryEvent(category)`.
  *Check:* the existing `Get` tests use them and still pass. *New.*

- [x] **2. `Insert` tests.** 201 with a new id and `version` 1; 400 on the course's bad example, and the catalog is unchanged (the Go version of `assert_not_called`).
  *Check:* `go test -tags unit ./...` passes.

- [x] **3. `Update` tests.** 200 with the version bumped; 404 for a missing product; 409 on a stale version; 400 without a version.
  *Check:* `go test -tags unit ./...` passes.

- [x] **4. `Query` tests.** All products; one category; `[]` for an unknown category.
  *Check:* `go test -tags unit ./...` passes.

- [x] **5. CORS on every answer.** One table-driven test: the CORS headers are on 200, 201, 400, 404 and 409, not only on success. A header missing on errors breaks a browser.
  *Check:* `go test -tags unit ./...` passes. *New.*

- [x] **7. The 500 path.** A small `brokenStore` whose methods all return an error. The handler must answer 500 with the generic message, never the real error. A plain struct, not a mock library.
  *Check:* `go test -tags unit ./...` passes. *New.*

###### `internal/repository`, in-memory catalog — decent: the insert and update rules

No dedicated step: steps 2 and 3 already exercise `InsertProduct` and `UpdateProduct` through the handler, since the handler tests use the in-memory catalog as their data.

###### `internal/models` — 100%, reshaped into a table

- [x] **6. Validation as a table.** `Validate()` is checked against six example products, in one test with a list of named cases: two good products, three each broken in one way (empty title, negative price, unknown category), and one broken in all four ways at once. Each case is named, so `go test -tags unit -v` points straight at which product failed.
  *Check:* `go test -tags unit -v` names each case. *New.*

###### Wrap-up

- [x] **8. Coverage report.** No new tests - a check that nothing got missed, and a way to actually see the gaps instead of just a percentage:
  - `go test -tags unit -coverprofile=cover.out -coverpkg=./... ./...`, from `golang/`. The `-coverpkg=./...` matters: without it, code that one package's tests run through another package (the handler tests run the in-memory catalog) doesn't get counted.
  - `go tool cover -func=cover.out` - a per-function % as plain text.
  - `go tool cover -html=cover.out -o cover.html`, then open `cover.html` in a browser: every source line, green if a test hit it, red if not.
  - `cover.out` and `cover.html` go in `.gitignore` - generated files, never committed.
  *Check:* every red line has a reason - left alone on purpose (like `cmd/*`, proven later by the end-to-end tests), or worth a test to add now. *New.*

##### Integration tests

Unit tests fake the database (the in-memory catalog), so they can never catch a mistake inside the real DynamoDB code - a typo in a condition expression like `attribute_not_exist(id)` instead of `attribute_not_exists(id)` would compile fine, and the unit tests would say nothing, because they never touch a real condition expression. Only something that actually speaks DynamoDB's API can catch that.

That's what these tests do: run the real `ProductRepository` - the actual AWS SDK calls - against **DynamoDB Local**, a copy of DynamoDB that runs in Docker. It runs in GitHub Actions only, as a **service container**: a second container GitHub starts next to the job, reachable at a fixed address, and thrown away when the job ends. Nothing installs on my machines, and no AWS account or credentials are involved - it's a local stand-in for the DynamoDB *API*, not the real service.

The repository needs no changes to make this possible: `NewProductRepository(client, tableName)` already takes its client from outside, so the tests just hand it a client that points at DynamoDB Local instead of AWS.

- [x] **9. The DynamoDB tests.** A new test file for the real `ProductRepository`:
  - Its very first line is `//go:build integration` - nothing above it, a blank line below it, then `package repository` as normal. That exact position is what makes Go's tool treat it as an instruction, not a comment for people: "only compile this file if I'm told to include the `integration` tag."
  - With the unit tag - `go test -tags unit ./...` - Go skips the integration file completely, as if it doesn't exist.
  - With the tag - `go test -tags integration ./...` - Go includes it, and its tests run.
  - DynamoDB Local starts empty, so each test builds its own table first (same `id` key and `category-index` as `dynamodb.tf`), then deletes it when done, so one test's leftover data can't affect another.
  - About ten tests:

  | Method | Test | What it proves |
  |---|---|---|
  | `GetProduct` | exists → found | the key lookup |
  | | missing → not found, no error | "missing" isn't a failure |
  | `GetAllProducts` | seed 3 → 3 back | the Scan |
  | `GetProductsByCategory` | "Electronics" → only Electronics | the GSI query |
  | | unknown category → `[]`, not `nil` | empty results |
  | `InsertProduct` | new → saved and readable | `PutItem` |
  | | same id twice → `ErrProductExists` | `attribute_not_exists(id)` |
  | `UpdateProduct` | right version → updated, `version` + 1 | the `SET` expression |
  | | stale version → `ErrVersionConflict` | the version check |
  | | missing id → `ErrProductNotFound` | `attribute_exists(id)`, and 404 vs 409 |

  *Check:* comes with step 10 - the build tag means these can't run at all until CI passes `-tags integration`. *New.*

- [x] **10. Run them in GitHub Actions.** Two additions to the `test` job's workflow file: DynamoDB Local as a *service container* - an extra container GitHub starts next to the job and throws away afterwards - and one more step, `go test -tags integration ./...`, the only place that tag ever gets passed. This step needs no AWS credentials at all, since DynamoDB Local doesn't check them, so it's safe to run on every push, not just on `main`.
  *Check:* the `test` job shows the integration step green; breaking a condition expression on purpose (the same kind of typo mentioned above) turns it red - proof these tests would really catch that mistake. *New.*

##### End-to-end tests

The smoke test from the interlude already calls the deployed API, so it grows into the end-to-end tests - but in Go, not bash. Chaining requests and pulling values out of a JSON response (the new product's id, its version) is exactly where bash gets unreadable fast, and Go already has `net/http` and `encoding/json` for that. This reuses the same idea as the integration tests: a build tag, `//go:build e2e`, so it runs only with `go test -tags e2e ./...`, from `golang/`.

- [x] **11. The end-to-end test file.** A new package, `golang/e2e/e2e_test.go`, tagged `//go:build e2e`. It reads the deployed API's URL from `API_URL` - an environment variable, the same way the integration tests read `DYNAMODB_ENDPOINT` - and calls the real, deployed API over HTTP. Its three checks stay first, the same quick "is it up?" checks the smoke test already did, then the happy path of each route, plus two error checks worth doing for real:

  | Request | Expect | New? |
  |---|---|---|
  | `GET /products` | 200, a list | already there |
  | `GET /products/prod_001` | 200 | already there |
  | `GET /products/prod_999` | 404 | already there |
  | `GET /products?category=Electronics` | 200, only Electronics | new |
  | `POST /products` | 201, an id back (saved for the next requests) | new |
  | `GET /products/{new id}` | 200, the same title: it really was saved | new |
  | `PUT /products/{new id}` with `version` 1 | 200, `version` is now 2 | new |
  | the same `PUT` again, `version` 1 | 409: the version check works for real | new |
  | `OPTIONS /products` | 200, with the CORS headers | new |

  Everything else (validation errors, bad JSON, a missing version) stays in the unit tests, where it's fast. The test product stays in the table (there's no `DELETE` route), which is fine in dev: the table goes with every destroy.
  *Check:* `API_URL=<dev URL> go test -tags e2e ./...` passes from `golang/`, run by hand against the deployed dev API. *New.*

- [x] **12. Run it in GitHub Actions.** Rename the workflow step `Smoke test` → `End-to-end tests`, and replace its `curl` lines with `API_URL=$(terraform -chdir=../terraform output -raw api_url) go test -tags e2e ./...`, run from `golang/`. The same "give API Gateway a few seconds after a deploy" idea as the old `curl --retry` flags, but now it's the test's own retry logic instead of a curl option.
  *Check:* after the apply button, the step is green and its log shows each check passing. *New.*

Left out on purpose:
- **SAM CLI:** built around SAM templates; 06 is Terraform.
- **flake8/mypy:** the compiler, `go vet` and `gofmt` already cover them.
- **`patch.dict(os.environ)`:** Go's `t.Setenv`, not needed, because the table name is passed into `NewProductRepository`.
- **Integration tests against real AWS:** they'd need the apply role, which only works on `main`, and they can leave tables behind. The end-to-end tests already cover real AWS, including IAM.
- **A bash script in `scripts/`:** the original plan for this tier - moved to a Go test package instead, once the bash version got hard to read.

#### Module 2 — Error handling

**Agreed, 2026-10-01** - scope checked against the course's own code and confirmed (see the note under "What waits for phase 2" below).

**Where 06 starts from.** The course's first example (`sample_code/02-…/01-synchronous_error_handling.py`) has three parts, and 06 already has all three:

| The course (Python) | 06 before lesson 5 (Go) |
|---|---|
| its own error types: `DatabaseConnectionError`, `ValidationError` | **sentinel errors** in the repository: `ErrProductNotFound`, `ErrProductExists`, `ErrVersionConflict` |
| `except` blocks that turn each error into a status code | the handler's `errors.Is(err, ErrProductNotFound)` → 404 |
| a last `except Exception` → 500 "Internal server error" | `fail()`: logs the real error, answers a plain 500 |

So this module doesn't start over. It makes the **answers** clearer and the **logs** more useful.

**What waits for phase 2.** API Gateway calls every 06 Lambda and *waits* for the answer, so the caller always sees an error. DLQs and Destinations catch failures from calls nobody waits for (S3 events, SQS messages), and 06 has none of those yet.

**Checked against the course's own scope (2026-10-01):** the course's sample code also builds a DLQ, Destinations, a retry policy manager, and a circuit breaker - these aren't things the course itself skips. 06 still leaves them out, on purpose: a DLQ and Destinations need an async trigger to catch anything, and every 06 Lambda is still called synchronously; a circuit breaker needs an optional dependency to degrade from, and 06 has exactly one, DynamoDB, which is essential for every request. Building any of them now would be code with nothing real to exercise it. Revisit in phase 2, once SQS/SNS/EventBridge and a real optional dependency (like the cache) exist.

**Where each step comes from:**

| Steps | From the course |
|---|---|
| 13–16, better error answers | `01-synchronous_error_handling.py`, `02-structured_error_response.py`, and the video's "three parts of a good error response" |
| 17–18, better logs | the video's logging rules |
| 19–20, 503 for temporary failures | `01-…`: `DatabaseConnectionError` → 503; and the retries video: the SDK already retries |
| 21–22, timeout and deploy | where the SDK's retries meet Lambda's time limit (my addition, not in the course) |

##### Better error answers

Before lesson 5, an error answered `{"error": "Product not found"}`: a message only.

- [x] **13. An error code.** Every error answers `{"error": {"code": …, "message": …}}`. The code is for programs, the message for people. The codes: `bad_request`, `validation_error`, `not_found`, `conflict`, `internal_error`. `reject()` gets a `code` argument, `fail()` always uses `internal_error`, and each `reject` call in the handlers names its code.
  *Check:* `go test -tags unit ./...` passes, after updating any test that reads the old `{"error": "…"}` shape. *New.*

- [x] **14. Validation problems as a list.** Today they're joined into one string (`"Validation failed: title: …, price: …"`), and a client has to cut it apart to find the broken field. Instead: `"details": ["title: …", "price: …"]`, with the message just `"Validation failed"`. A small helper next to `reject()` builds it.
  *Check:* a unit test: the course's bad example answers 400, code `validation_error`, and four entries in `details`. *New.*

- [x] **15. The request id in every error.** Lambda gives each call an id; `lambdacontext.FromContext(ctx)` reads it (part of `aws-lambda-go`, so nothing to `go get`). `reject()` and `fail()` take `ctx` and add `"request_id"`, so a customer's complaint can be matched to my logs.
  *Check:* a unit test with a context from `lambdacontext.NewContext` gets that id back in the body. *New.*

- [x] **16. Look at them side by side.** One table test that sends a request for each error (400, 404, 409, 500) and prints each body with `t.Log`, so `go test -tags unit -v` shows them all together.
  *Check:* every error has the same shape, and none shows internal details (table names, AWS error text).

##### Better logs

- [x] **17. The request id on every log line.** The WARN lines from `reject()` and the ERROR lines from `fail()` carry `request_id`: the same one the caller got back.
  *Check:* `go test -tags unit -v` shows `request_id=…` on the log lines. (Tests print plain text; the Lambdas print JSON, because `logging.Setup()` only runs in `main`.) *New.*

- [x] **18. Log enough to debug, and nothing personal.** `fail()` lines also name the operation and the product id (`"op": "update_product", "id": "prod_001"`). A quick read of every log call: no request bodies, and nothing personal. (`callerIdentityARN` stays out of the logs.)
  *Check:* each ERROR line answers "which request, doing what, to which product, and what went wrong". *New.*

##### 503 for temporary failures

A 500 says "something broke". A 503 says "busy right now, try again later", which is the truth when DynamoDB is throttling us.

- [x] **19. The handler side.** A new sentinel `ErrUnavailable` in the repository. The handlers answer it with 503, code `service_unavailable`, "Service temporarily unavailable. Please try again later." Any other error stays 500.
  *Check:* two unit tests with a store that returns an error: `ErrUnavailable` → 503; any other error → 500. *New.*

- [x] **20. The repository side.** When DynamoDB is still throttling after the SDK's own retries (`ProvisionedThroughputExceededException`, `ThrottlingException`, `RequestLimitExceeded`), the repository returns `ErrUnavailable`. No retry loop of my own: the SDK already retries, with backoff and jitter.
  *Check:* the code reads clearly; throttling can't be triggered on purpose in DynamoDB Local or in a small dev table, so this one is checked by reading. *New.*

##### Timeout and deploy

- [x] **21. An explicit Lambda timeout.** Every function has Lambda's 3-second default today. A slow DynamoDB plus the SDK's retries can run past it; Lambda is stopped, and API Gateway answers with its own error, not mine. Set `timeout = 10` on `aws_lambda_function`, under API Gateway's 29-second limit.
  *Check:* `terraform plan` shows the 5 functions updated in place, with only `timeout` changing.

- [x] **22. Deploy and check it for real.** Push, then the apply button.
  *Check:* the end-to-end tests are green; `GET /products/prod_999` answers the new error shape with a `request_id`; a CloudWatch Logs Insights query `filter request_id = "<that id>"` finds its log line.

Left out on purpose:
- **Our own retry loop:** the AWS SDK already retries DynamoDB calls with backoff and jitter. 06 has no other downstream calls.
- **A circuit breaker and graceful degradation:** only one dependency, DynamoDB, and it's essential. Revisit when a non-AWS or optional dependency arrives.
- **`timestamp`, `suggestions` and context-aware messages:** worth it for a real storefront; the code, the request id and `details` cover what a client needs here.
- **DLQs, Destinations and alarms:** async only. Phase 2, with SQS, SNS and EventBridge: a failure destination (SNS topic → SQS queue) and a CloudWatch alarm on its depth.

#### Finish the lesson

- [x] **23. Notes and clean-up.** Add lesson 5 to the README (what I built, what tripped me up), update the "Where 06 is" tables in both notes, then destroy.
  *Check:* the URL no longer answers.

### Resources from the course's setup

Each gets added here, in Terraform, when its lesson arrives.

| Resource | Used by later lessons for |
|---|---|
| `Products` table | the product catalog (lesson 4) |
| `Customers` table | data masking |
| `Orders` table | authorization |
| `AnalyticsEvents` table | event-driven workflows |
| `CustomerAnalytics` table | role assumption |
| `online-store-assets` bucket | product images (lesson 6) |

---

## Phase 2 — Add complexity

Product images (S3), caching (ElastiCache for Valkey), CloudFront, SQS, SNS, EventBridge, Kinesis, and Lambda layers and concurrency. Several of these bill by the hour: destroy after every session.

### Lesson 6 — Scaling with data storage

The course's *Scaling with Data Storage*, two modules: S3 for product images, then caching. The course's Python code is in `aws-skill-builder/training/aws_developer/06-scaling_with_data_storage/`.

**Who writes it:** Claude, one step at a time, and I review. If there's a step I want to write myself for practice, I'll say so before it starts.

**Before starting** (I write and apply this myself):

- [x] **0. Permissions for the CI apply role.** In `00-setup/github-oidc/terraform/iam-apply.tf`, the apply role can't create networks or caches yet, which module 2's second half needs:
  - add `"ec2:*"`, `"elasticache:*"`, `"ssm:*"`, `"sqs:*"`, `"sns:*"`, `"events:*"`, `"pipes:*"` and `"firehose:*"` to the `ManageTutorialResources` list, next to `"s3:*"`. EC2 covers the VPC, subnets, security groups and VPC endpoints, and the network interfaces a Lambda gets inside a VPC. SSM is for lesson 7's Parameter Store settings, SQS, SNS, EventBridge (`events`) and EventBridge Pipes (`pipes`) for lesson 8, and Amazon Data Firehose for lesson 9 - added now, so the role only changes once.
  - add a small statement allowing `iam:CreateServiceLinkedRole` on `arn:aws:iam::*:role/aws-service-role/elasticache.amazonaws.com/AWSServiceRoleForElastiCache`. The first cache in an account makes AWS create that role for itself, and the `aws-hands-on-*` name limit on the IAM statement would block it.
  *Check:* `terraform plan` in `00-setup/github-oidc` shows only the apply role's policy changing; then I apply it.

#### Module 1 — Amazon S3 for product images

**Scope agreed, 2026-10-03; steps agreed, 2026-10-05.**

The idea in one line: **DynamoDB keeps the product, S3 keeps the photo, and the product stores the photo's key.** The photo never passes through Lambda: Lambda hands out a *presigned URL* - a link with a signature in it that allows one action on one object for a short time - and the client talks to S3 directly.

Where I go a different way from the course, on purpose:
- **The S3 trigger saves the image on the product.** The course shows two ways: a "confirm upload" call from the client, and a trigger. A client can skip or fake the call; it can't skip the trigger. So only the trigger.
- **The product stores the key, not a URL.** The bucket is private, so the course's `https://bucket.s3…/key` link would only answer *Access Denied*. A download URL is made when someone asks for it.
- **All four public-access blocks stay on.** The course turns two off "to allow bucket policies", but nothing here is public: presigned URLs are the only way in.
- **The trigger reads the size from the S3 event.** The course calls `head_object` for it, but the event already carries the size, and the content type it also fetches is never used. One S3 call and one permission fewer.

##### Part A — The bucket

- [x] **1. Images bucket.** A new `terraform/s3.tf`: the bucket `aws-hands-on-06-dev-product-images-<account-id>` (bucket names are shared by every AWS account in the world; the account id makes it unique, where the course uses a random uuid), versioning on, and all four public-access blocks on. `force_destroy = true`, because without it the destroy button fails on a bucket that still has photos (and old versions of them) in it. The bucket name as an output.
  *Check:* `terraform plan` shows the new bucket resources, and nothing else changes. *Seen in 02a and 00-setup.*

- [x] **2. Lifecycle rule.** For `products/`: Standard-IA after 30 days, Glacier Instant Retrieval after 90, deleted after 7 years (2555 days). The course moves photos to `GLACIER` (Flexible Retrieval), where a photo can't be downloaded until it's restored, which takes minutes to hours - fine for an archive, wrong for photos a store shows. `GLACIER_IR` costs about the same to store and stays instant (decided 2026-10-05). One addition of mine: with versioning on, re-uploading `main.jpg` keeps the old photo forever as a hidden version, so old versions are deleted after 30 days.
  *Check:* after a deploy, `aws s3api get-bucket-lifecycle-configuration` shows the rule. *New.*

##### Part B — Upload URL

- [x] **3. The presigner.** A small `internal/storage` package with the S3 client's presigner: `UploadURL(ctx, key)` and, for step 8, `DownloadURL(ctx, key)`. Both last an hour, as the course has it. The object key is `products/{id}/main.jpg`. (The course's `signature_version='s3v4'` config line has no Go counterpart: the Go SDK always signs that way.) `go get` the S3 package and record it in `docs/go-setup.md`.
  The Go SDK drops `Content-Type` from any presigned request without a body, so on its own an upload URL would accept any file type (Python's boto3, the course's, keeps it). A small `setContentType` stage puts it back into the signature (decided 2026-10-05).
  *Check:* `go build ./...` runs clean; unit tests sign with made-up credentials and check the bucket, key, one-hour expiry, and `content-type` among the signed headers. *New:* presigned URLs.

- [x] **4. `POST /products/{id}/upload-url` handler.** 400 without an id, 404 if the product doesn't exist, otherwise 200 with `upload_url`, `object_key`, `content_type` and `expires_in`. (`content_type` is my addition: the client must send exactly `image/jpeg`, so the answer says so.) The URL is signed for `Content-Type: image/jpeg`, so S3 refuses anything sent as another type - the course's "restrict uploads to images". The photo routes get their own `ImageHandler` in `image_handler.go`, which needs both the repository and the presigner, so a photo route can't be built without one. It gets the presigner through a small interface, like the repository, so the unit tests use a plain struct that returns a fixed URL or an error.
  *Check:* unit tests for 200, 404 and 500 pass. *New:* a second dependency in the handler.

- [x] **5. Deploy and upload a real photo.** `cmd/upload_url`, its Lambda and route, and `PRODUCT_IMAGES_BUCKET` as an environment variable. Its role can read the table and `s3:PutObject` under `products/` - even though the Lambda never uploads anything itself, a presigned URL can never do more than whoever signed it. Then: get a URL, `curl -X PUT -H 'Content-Type: image/jpeg' --upload-file photo.jpg "<url>"`.
  *Check:* the photo is in the bucket (`aws s3 ls`); the same `curl` without the `Content-Type` header is refused with 403. *New.*

##### Part C — The S3 trigger

**6. `process_image` handler**, in five sub-steps. Runs when a photo lands: it reads the product id from the key, and saves `image_key`, `image_size` and `image_uploaded_at` on the product. It doesn't touch `version`: a `PUT` never sets the image fields, so the two can't overwrite each other. On a failed save it returns the error, so Lambda retries.
Split because it spreads: a new method on the `ProductStore` interface has to be added to every type that fits it - the DynamoDB repository, the in-memory one, and `brokenStore` in the tests - so 6b and 6d come before the handler in 6e. Each sub-step is 1-3 files, built and committed on its own.

- [x] **6a. The key, backwards.** `ProductIDFromKey` in `storage`, next to `ImageKey`: `products/prod_001/main.jpg` gives `prod_001`; any other key gives "not a product photo".
  *Check:* a table test with one good key and four that aren't. *Files:* `storage/presigner.go`, `storage/presigner_test.go`.

- [x] **6b. The photo fields, and `SetImage` in DynamoDB.** Three fields on `models.Product`, with `omitempty`. `SetImage` in the DynamoDB repository: one `UpdateItem` that sets the three fields, with `attribute_exists(id)`, so a photo for a product that doesn't exist can't create half a product. *Recap:* the same `UpdateItem` pattern as `UpdateProduct` in lesson 4.
  *Check:* `go build ./...` runs clean. *Files:* `models/product.go`, `repository/product_repo.go`.

- [x] **6c. Integration tests for `SetImage`** (optional - decide when we get here). Against DynamoDB Local in CI: the three fields are saved and `version` is unchanged; a missing product gives `ErrProductNotFound` and creates nothing. The only way to catch a typo in the `UpdateItem` expression before deploying.
  *Check:* the `test` job's integration step is green. *File:* `repository/product_repo_integration_test.go`.

- [x] **6d. `SetImage` in the in-memory repository.** The same rules, for the unit tests. Plus one fix found on the way: the in-memory `UpdateProduct` replaces the whole product, so a `PUT` would wipe the photo; it has to keep the photo fields, as the DynamoDB `SET` does by itself.
  *Check:* a unit test: a `PUT` after a photo keeps the photo. *Files:* `repository/memory_product_repo.go`, `repository/memory_product_repo_test.go`.

- [x] **6e. The handler.** `SetImage` joins the `ProductStore` interface (and `brokenStore`). `ProcessImage` on `ProductHandler`: for each record in the S3 event, decode the key (as in 02a), skip a key that isn't a product photo, and call `SetImage` with the size and time from the event itself - no extra call to S3.
  *Check:* unit tests: the photo is saved and `version` is unchanged; a key that isn't a product photo is skipped without an error; a missing product is an error. *Files:* `api/product_handler.go`, `api/product_handler_test.go`. *Seen in 02a and 02b.*

- [x] **7. Wire the trigger.** The Lambda (no API Gateway route), permission for S3 to invoke it, and the bucket notification for new objects under `products/` ending in `.jpg`. Its role only needs `UpdateItem` on the table. (No loop risk, unlike 02b's thumbnails: it writes to DynamoDB, never back to S3.)
  *Check:* after uploading a photo, `GET /products/{id}` shows `image_key` within a few seconds. *Seen in 02a.*

##### Part D — Download URL

**8. `GET /products/{id}/image-url`**, in four sub-steps. 404 if the product doesn't exist, 404 "Product has no image" if it has no `image_key`, otherwise 200 with `download_url` and `expires_in`. The course answers 404 when signing fails - but signing never contacts S3, so a missing photo still gets a URL that fails later. Checking `image_key` gives a real 404.
Split because it mixes Go and Terraform (step 7 in one go was too much at once). Each sub-step is 1-2 files, explained, built and committed on its own.

- [x] **8a. The handler.** `DownloadURL` on `ImageHandler`, next to `UploadURL`: read the product, answer 404 when it's missing or has no `image_key`, otherwise sign a download link for that key. *Recap:* the presigner's `DownloadURL` already exists (step 3), and the tests use `fakeSigner`.
  *Check:* unit tests: 200 with the signer's link; 404 for a missing product; 404 for a product without a photo; 500 when signing fails, without leaking the error. *Files:* `api/image_handler.go`, `api/image_handler_test.go`.

- [x] **8b. The Lambda's entry point.** `cmd/image_url/main.go`, like `upload_url`'s: the table, the bucket, the presigner, `NewImageHandler`, then `lambda.Start(handler.DownloadURL)`.
  *Check:* `./build.sh` builds `build/image_url/bootstrap`. *File:* `cmd/image_url/main.go`.

- [x] **8c. The Lambda and its role.** `image_url` in the functions list, and its own role: read the table, and `s3:GetObject` under `products/` only - a download link can't do more than its signer, as with uploads in step 5.
  *Check:* `terraform plan` shows the Lambda, the role and its policy, and nothing else. *Files:* `lambda.tf`, `iam.tf`.

- [x] **8d. The route, and try it.** The `image-url` path under `{id}`, with `GET` and `OPTIONS`; the API permission loop picks the new Lambda up from the route by itself. Requests in `products.http`.
  *Check:* after a deploy, the link opens the photo in a private browser window (no AWS login), and the plain `https://<bucket>.s3.eu-west-1.amazonaws.com/products/<id>/main.jpg` answers *Access Denied*; `prod_002` (no photo) answers 404. *Files:* `api_gateway.tf`, `products.http`. *New.*

##### Part E — Finish

**9. End-to-end test of the whole trip**, in three sub-steps, as `TestProductPhotoFlow` in `e2e/e2e_test.go`. Create a product, ask for an upload URL, upload a tiny photo, wait for the trigger to set `image_key`, ask for a download URL, and get the same bytes back. Plus the 404 for a product with no image.
Split because it's about 120 new lines with three new ideas in one file. Each sub-step can be checked in seconds against the live stack, from my machine: `API_URL=$(terraform -chdir=../terraform output -raw api_url) go test -tags e2e ./... -run TestProductPhotoFlow -v`, from `golang/`.

- [x] **9a. Upload.** `TestProductPhotoFlow` starts: create a fresh product (so the seed can't get in the way), ask for its upload link, and upload a few bytes as `image/jpeg` - S3 never looks inside the file, so they don't have to be a real JPEG. A small `putBytes` helper, since `putJSON` only sends JSON. Before it, the same upload as `text/plain` answers 403 - the only automatic proof that the signed Content-Type is enforced by the real S3 (`text/plain`, not `image/png`, so the check stays true if more image types are allowed later; decided 2026-10-07).
  *Check:* the test passes against the live stack. *File:* `e2e/e2e_test.go`.

- [x] **9b. Wait for the trigger.** The trigger runs on its own a few seconds after the upload, so the test asks for the product every second, for up to about 15 seconds, until `image_key` appears.
  *Check:* the test passes against the live stack. *File:* `e2e/e2e_test.go`. *New:* waiting for something that happens on its own.

- [x] **9c. Download and compare.** Ask for the download link, download it, and check the bytes are exactly the ones uploaded. A fresh product with no photo answers 404 on `image-url`.
  *Check:* the test passes against the live stack, then the apply job's End-to-end tests step is green. *File:* `e2e/e2e_test.go`.

**10. Notes and clean-up**, in three sub-steps. (The requests in `products.http` were done in 8d.)

- [x] **10a. README.** Lesson 6 module 1: what I built, and what tripped me up - that part in my words.
  *File:* `README.md`.

- [x] **10b. Notes.** `docs/notes/06-1-s3.md`: what I learnt about S3, in the same style as `05-1-testing.md` - first person, each point saying how it applies to 06 in Go.
  *File:* `docs/notes/06-1-s3.md`.

- [x] **10c. Destroy.** The destroy button.
  *Check:* the URL no longer answers.

Left out on purpose:
- **`DeleteObject` and `ListBucket`** in the course's policy: nothing deletes or lists photos yet.
- **The course's `update_product_images` call** and its `image_urls` list: the trigger does that job.
- **Detail photos** (`?type=detail_1`): only `main` for now. More code, nothing new learnt.
- **CORS on the bucket:** a browser uploading straight to S3 would need it; `curl` and the Go tests don't.
- **CloudFront signed URLs:** for links longer than a Lambda's credentials last. Phase 2's CloudFront lesson.

#### Module 2 — Caching and performance

**Scope agreed, 2026-10-03; steps agreed and split into sub-steps, 2026-10-07.** Each sub-step is 1-3 files and one or two new ideas, built, checked and committed on its own.

The idea in one line: **check the cache first; on a miss, read DynamoDB and keep a copy for a while; on every change, delete the copy.** That's *cache-aside*, the pattern the course uses for a read-heavy catalog.

**Why two halves.** The cache (ElastiCache for Valkey) can't be reached from the internet: it lives inside a private network, a **VPC**. To use it, the Lambdas have to move into the VPC, and then they need a way back to DynamoDB, plus firewall rules (security groups), plus new permissions for the CI role. That's too many new things at once, so:
- **Half 1, the code (steps 1–7):** the caching in Go, tested in GitHub Actions against a throwaway Valkey - the same idea as DynamoDB Local in lesson 5. No AWS cost, no networking. 06 deploys and works exactly as before, because the cache is only switched on when a cache address is configured.
- **Half 2, for real (steps 8–12):** the VPC and the real cache (the CI role's permissions are step 0, before the lesson starts), deployed and measured. Billed by the hour, so destroy straight after.

Choices, agreed 2026-10-03:
- **What's cached:** one product (`product:{id}`, 1 hour) and the lists (`products:all` and `products:category:{category}`, 30 minutes) - the course's product and search caching. 06 has no text search, so the category list is its "search".
- **The Go client:** `valkey-go`, Valkey's own client. Valkey speaks the Redis protocol, so this is the Go version of the course's `redis.Redis(...)`. Its commands are built step by step: `client.B().Get().Key(k).Build()`.

Where I go a different way from the course, on purpose:
- **No `scan_iter` to find keys to delete.** The course searches the cache for keys matching a pattern, because its search keys can be anything. 06's list keys are known in advance: `products:all` plus one per category, and `Validate` already holds the five categories. A change deletes exactly those.
- **Invalidation lives in one place.** A *cached repository* sits in front of the real one and has the same methods, so the handlers don't change at all. Every write - `POST`, `PUT`, and the S3 trigger's new photo from module 1 - goes through it, so none can forget to delete the copy.

##### Half 1, Part A — Cache-aside, on my machine only

**1. The cache's shape**, in two sub-steps.

- [x] **1a. The `Cache` interface.** A new package, `internal/cache`, with three methods: `Get` (the same "comma ok" style as `GetProduct`: found or not, plus an error only when the cache itself fails), `Set` with a TTL, and `Delete` for one or more keys. Values are strings: a product is stored as its JSON text.
  *Check:* `go build ./...` runs clean. *File:* `cache/cache.go`. *New:* a cache, behind an interface; TTL.

- [x] **1b. The in-memory cache.** `MemoryCache`, a map from key to value plus when each one expires; an expired value is a miss. The cache's counterpart of `MemoryProductRepository`, for the unit tests. *Recap:* the handlers get their products through an interface (lesson 4), so tests can hand them the in-memory catalog; this is the same trick for the cache. *Optional, decide when we get here:* a unit test of its own (set, get, delete, expired is a miss).
  *Check:* `go build ./...` runs clean. *File:* `cache/memory.go`.

**2. `GetProduct` through the cache**, in three sub-steps. A `CachedProductRepository` sits in front of the real repository and has the same methods, so the handlers don't change at all.

- [x] **2a. The wrapper, passing everything through.** `CachedProductRepository` holds the real repository and a cache, and every `ProductStore` method just calls the real one - no caching yet. It has to have all six methods to fit the interface, the same spread as `SetImage` in step 6 of module 1, so this step only makes it fit.
  *Check:* `go build ./...`; a one-line compile check that it fits `ProductStore`. *File:* `repository/cached_product_repo.go`. *New:* wrapping one repository in another.

- [x] **2b. Cache-aside for one product.** `GetProduct` looks in the cache first (`product:{id}`). Hit: answer from the cache, DynamoDB never called. Miss: read the real repository, store the product as JSON for 1 hour, answer. A product that doesn't exist isn't stored.
  *Check:* unit tests: a second read is served from the cache (proved by changing the product in the in-memory repository after the first read, and still getting the old copy back). *Files:* `repository/cached_product_repo.go`, `repository/cached_product_repo_test.go`. *New:* cache-aside.

- [x] **2c. A broken cache doesn't break the request.** In AWS the cache is a separate server, and a server can have a bad moment (a network blip, a restart). If it doesn't answer, there are two choices: fail the request (what 2b did - the customer gets a 500), or **ask DynamoDB instead** (what 2c does - the customer gets the product, just a little slower). The second is right, because the cache only holds copies: DynamoDB always has the real product, so a cache problem should cost speed, never the answer. A WARN in the logs tells me the cache is in trouble.

  | What goes wrong | What happens |
  |---|---|
  | reading the cache fails | WARN, then ask DynamoDB, as on a miss |
  | the copy is there but can't be read | WARN, then ask DynamoDB, as on a miss |
  | saving the new copy fails | WARN, and still answer with the product |

  Saving the copy is a small helper, `keepCopy`, that never fails the request. The course calls this "the cache must not become a single point of failure": it must never be the one thing that takes the API down.
  *Check:* `brokenCache`, a fake cache that fails at everything (a plain struct, like `brokenStore`): `GetProduct` through it still returns the product, with no error. *Files:* the same two.

- [x] **3. The lists through the cache.** `GetAllProducts` and `GetProductsByCategory`, keys `products:all` and `products:category:{category}`, 30 minutes - the same pattern as 2b, for lists.
  *Check:* the same two kinds of unit test, for the lists. *Files:* the same two.

- [x] **4. Invalidation.** `InsertProduct` deletes the list keys. `UpdateProduct` and `SetImage` delete `product:{id}` and the list keys - every list, since a `PUT` can move a product to another category. Only after the real write succeeded.
  *Check:* unit tests: read, change, read again - the second read has the new values, for `PUT`, `POST` and a new photo. *Files:* the same two. *New:* invalidation.

##### Half 1, Part B — The real cache code, tested in GitHub Actions

**5. The Valkey cache, `ValkeyCache`**, in two sub-steps: the real `Cache`, built on valkey-go, in `cache/valkey.go`. Split by idea: three new ones at once (valkey-go, TLS, timeouts) is too many for one step. No workflow change yet: `go build` downloads valkey-go by itself; the Valkey service container comes in 6a.

- [x] **5a. Talking to Valkey.** `go get` valkey-go, recorded in `docs/go-setup.md`. `ValkeyCache` with a plain connection and the three methods: `GET` (Valkey's "no such key" answer becomes a miss), `SET … EX` (Valkey deletes the key itself when the TTL runs out), and `DEL` - one per key, sent together with `DoMulti`, because in AWS the cache is a cluster split into parts and one `DEL` with keys in different parts is refused.
  *Check:* `go build ./...` runs clean. *Files:* `cache/valkey.go`, `go.mod`, `go.sum`, `docs/go-setup.md`. *New:* valkey-go.

- [x] **5b. Safe for ElastiCache.** The constructor gets a TLS switch - on in AWS (ElastiCache Serverless only accepts encrypted connections, and a client without TLS doesn't fail, it hangs), off for the local Valkey in CI - and a short time limit per command, so a silent cache fails fast and 2c's fallback takes over.
  *Check:* `go build ./...` runs clean. *File:* `cache/valkey.go`. *New:* TLS; failing fast.

**6. Integration tests against a real Valkey**, in two sub-steps. *Recap:* lesson 5's integration tests run only with `-tags integration`, and only in GitHub Actions.

- [x] **6a. Valkey in the test job, and tests for the cache.** A `valkey/valkey` service container next to DynamoDB Local, `VALKEY_ENDPOINT` for the integration step, and integration tests for `ValkeyCache`: set and get, expiry after the TTL, delete.
  *Check:* the integration step is green. *Files:* the workflow, `cache/valkey_integration_test.go`. *Seen in lesson 5.*

- [x] **6b. The cached repository on the real things.** An integration test with `CachedProductRepository` on a real Valkey *and* DynamoDB Local: a miss, a hit, a change, and a fresh read.
  *Check:* the integration step is green; removing one key from the invalidation on purpose turns it red. *File:* `repository/cached_product_repo_integration_test.go`.

##### Half 1, Part C — Switch it on only when there's a cache

**7. The Lambdas use the cache when one is configured**, in two sub-steps. The connection is made **outside the handler**, so a reused Lambda keeps it - the course's tech talk traced a cache that made things *slower* to exactly this.

- [x] **7a. One function that builds the products store.** Seven Lambdas build a repository today, each with the same few lines. One shared function takes the table name and the cache's address: with a cache address, it connects and wraps the repository; without one, it returns the repository as now.
  It's `repository.NewStore(ctx, tableName, cacheEndpoint)`, next to `Store`. TLS is always on there (the cache in AWS is ElastiCache), and if the cache can't be reached when a Lambda starts, it logs a WARN and runs without it - step 2c's rule, at startup.
  *Check:* `go build ./...` and the unit tests pass. *File:* `repository/new_store.go`.

- [x] **7b. The seven Lambdas use it.** The same small change in each `cmd/…/main.go`: read `CACHE_ENDPOINT` next to `PRODUCTS_TABLE` (not checked - empty means no cache), and the repository lines become one `repository.NewStore` call. Seven files, but one identical change - mechanical, nothing new. `process_image` needs it too: its `SetImage` is what forgets the cached copy when a photo lands.
  *Check:* `go build ./...`, `./build.sh`, and the apply button: nothing is deployed differently, since no Lambda has `CACHE_ENDPOINT` yet, and the end-to-end tests stay green. *Files:* the seven `main.go`.

##### Half 2 — The real cache (later)

An outline, already split; the details get settled when half 1 is done. Billed by the hour from step 10 on, so destroy straight after each session.

**8. The network**, in two sub-steps.

- [x] **8a. The VPC and its private subnets.** A small VPC (`10.0.0.0/16`) with one private subnet in each of 2 availability zones, `eu-west-1a` and `eu-west-1b` - the fewest ElastiCache Serverless accepts. Private because the VPC has no internet gateway. What each piece is: [`notes/06-2-vpc.md`](./notes/06-2-vpc.md).
  *Check:* `terraform plan`. *New:* VPC, subnets. *File:* `terraform/vpc.tf`.

- [x] **8b. A way back to DynamoDB.** A **gateway endpoint for DynamoDB**: the free way for Lambdas inside a VPC to reach DynamoDB. Without it, they'd need a NAT gateway, which bills by the hour. It's one route in the VPC's main route table, the one both subnets use.
  *Check:* `terraform plan`. *New:* VPC endpoints. *File:* `terraform/vpc.tf`.

- [x] **9. Security groups.** One for the Lambdas, one for the cache. The cache's only inbound rule: Valkey's two ports (the endpoint and the reader endpoint), from the Lambdas' group - not from an IP range, so it keeps working as the Lambdas' addresses change. No outbound rules for the cache (replies get back by themselves); the Lambdas may send anything out, since the private subnets already limit where it can go.
  *Check:* `terraform plan`. *New:* security groups. *File:* `terraform/vpc.tf`.

**10. The cache, and the Lambdas next to it**, in three sub-steps.

- [x] **10a. The cache.** ElastiCache Serverless for Valkey in those subnets, with only the cache's security group, and usage limits on storage and requests, so nothing runaway can grow the bill: at most 1 GB and 1,000 ECPUs a second. Valkey 8, the same as the CI container. A `cache_endpoint` output gives its address, for 10c.
  *Check:* `terraform plan`. *New:* ElastiCache Serverless. *Files:* `terraform/elasticache.tf`, `terraform/outputs.tf`.

- [x] **10b. The Lambdas move into the VPC.** All 8 Lambdas get the subnets and their security group (`vpc_config`; `options` doesn't need it, but they share one block), and all 5 roles get the managed policy that lets Lambda create its network interfaces (`AWSLambdaVPCAccessExecutionRole`), attached before the Lambdas change (`depends_on`). Still no `CACHE_ENDPOINT`, so the Lambdas reach DynamoDB only through the 8b endpoint - green end-to-end tests prove it works.
  *Check:* `terraform plan`. *New:* a Lambda inside a VPC. *Files:* `terraform/lambda.tf`, `terraform/iam.tf`.

- [x] **10c. Switch the cache on.** `CACHE_ENDPOINT` on the Lambdas (all 8 share the block), then deploy. The address is `local.cache_endpoint` in `elasticache.tf`, used by both the Lambdas and the `cache_endpoint` output.
  *Check:* the apply button; the end-to-end tests stay green, **and** no cache WARNs in the logs - green alone isn't proof, since a cache that can't be reached only logs a WARN and falls back to DynamoDB (2c). *Files:* `terraform/lambda.tf`, `terraform/elasticache.tf`, `terraform/outputs.tf`.

**11. Measure it**, in two sub-steps.

- [x] **11a. A log line per read.** Hit or miss, and how long it took, as in Dave's demo: the first read is a miss, the second a hit, much faster. One INFO line, `cache read`, with `key`, `result` and `ms`, from `logRead` in the three cached reads. The time is to the answer: the cache lookup, plus DynamoDB on a miss.
  *Check:* a miss and then a hit in the logs, with the times. *File:* `repository/cached_product_repo.go`.

- [x] **11b. The hit rate.** The cache's hit rate in CloudWatch.
  *Check:* the hit rate shows the reads from 11a. *New.*

**12. Notes and clean-up**, in three sub-steps.

- [x] **12a. README.** Lesson 6 module 2: what I built, and what tripped me up.
- [x] **12b. Notes.** `docs/notes/06-2-caching.md`.
- [x] **12c. Destroy** - straight away, since the cache bills by the hour. (A Lambda inside a VPC can make destroy slower while AWS removes its network interfaces.)

Left out on purpose:
- **Write-through and write-behind:** the course names them for carts, sessions and inventory counts; 06 has none of those.
- **DAX and Memcached:** the course explains them and chooses ElastiCache for Valkey.
- **The course's stats function:** it reads Valkey's `INFO` command. Step 12 uses CloudWatch's hit rate instead, which needs no code.
- **A TTL table for six kinds of data:** 06 has two kinds, products and lists.

### Lesson 7 — Advanced Lambda patterns

The course's *Advanced Lambda Patterns for Optimization and Resilience*. The course's Python code is in `aws-skill-builder/training/aws_developer/07-advanced_lambda_patterns_for_optimization_and_resilience/`. Builds on lesson 6's cache, so it comes after lesson 6.

**Who writes it:** Claude, one step at a time, and I review, as in lesson 6.

**Before starting:**

- [x] **0. The same code gives the same binary.** In `golang/build.sh`:
  - `-buildvcs=false` and `-trimpath` on `go build`, so Go stops writing the commit id and the folder path into each binary;
  - every build uses the Go version in `go.mod` (1.26.5 today): `GOTOOLCHAIN` set from `go list -m -f '{{.GoVersion}}'`, so my laptop (1.27) and CI build with the same compiler. The first build on my laptop downloads that version once;
  - each binary's hash printed after it's built, so my build and CI's can be compared.
  **Why:** today every commit changes every binary, even without a Go change: `go version -m build/get_product/bootstrap` shows the commit id (`vcs.revision`) and the Go version inside it. A new binary means a new `source_code_hash`, so every apply updates all 8 Lambdas, and inside the VPC each update takes minutes (lesson 6). Lesson 7 changes Lambdas often, so this comes first. A Lambda whose code did change still redeploys, as it should.
  *Check:* `./build.sh`, then a commit that doesn't touch `golang/`, then `./build.sh` again: the same hashes. CI's build log shows the same hashes as mine. *File:* `golang/build.sh`. *New:* reproducible builds.

#### Module 1 — Lambda layers and configuration

**Scope agreed 2026-10-03, steps agreed 2026-10-13 (after the once-over that followed lesson 6).** Built as a real Go project would do it, not just to practise the course's tools.

**Why no Lambda layers.** A layer is a zip that Lambda unpacks into `/opt`, shared by several functions. The course uses layers for two things, and Go needs neither:
- **Shared code** (validation, response helpers, logging): Go shares code through packages at build time. 06 already does: `internal/api`, `internal/repository` and the rest go into every Lambda's binary.
- **Shared libraries** (Pillow, Pandas): Python loads them from disk at run time, so every function needs a copy. `go build` puts every library inside the one `bootstrap` file, so there is nothing to share.

A layer still has uses in Go - files that aren't Go code (a tool like `ffmpeg`), and AWS's ready-made extensions, like the *Parameters and Secrets* extension that reads and caches parameters. I looked at that extension for step 3 and chose plain Go instead: it only exists inside Lambda, so unit tests and local runs can't use it, and its layer id changes per region and per chip type. A layer would be `aws_lambda_layer_version` in Terraform and `layers = [...]` on the function, if 06 ever needs one.

**What is built: two cache settings in Parameter Store.** Parameter Store is an AWS service that keeps named settings; a Lambda reads them while it runs. Unlike an environment variable, a parameter can be changed without a deploy. The split, as the course recommends:
- **Environment variables** for what Terraform sets once per environment: the table name, the bucket name, the cache address. These stay as they are.
- **Parameter Store** for what someone may want to change while the API is running: **cache on/off**, and **how long a product stays cached**.

##### Part A — On my machine only

- [x] **1. Reading the settings.** A small `internal/settings` package (not `config`: the AWS SDK's own `config` package is used in the same files). Its Parameter Store client is made the way `db.NewClient` makes DynamoDB's; module 2's step 1a joins them. One `GetParameters` call reads both values from `/aws-hands-on/06/dev/cache/enabled` and `/aws-hands-on/06/dev/cache/product-ttl-seconds` (the environment is in the path, as the course's `/store/dev/...`). Each value gets a **default and limits**, like the course's timeout example: on by default; the TTL 1 hour by default, never under 1 minute or over 1 day. A missing or unreadable value uses the default instead of failing. Parameter Store is behind a small interface, so the unit tests use a plain struct holding the values.
  *Check:* unit tests: good values are used; a missing, empty or out-of-range value gives the default or the nearest limit. *New:* Parameter Store.

- [x] **2. Keep the settings for 5 minutes.** The settings and the time of the last read attempt (`lastReadAttempt`) are kept in a struct, made once in `main`. Every call checks the time since that attempt, in memory; after 5 minutes, the next request tries another read. Each attempt updates `lastReadAttempt`, even if it fails, so Parameter Store isn't asked on every request. Changes are picked up on a successful refresh. The time is passed in as a plain value, so a test can say "6 minutes later".
  Like the cache, the settings must never fail **or slow** a request:
  - a read gets **1 second** at most (`context.WithTimeout`, as the cache's commands do; a read every 5 minutes often opens a fresh connection, like the cache's 1 second to connect);
  - if it fails or runs out of time: a WARN, and the last good settings are kept (the defaults, if there are none yet);
  - a failed read also waits 5 minutes before the next try, so while Parameter Store can't be reached, one request in 5 minutes loses a second, not every request.
  *Check:* unit tests: a second read within 5 minutes uses the copy (changing the test struct's values doesn't show yet); 6 minutes later, the new values show; a failed read keeps the old values, and isn't tried again on the next call, only 5 minutes later. *Files:* `internal/settings`, `docs/logs-insights.md` (the new WARN). *New.*

- [x] **3a. The cache uses the settings.** The cached repository from lesson 6 is handed step 2's settings when it's made, and reads them: when the cache is off, reads go straight to DynamoDB; the product TTL comes from the settings (lists keep their 30 minutes). **Writes still delete cached copies when the cache is off**, so switching it back on can't serve a copy older than the switch.
  *Check:* unit tests: off → the repository answers and nothing is stored in the cache; on → as in lesson 6; a write while off still deletes. *Files:* `repository/cached_product_repo.go` and its tests. *New.*

- [ ] **3b. Every Lambda gets the settings.** `repository.NewStore` gets a fourth input, the settings path, and makes step 2's settings from it; every `main.go` passes `os.Getenv("CONFIG_PATH")`. Empty means the defaults and no Parameter Store, as an empty `CACHE_ENDPOINT` means no cache, so local runs and tests need nothing. The settings are only asked for when a read needs them: `insert_product`, `update_product` and `process_image` only write, so they never ask.
  *Check:* `go build ./...`, the unit tests, and `./build.sh` pass. *Files:* `repository/new_store.go`, `cmd/*/main.go` (the same lines in each). *Recap:* lesson 6's 7a and 7b.

##### Part B — Terraform, deploy, and try it

- [ ] **4a. The parameters and the permission.** Both parameters in Terraform (`aws_ssm_parameter`), with `ignore_changes` on their value: Terraform creates them, and after that the value belongs to whoever changes it in AWS - otherwise the next apply would quietly set it back. The parameter path as an environment variable (`CONFIG_PATH=/aws-hands-on/06/dev`), and `ssm:GetParameters` on that path only, for the Lambdas that read through the cache: the read role (`get_product`, `query_products`), `upload_url` and `image_url` (both check the product exists). The writers never ask, so they don't get it.
  *Check:* `terraform plan` shows the two parameters, the policy, and `CONFIG_PATH` on the Lambdas. *New:* `aws_ssm_parameter`, `ignore_changes`.

- [ ] **4b. A way to Parameter Store from inside the VPC.** In `terraform/vpc.tf`, next to the DynamoDB endpoint:
  - an **interface endpoint** for `com.amazonaws.eu-west-1.ssm` in both private subnets, with private DNS on: a Parameter Store "desk" (an ENI) inside each subnet;
  - a security group for it: in, port 443 (HTTPS) from the Lambdas' group, so the desk lets the Lambdas in;
  - `enable_dns_hostnames = true` on the VPC, so Parameter Store's usual address leads to the desk instead of the internet. Lesson 6 left it off (the default), and AWS refuses private DNS without it. Changing it is free and doesn't rebuild the VPC.
  **Why:** the Lambdas are in a closed VPC (lesson 6): they reach the cache, and DynamoDB through its free gateway endpoint, and nothing else. Gateway endpoints exist only for DynamoDB and S3; every other service needs an interface endpoint. Without it, reading the settings hangs until its time limit and the defaults are used: the API keeps working, but changing a setting does nothing. About $0.02/h (roughly $0.01 per subnet), so destroy as usual. Lesson 9's Firehose endpoint reuses the security group and the DNS setting.
  *Check:* `terraform plan` shows the VPC changing in place, the security group, its rule and the endpoint. *File:* `terraform/vpc.tf`. *New:* interface endpoints, private DNS. *Recap:* lesson 6's gateway endpoint (8b) and security groups (9).

- [ ] **5. Change a setting without a deploy.** Apply, then switch the cache off with `aws ssm put-parameter --overwrite`. Within about 5 minutes, the `cache read` log lines stop: with the cache off, reads go straight to DynamoDB and never touch the cache. Switch it back on and the lines, and the hits, return.
  *Check:* the "Every cache read" query in `logs-insights.md` shows the lines stop and come back, with no deploy; and `terraform plan` afterwards shows no changes (thanks to `ignore_changes`). *New.*

- [ ] **6. Notes and clean-up.** Lesson 7 module 1 in the README, `docs/notes/07-1-configuration.md` (including why no layers), then destroy.

Left out on purpose:
- **Layers**, explained above.
- **Encrypted parameters** (`SecureString`): 06 has no secret yet. The course points to Secrets Manager for real secrets, in phase 4.
- **Powertools' parameter cache:** Python only; step 2 is the Go version.
- **The course's layer rollback script:** no layers to roll back.

#### Module 2 — Circuit breakers and retries

**Scope agreed 2026-10-03, steps agreed 2026-10-13.** Built as a real Go project would do it.

The lesson's four protections, each for a different failure: a **timeout** (a service that hangs), a **retry with backoff and jitter** (a short blip), a **circuit breaker** (a service that is really down), and a **bulkhead** (one slow service dragging the rest down). Its advice: timeouts always; retries for temporary errors, using the SDK's first; a circuit breaker only for an important service you don't control; nothing added just because the pattern is interesting; and the decisions written down.

**Where 06 starts from.** It calls DynamoDB, the cache (lesson 6) and Parameter Store (lesson 7, module 1). The Go SDK already retries with backoff and jitter (decided in lesson 5), but with numbers we never set; the cache already falls back to DynamoDB; each route already has its own Lambda. The cache has had time limits since lesson 6 (1 second to connect, 500 ms per command), and the settings since module 1 (1 second). What's missing is **time limits on DynamoDB**: today a hanging DynamoDB call waits until Lambda's 10 seconds run out, Lambda is stopped, and API Gateway answers with its own error instead of ours.

**The time budget**, which the steps below make true. Lambda allows 10 seconds. One AWS call: 3 attempts × 2 seconds, plus at most 2 waits of 1 second = 8 seconds at worst. And a deadline for the whole request 1 second before Lambda's, so whatever happens, 06 answers itself.

##### Part A — On my machine only

- [ ] **1a. One place for the AWS config.** A small `internal/awsconfig` package with `Load(ctx)`, which calls `config.LoadDefaultConfig`. `db.NewClient`, `storage.NewClient` and the settings' Parameter Store client (module 1) all build their client from it, instead of each loading their own.
  **Why:** every AWS client is made from a settings pack: the Region, the credentials, and how it retries and waits. Steps 1b and 2 change how it retries and waits, for every client; with one place, they change one function, and no client is missed.
  *Check:* `go build ./...` and the unit tests pass; nothing behaves differently yet. *Files:* `awsconfig/awsconfig.go`, `db/client.go`, `storage/client.go`, the settings' client. *New:* one shared AWS config.

- [ ] **1b. Explicit retry settings.** In `internal/awsconfig`, the retries are set instead of left to the defaults, for every client: *standard* mode (backoff with jitter, plus a retry quota so a struggling service isn't flooded), **3 attempts in total**, and at most 1 second between attempts. In Go, `MaxAttempts` counts *all* attempts; Dave's demo shows Python's boto3 counting only the *retries*, so the same number means one more call there. Not *adaptive* mode: the course says it can delay even the first request, and is for a narrow case.
  *Check:* a unit test asks the client what it recorded - its retryer says 3 attempts - as Dave does in the demo. *New.*

- [ ] **2. A time limit per attempt.** In `internal/awsconfig`, the HTTP client stops each attempt after 2 seconds, for all three clients. A timed-out attempt is retried like a throttle, within the 3 attempts. The settings' read keeps its own 1-second limit (module 1, step 2): it's shorter, so it wins.
  *Check:* `go build ./...` and the unit tests pass. *New.*

- [ ] **3. A deadline for the whole request.** Each handler runs with a deadline 1 second before Lambda's own (read from the `ctx` Lambda passes in). When it passes, every call still running stops, and the handler answers - so the caller always gets 06's error, never API Gateway's. In the unit tests there's no Lambda deadline, so none is added.
  *Check:* unit test: a handler given a deadline that has already passed answers 503 from the repository's error, without waiting. *New.*

- [ ] **4. A timeout answers 503, like throttling.** `isThrottled` (lesson 5) becomes `isTemporary`: throttling **or** a timeout. Both clear up on their own, so both are `ErrUnavailable` → 503 "try again later". Anything else stays 500.
  *Check:* unit tests: a throttling error and a timeout error both give `ErrUnavailable`; another AWS error doesn't. *Seen in lesson 5.*

##### Part B — Deploy, check, and write it down

- [ ] **5. See a timeout answer 503 for real.** Like the interlude's red check: set the per-attempt limit to 1 millisecond on purpose, deploy, and call `GET /products/prod_001` - it must answer **503 `service_unavailable` with a `request_id`**, not API Gateway's 502 or 504. Then put it back and deploy again.
  *Check:* 503 from 06 with the limit broken; 200 again once it's back; the end-to-end tests are green. *New.*

- [ ] **6. The decisions, written down.** The course: "resilience trade-offs should be explicit, not buried in code". A short table in the README, one row per service 06 calls - DynamoDB, the cache, Parameter Store, S3 (presigning makes no network call), and the S3 trigger (async: Lambda retries twice; a DLQ waits in "After the course") - with the protection each has and why, and where it was built (the cache's in lesson 6, the settings' in module 1). Then `docs/notes/07-2-resilience.md`, and destroy.
  *Check:* every service 06 calls has a row. 

**Not built, and why** (decided 2026-10-03):
- **A circuit breaker.** The lesson keeps it for an important service you don't control, like a payment provider; for DynamoDB it calls one "overkill". 06 has no such service, and the cache is optional with its own fallback and short timeout. Lesson 5 decided the same. *When to add one:* the day 06 calls a third-party API it depends on, or the logs show a failing cache slowing down many requests.
- **Our own retry loop** (the course's `retry_with_exponential_backoff`, Dave's decorator). The SDK's standard mode already does backoff with jitter, and a loop of our own around it would multiply the attempts: 3 of ours × 3 of the SDK's = 9 calls.
- **Choosing a jitter style** (full, decorrelated, equal). The SDK picks one; there's nothing to choose without our own loop.
- **A bulkhead with reserved concurrency.** Each route already runs in its own Lambda, the simplest bulkhead the course names. Reserving concurrency needs spare concurrency in the account, and nothing has shown one route starving another.
- **The course's checkout degradation** (payment, shipping, inventory, email). 06 has no orders. Its one optional dependency, the cache, already degrades to DynamoDB.
- **Honouring `Retry-After`.** That header comes from third-party HTTP APIs; 06 only calls AWS, through the SDK.

### Lesson 8 — Adding asynchronous processing

The course's *Adding Asynchronous Processing*, two modules: queues and topics (SQS and SNS), then event-driven architecture. The course's Python code is in `aws-skill-builder/training/aws_developer/08-adding_asynchronous_processing/`. Builds on lesson 6's photo trigger, so it comes after lessons 6 and 7.

**Who writes it:** Claude, one step at a time, and I review, as in lessons 6 and 7.

#### Module 1 — Queues and topics

**Scope agreed, 2026-10-04; the steps below are proposed, not agreed yet.** Built as a real Go project would do it.

The lesson in one line: **a queue (SQS) is one job for one worker, kept until it's done; a topic (SNS) is one message for many listeners at once.** Its advice: stay synchronous when the caller needs the answer now; go async for background work or when several things must react; when unsure, start synchronous.

**What 06 builds: a queue for the photo trigger.** In lesson 6, S3 calls the `process_image` Lambda directly. If it fails, Lambda retries twice and then **the event is gone**. With a queue in between (S3 → SQS → Lambda), a failed photo goes back on the queue and is tried again, and after 5 failures it moves to a **dead-letter queue (DLQ)**, kept to be looked at instead of lost. This closes the "DLQ for the S3 trigger" item in "After the course".

**Why no SNS topic here (decided 2026-10-04).** 06 has nothing that needs a "product changed" message yet, and sending one from the API handler has a weak spot: the product saves, the send fails, and the message is lost. The production way publishes from DynamoDB's own record of changes, which belongs to event-driven architecture - module 2. **If module 2 doesn't use SNS, SNS gets built there**, so nothing from this lesson is lost.

##### Part A — Terraform

- [ ] **1. The queue and its dead-letter queue.** `aws-hands-on-06-dev-image-uploads` and `aws-hands-on-06-dev-image-uploads-dlq`, with Dave's numbers: a **visibility timeout** of 60 seconds (while one worker has a message, SQS hides it from the others; AWS says at least 6 × the Lambda's 10-second timeout), and a **redrive policy** that moves a message to the DLQ after 5 receives (AWS says at least 5, so two unlucky blips can't dead-letter a good message). The DLQ keeps messages for 14 days, the longest SQS allows. The DLQ is created first: a queue can only point at one that exists.
  *Check:* `terraform plan` shows the two queues and the redrive policy. *New:* SQS.

- [ ] **2. S3 sends to the queue instead of the Lambda.** The bucket notification from lesson 6 points at the queue. A **queue policy** lets this bucket, and only this bucket, send to it - the queue's version of the invoke permission S3 had on the Lambda, which goes away. *Recap:* a resource policy says who may use a resource; lesson 6's `aws_lambda_permission` was one.
  *Check:* `terraform plan` shows the notification changing, the queue policy added, and the Lambda permission removed. *New.*

##### Part B — The Lambda reads the queue

- [ ] **3. `process_image` takes a batch from the queue.** The handler now gets an SQS event: up to 10 messages, each with an S3 event inside its body (two layers to unwrap). Each photo is saved with lesson 6's `SetImage`. Two things to get right:
  - **Partial batch response:** a failed message is reported by its id and the loop carries on, so only that one is retried - not the 9 good ones with it.
  - **S3's test message:** when the notification is first set up, S3 sends one `s3:TestEvent` message to the queue. It's skipped, not treated as an error.

  Saving the same photo twice is harmless (same key, same values), which matters because a standard queue can deliver a message more than once.
  *Check:* unit tests: a good batch reports no failures; one bad message in a batch is the only one reported; the test message is skipped. *New:* SQS events, partial batch responses.

- [ ] **4. Connect the queue to the Lambda.** An **event source mapping**: Lambda polls the queue itself and calls the function with batches of up to 10 - no polling code of our own. It needs `ReportBatchItemFailures` switched on; without it, Lambda treats a reported failure as success and deletes the whole batch, as Dave shows. The role gets `sqs:ReceiveMessage`, `sqs:DeleteMessage` and `sqs:GetQueueAttributes` on this queue only.
  *Check:* `terraform plan` shows the mapping with `ReportBatchItemFailures`. *New.*

##### Part C — Deploy and check

- [ ] **5. A good photo, and a poison one.** Apply, then upload a photo for a real product: `image_key` appears on it as before. Then upload `products/not-a-product/main.jpg` - a photo for a product that doesn't exist, which fails every time (a *poison message*). Watch it fail 5 times, a minute apart (the visibility timeout), then land in the DLQ, where `aws sqs receive-message` on the DLQ shows it.
  *Check:* the real photo is saved; the poison one is in the DLQ after about 5 minutes, and the main queue is empty. *New.*

  *From course 12, to look at when this lesson is agreed:* make the poison photo an end-to-end test, not only a check by hand. Melissa: "a test that uploads a corrupt image and asserts the failure event arrives in the dead letter queue is worth 10 happy path tests". It waits about 5 minutes for the DLQ, so either the test waits that long or dev uses a shorter visibility timeout.

- [ ] **6. Notes and clean-up.** The end-to-end photo test from lesson 6 still passes through the queue. Lesson 8 module 1 in the README, `docs/notes/08-1-async.md`, the DLQ row removed from "After the course", then destroy.

Not built, and why (decided 2026-10-04):
- **An SNS topic**, explained above: waits for module 2, and is built there if module 2 doesn't use SNS.
- **A FIFO queue:** the order photos are saved in doesn't matter, and saving one twice is harmless, so a standard queue is right.
- **The course's queue-depth scaling script:** Lambda's event source mapping scales the consumers itself.
- **The order workflow with rollback, and the email and SMS messages:** 06 has no orders or customers.
- **Message attributes and long-polling settings:** nothing reads the attributes, and the event source mapping long-polls on its own.

#### Module 2 — Event-driven architecture

**Scope agreed, 2026-10-04; the steps below are proposed, not agreed yet.** Built as a real Go project would do it.

The lesson in one line: **a service announces "something happened" once, and EventBridge's rules send it only to the places that want it.** Unlike SNS, which gives every subscriber a copy, EventBridge picks targets by the event's content. Each target gets retries and a dead-letter queue. The trade-off is *eventual consistency*: the caller is answered before every reaction has happened.

**What 06 builds: a "Product Changed" event, and an email to me when it happens.** This is where SNS gets built, as promised in module 1: the course uses SNS as a target of a rule.

```
Products table ──► DynamoDB Stream ──► EventBridge Pipe ──► event bus ──► rule ──► SNS topic ──► my email
  (the save)       (list of changes)     (connector, no code)  (router)
```

**Why the event comes from the save, not from the API (decided 2026-10-04).** The course's handlers call EventBridge themselves after saving. If the save works and that call fails, the event is lost and nobody knows. Instead, **DynamoDB Streams** records every change to the table as part of the save itself, and an **EventBridge Pipe** (an AWS-managed connector, set up in Terraform, no code) reads those changes and puts them on the bus, retrying until it works. So every `POST`, `PUT` and new photo becomes an event, the API code doesn't change, and no event can go missing between the save and the send. Streams and Pipes are not in the course; they're how production closes that gap.

##### Part A — Terraform: from the save to the bus

- [ ] **1. A stream on the Products table.** `stream_enabled = true` with `NEW_AND_OLD_IMAGES`, so each change record holds the product before and after. Each record says INSERT (`POST`) or MODIFY (`PUT`, or a new photo). The seed script's writes are changes too, so they become events after every apply.
  *Check:* `terraform plan` changes the table in place, nothing replaced. *New:* DynamoDB Streams.

- [ ] **2. The event bus, and a log of everything on it.** A custom bus, `aws-hands-on-06-dev-catalog` - the course's "one bus per business area", and 06 has one area. Plus a catch-all rule that copies every event on the bus into a CloudWatch log group, so I can always see what was announced (as Dave says, the logs are the evidence).
  *Check:* `terraform plan` shows the bus, the rule and the log group. *New:* EventBridge.

- [ ] **3. The pipe.** Source: the table's stream. Target: the bus, with source `catalog.products` and detail-type `Product Changed`. Its own role can read the stream and put events on this bus only. A failed hand-over is retried, then goes to a dead-letter queue. *Recap:* a DLQ keeps what couldn't be delivered, instead of losing it (lesson 8, module 1).
  *Check:* `terraform plan`; after an apply, a `PUT` shows up as an event in the catch-all log. *New:* EventBridge Pipes.

##### Part B — The listener: an email

- [ ] **4. The SNS topic and my email subscription.** `aws-hands-on-06-dev-product-changes`, with a topic policy that lets EventBridge (and only it) publish to it. *Recap:* a resource policy, like lesson 8's queue policy. The email address is a Terraform variable, never in the repo: locally an environment variable, and in CI a GitHub Actions variable. AWS emails a "confirm subscription" link first; nothing arrives until I click it.
  *Check:* `terraform plan` shows the topic, the policy and the subscription. *New:* SNS.

- [ ] **5. The rule.** Matches `catalog.products` events whose change is INSERT or MODIFY, and sends them to the topic. An **input transformer** turns the raw change record into a readable line: "Product *Wireless Headphones* (prod_001) was changed." A **retry policy** and a **dead-letter queue** on the target, as the course does.
  *Check:* `terraform plan` shows the rule, its target with the retry policy and DLQ, and the DLQ's queue policy for EventBridge. *New:* rules, event patterns, input transformers.

##### Part C — Deploy and check

- [ ] **6. Change a product, get an email.** Apply, confirm the subscription, then `POST` a product and `PUT` it: two emails, and both events in the catch-all log. A new photo gives a "changed" email too.
  *Check:* the emails arrive within seconds; the log shows each event with its detail. *New.*

  *From course 12, to look at when this lesson is agreed:* a test of step 5's event pattern, since the course names "incorrect EventBridge event patterns" as a bug only integration tests catch. EventBridge's `TestEventPattern` call checks a sample event against a pattern without deploying anything: a `PUT`'s event should match, and an event of another type shouldn't.

- [ ] **7. Notes and clean-up.** Lesson 8 module 2 in the README, `docs/notes/08-1-async.md` (both modules), then destroy.

Not built, and why (decided 2026-10-04):
- **The API publishing events itself** (the course's `put_events`): it can lose an event, explained above.
- **Three buses** (orders, inventory, customers): 06 has one business area, the catalog.
- **The course's order, inventory and customer events and patterns** (customer tiers, order amounts, states): 06 has no orders or customers.
- **A change history in the `AnalyticsEvents` table** (the course's `analytics_processor`, a light version of event sourcing): agreed to wait; it's in "After the course".
- **Lambda event handlers:** the email needs none - the rule sends straight to SNS.
- **The course's CloudWatch dashboard:** dashboards are phase 6.

### Lesson 9 — Real-time data streaming

The course's *Real-time Data Streaming*, two modules: streaming concepts and Amazon Data Firehose, then transforming and delivering with Firehose. The course's Python code is in `aws-skill-builder/training/aws_developer/09-real_time_data_streaming/`. Comes after lesson 8.

**Who writes it:** Claude, one step at a time, and I review, as in lessons 6 to 8.

**Scope and steps proposed, 2026-10-04; not agreed yet.** Built as a real Go project would do it.

The lesson in one line: **the app hands each event to a Firehose delivery stream and moves on; Firehose collects them for a while (a *buffer*), optionally reshapes them with a Lambda, and writes them to S3 as one file per batch.** No consumer code, nothing to size. Its advice (Joe's): just collecting and delivering → Firehose; several consumers, replay or custom per-event logic → Kinesis Data Streams. And it's *near* real time: the buffer is the delay, traded against cost.

**What 06 builds: a product-view log.** Every successful `GET /products/{id}` sends a `product_view` event to a delivery stream, which writes them into an S3 bucket as gzipped JSON lines, in folders by hour - the course's customer activity, for the one activity 06 has. Module 2 adds a Lambda in the stream that drops test traffic, rejects broken records, and adds the product's name and category.

**Cost:** Firehose has no hourly charge - it bills per GB taken in (each record counted as at least 5 KB), so a few hundred test views cost nothing worth counting. Unlike lesson 6's cache, nothing here bills while idle.

Where I go a different way from the course, on purpose:
- **A failed send never fails the request.** The view log is analytics; the customer asked for a product. A send that fails logs a WARN and the product is still answered, with a short time limit so a slow Firehose can't slow the API down - the same rule as the cache in lesson 6.
- **No user or session id on the event.** The course's events carry `user_id` and `session_id`; 06 has no users until Cognito (phase 4). The event carries the `request_id` instead, so a view can be matched to its log lines.
- **Test traffic is marked by a header, not a `test_` user.** The course drops users whose id starts with `test_`. The end-to-end tests send `X-Traffic-Source: e2e`, the handler copies it onto the event, and module 2's Lambda drops those views.

#### Module 1 — Streaming concepts and Amazon Data Firehose

##### Part A — Terraform, and a test record from the terminal

- [ ] **1. The activity bucket.** A new bucket `aws-hands-on-06-dev-activity-<account-id>` (separate from lesson 6's photos: different data, different rules), all four public-access blocks on, and `force_destroy = true` so the destroy button can delete a bucket full of delivered files.
  *Check:* `terraform plan` shows only the new bucket resources. *Seen in lesson 6.*

- [ ] **2. The delivery stream.** A new `terraform/firehose.tf`: `aws-hands-on-06-dev-product-views`, records sent in directly by the app (the course's *Direct PUT*), delivered to the activity bucket under `product-views/`. Firehose adds `YYYY/MM/DD/HH/` after the prefix by itself - folders by hour, for free. The course's online-store numbers: **1 MB or 60 seconds**, whichever comes first, so a view lands within about a minute. GZIP on. Error logging to a CloudWatch log group (Dave: without it, a failed delivery shows nothing). The buffer encrypted with an AWS-owned key (Dave's "data held inside a service is easy to forget"). Its own role: write objects to this bucket and write to its log group, nothing else. In Terraform, the S3 destination is `extended_s3` - the plain `s3` one was removed from the AWS provider; it's also the one that allows module 2's Lambda.
  *Check:* `terraform plan` shows the stream, its role and the log group; after an apply, `aws firehose describe-delivery-stream` says `ACTIVE`. *New:* Firehose.

- [ ] **3. Send a record by hand.** Dave's demo: three `aws firehose put-record` calls from the terminal, with a newline at the end of each record's JSON. The trap he shows: AWS CLI v2 expects the record's data base64-encoded and refuses plain JSON - `--cli-binary-format raw-in-base64-out` makes the CLI encode it for me.
  *Check:* a minute or so later, `aws s3 ls --recursive` shows a file under `product-views/<year>/<month>/<day>/<hour>/`; `aws s3 cp <file> - | gunzip` prints the three records, one per line. *New.*

##### Part B — The API sends views

- [ ] **4. An `internal/activity` package.** A `View` (time, `event_type` = `product_view`, `product_id`, `request_id`, and `test` for marked traffic), a small `Sender` interface with one `Send(ctx, View)` method, and the Firehose version: `PutRecord` with the JSON and a newline at the end. In Go, the SDK base64-encodes the data itself - step 3's CLI trap doesn't exist here. `go get` the Firehose package and record it in `docs/go-setup.md`.
  *Check:* `go build ./...` runs clean. *New:* the Firehose SDK.

- [ ] **5. `GET /products/{id}` sends a view.** Only after a 200 - a 404 or a 500 is not a view. It's marked `test` when the request has `X-Traffic-Source: e2e`. A failed send logs a WARN and the product is still answered, and the send gets **500 ms**, so a slow Firehose costs a view, never a slow page. When `ACTIVITY_STREAM` isn't set, nothing is sent, as with the cache in lesson 6. *Recap:* the handler gets its repository through an interface so tests can hand it another one (lesson 4); the sender works the same way.
  *Check:* unit tests with a plain struct that keeps what it was sent, or returns an error: a 200 sends one view with the right `product_id`; a 404 sends none; a sender that fails still gets a 200; the header gives `test: true`. *New.*

- [ ] **6. Deploy, and see views land.** `ACTIVITY_STREAM` on the `get_product` Lambda, and `firehose:PutRecord` on this stream only in its role. The end-to-end tests send `X-Traffic-Source: e2e` on their requests. (Inside the VPC from lesson 6, half 2, `get_product` would also need a VPC endpoint for Firehose, billed by the hour like Parameter Store's.)
  *Check:* `GET /products/prod_001` three times; about a minute later, a file in the bucket has three lines, and their `request_id`s match the Lambda's log lines. After an end-to-end run, its views are there too, with `test: true` - module 2 removes them. *New.*

#### Module 2 — Data transformation and delivery

The lesson in one line: **Firehose hands a Lambda each batch before delivering it; the Lambda returns every record with the same id and a result - `Ok` (deliver it), `Dropped` (left out on purpose), or `ProcessingFailed` (broken, written to an error folder instead).** A record whose id doesn't come back counts as failed. A record the code tags as failed is not retried (it would fail the same way); a Lambda that errors or times out is retried 3 times.

##### Part C — The transform Lambda, on my machine only

- [ ] **7. The contract.** `cmd/transform_views`, a handler that takes `events.KinesisFirehoseEvent` and returns `events.KinesisFirehoseResponse` (aws-lambda-go already has both). Every record comes back with its own `recordId`. A Go difference from the course: `Data` is a `[]byte`, and Go's JSON decoding turns Firehose's base64 into bytes by itself, and back on the way out - the decode-and-encode lines Dave calls "the line people forget" happen without me. A record that isn't JSON comes back `ProcessingFailed` with its original bytes, so one bad record fails alone, as in Dave's `except` branch.
  *Check:* unit tests: a good record comes back `Ok` with the same id; a record that isn't JSON comes back `ProcessingFailed` with its bytes unchanged; a mixed batch returns every id. *New:* Firehose transformation.

- [ ] **8. Drop test traffic, reject incomplete records.** `test: true` → `Dropped`. Missing `event_type`, `product_id` or the time → `ProcessingFailed`. The course's filter, with 06's header in place of its `test_` users.
  *Check:* unit tests for each result. *New:* `Dropped`.

- [ ] **9. Add the product's name and category.** Looked up through the repository (the in-memory one in tests), **once per product per batch** - a busy product appears many times in one batch. A product that no longer exists: the view is kept `Ok`, without the fields. A lookup that *fails* (DynamoDB unavailable) makes the whole invocation return an error, so Firehose retries it - it's temporary, so a retry can work; tagging those records failed would skip the retry. Why enrich here and not in the handler, which has the product in hand: the course's point - producers stay simple, the stream decides what an event looks like, and later producers (a list view, a cart) get the same fields without each adding them.
  *Check:* unit tests: the fields are added; two views of one product in a batch make one lookup; a missing product stays `Ok` without them; a failing repository returns an error. *New.*

##### Part D — Terraform, deploy, and check

- [ ] **10. Switch transformation on.** The Lambda (60-second timeout - the console warns below a minute, and a timeout is a failed invocation), its role with `dynamodb:GetItem` on the table only. On the stream: processing turned on with this Lambda, and its own smaller buffer - **1 MB or 60 seconds**, the defaults Dave shows (Lambda's 6 MB request and response limit is why it can't go above 3 MB). The stream's role gets permission to invoke this one function. Failed records go under `errors/`, as the course sets it. The app doesn't change at all.
  *Check:* `terraform plan` shows the Lambda, the stream changed in place, and the stream role's new permission. *New.*

- [ ] **11. See all three results for real.** Apply, then: a `GET` → a delivered line with `product_name` and `category` the event never had. An end-to-end run → none of its views delivered. A broken record sent by hand with the CLI (step 3) → under `errors/`, with the error code and the original data in `rawData`. Then the stream's monitoring tab: delivery success, data freshness about the buffer interval, and the Lambda's successful runs.
  *Check:* all three land where they should; the metrics show no delivery errors. *New.*

  *From course 12, to look at when this lesson is agreed:* turn the broken record into an end-to-end test that polls `errors/` until it shows up, the course's "test your failure paths, not just the happy paths". It waits about a minute for the buffer.

- [ ] **12. Notes and clean-up.** Lesson 9 in the README (what I built, what tripped me up), `docs/notes/09-1-streaming.md`, then destroy.

Not built, and why (proposed 2026-10-04):
- **Kinesis Data Streams:** one destination, no replay, no second consumer - Joe's heuristic says Firehose. It also bills per shard hour.
- **Managed Service for Apache Flink and Amazon MSK:** the course only compares them.
- **`PutRecordBatch`:** each Lambda run answers one request, so there's one view to send. The course's batch call is for a producer holding many events at once.
- **Cart and purchase events, and CSV for Redshift:** 06 has no carts or orders.
- **Redshift and OpenSearch streams** (one stream per destination): they bill by the hour and nothing would read them. S3 is the course's default and its cheapest.
- **SNS fanout to several streams:** there's one stream.
- **A customer-managed KMS key** for the buffer and the files: KMS is phase 4; the AWS-owned key covers the buffer until then.
- **Views of the product lists:** the course's `product_view` is one product.

## Phase 3 — Expand your toolkit

The API in containers (ECS on Fargate) and on EC2 behind a load balancer, resiliency patterns, and integration tests with mocking.

### Lesson 10 — Containerized applications

The course's *AWS Developer - Containerized Applications*: one module, *Container Deployment*, in two lessons. The first is when containers beat Lambda; the second is building an image, storing it in ECR, and running it on ECS with Fargate. The course's code is in `aws-skill-builder/training/aws_developer/10-containerized_applications/`. Comes after lesson 9.

**Who writes it:** Claude, one step at a time, and I review.

**Scope agreed, 2026-10-10: the full build, CI included.** The feature itself would fit Lambda; it's built as a container on purpose, to learn the path. The other options were a shorter version without Part G, or notes only. **Also agreed, 2026-10-11: one platform at a time, picked by a switch.** Lesson 11 runs the same program on EC2, so a variable, `recommendations_platform` (`none`, `fargate` or `ec2`), decides which one is built, and each platform is its own Terraform module. Fargate first (this lesson), destroy, then EC2 (lesson 11), destroy, then I choose the default. **The steps and the three choices below are proposed, not agreed yet; I agree them on the day lesson 10 starts.** I found this lesson hard, so the steps are smaller than usual, and each says **why** it's needed. Nothing is deployed until Part F; before that, every step is checked on my machine or with a `terraform plan`.

#### The lesson in plain words (read this first)

**Lambda or a container.** A Lambda is a function: AWS starts it when a request comes in, and it stops when there's nothing to do. A container is a whole program that **keeps running**, listening on a port and answering requests, like `go run` on a machine that never stops. The course's three signals for a container: the job runs **longer than 15 minutes**, it needs **its own runtime** (exact library or OS versions), or it has to **stay up** (warm connections, a big model kept in memory). Short, event-driven work that can scale to zero stays on Lambda.

**The pieces, in the order they're used:**

| # | Piece | In plain words |
|---|---|---|
| 1 | **Dockerfile** | The recipe: how to build the image. |
| 2 | **Image** | What the recipe makes: my program plus everything it needs to run, packed together. It runs the same on my laptop and in AWS. |
| 3 | **ECR** | A shelf for images in my AWS account. ECS can't reach my laptop, so the image has to be pushed here first. |
| 4 | **Task definition** | The instruction card: which image, how much CPU and memory, which port, which environment variables, where the logs go, which roles. Every change makes a new **revision** (`:1`, `:2`, …), and old ones stay, so I can go back. |
| 5 | **Task** | One running copy of a task definition. It gets its own private IP address. |
| 6 | **Cluster** | A named box the tasks run in. It costs nothing and runs nothing by itself. |
| 7 | **Service** | "Keep 2 tasks running, always." If one dies or fails its health check, the service starts a replacement. |
| 8 | **Fargate** | Who supplies the machine. I ask for a quarter of a CPU and 512 MB, and AWS finds the computer. No servers to patch, which is why it's called serverless containers. |
| 9 | **Load balancer (ALB)** | The one address that never changes. Tasks come and go and their IPs change; the ALB calls `/health` on each one and only sends requests to the healthy ones. |

**Two roles, not one.** This is the part Joe says trips people up:
- the **execution role** is used by ECS itself, *before* my code starts: to pull the image from ECR and to write the logs;
- the **task role** is used by *my Go code*: to read DynamoDB. It's the container's version of a Lambda's role.

Mix them up and the task starts fine but my code gets "access denied", or the image never downloads at all.

**The network (Dave's design).** The load balancer sits in **public** subnets, where the internet can reach it. The tasks sit in **private** subnets, where nothing outside can reach them. The tasks still need a way *out*, to pull their image and send their logs, so a **NAT gateway** lets them call out while nothing can call in.

```text
a request:   curl ──► ALB (public subnet, port 80) ──► task (private subnet, port 8000) ──► DynamoDB
a deploy:    go code ──► docker build ──► image ──► push to ECR ──► terraform apply (a new task definition revision)
             ──► the service starts new tasks ──► they pull the image through the NAT ──► /health passes ──► the old tasks stop
```

#### What 06 builds

**A small recommendations service in Go:** `GET /recommendations/{id}` answers with up to 3 other products from the same category, so `prod_001` gets `prod_002`. It runs as a container on Fargate, 2 copies (one per availability zone), behind a load balancer. The product API stays on Lambda. That's the course's own design: Joe and Melissa keep the API on Lambda and move only the recommendation engine to containers.

**The switch.** Everything that is Fargate lives in one folder, a **module**: a folder of `.tf` files used like a Go function, with inputs (its variables) and outputs. The stack calls it with `count = 1` when `recommendations_platform` is `fargate`, and `count = 0` (nothing built) otherwise. Lesson 11 adds the EC2 module next to it. The front door is shared by both, and costs nothing while the switch is `none`: the load balancer and the NAT only exist when a platform is on. The free pieces (the public subnets) are always there.

```text
terraform/
  registry/                        kept between sessions: ECR (this lesson), the binary bucket (lesson 11)
  *.tf                             the stack as today: Lambdas, API, table, VPC, cache
  recommendations.tf               the switch, the NAT, the load balancer
  modules/
    recommendations-fargate/       this lesson: the tasks' security group, roles, cluster, task definition, target group, listener, service
    recommendations-ec2/           lesson 11
```

**To be honest about it:** in a real project, a service this small would stay on Lambda. None of the three signals apply to it. 06 builds it on Fargate to learn the path from Go code to a running container, which is the whole lesson. The decision rule is still the course's.

**Cost:** this bills by the hour while it's up: the load balancer about $0.025/h, the NAT gateway about $0.05/h plus a little per GB, and the 2 tasks about $0.025/h together. That's roughly **$0.10 an hour**, so destroy straight after each session. With the switch at `none`, none of it is built and none of it bills. The ECR images cost almost nothing (a Go image is about 15 MB).

**Choices to agree:**
1. **Where the image shelf (ECR) lives. Recommended: its own small Terraform folder, `terraform/registry/`, applied once by me and kept between sessions.** The destroy button deletes the whole 06 stack every session. If the repository were part of it, the apply job would have to create the repository, push the image, and only then create the service: a first `terraform apply -target=…` just for the repository. Kept apart, the shelf is already there when CI pushes, and the destroy button stays as it is. It also fits phase 5, where dev and prod run the *same* image. Cost: about a cent a month. *The other way:* everything in the one stack, plus the `-target` apply in CI.
2. **The tasks' way out. Recommended: the private subnets plus a NAT gateway**, Dave's design: the tasks have no public address at all. *The other way:* the tasks go in the public subnets with a public IP, as the course's `08-service_definition.json` does (`assignPublicIp: ENABLED`). It's about $0.05/h cheaper, and the security group still lets only the ALB in, but every task has a public address. The NAT only exists while the switch is on, so the Lambdas inside the VPC can't count on it: lessons 7 and 9's interface endpoints (Parameter Store, Firehose) stay. (Changed 2026-10-11, with the switch; before, the plan was to maybe drop them for the NAT.)
3. **Image tags. Recommended: a new tag for every image, never `:latest`, and the repository refuses to reuse a tag (*immutable* tags).** With `:latest`, the task definition never changes, so Terraform says "No changes" and nothing redeploys. That's the same trap as the Go binaries in `AGENTS.md`. With a new tag each time, a new image means a new task definition revision, and ECS rolls it out. CI tags with the git commit (`github.sha`); my hand pushes are tagged `local-<date-time>`, so I don't have to commit a test change first.

Where I go a different way from the course, on purpose:
- **Docker, not Finch.** Finch's commands are Docker's (`build`, `run`, `tag`, `push`, `login`), Docker is already installed here, and GitHub's runners have it.
- **A Go image, built in two stages.** The first stage has the Go compiler and builds the binary; the second has only the binary, on `distroless/static`, which holds the CA certificates (needed for HTTPS to DynamoDB), a non-root user, and nothing else (not even a shell). About 15 MB, against the course's 236 MB Python image.
- **Terraform, not the console wizard.** Dave's tip, "check these values whenever a wizard builds a load balancer for you", becomes: every value is written down in a `.tf` file.
- **Draining takes 30 seconds, not 300.** When a task stops, the ALB gives its in-flight requests time to finish (Dave's 5 minutes). 06's requests take milliseconds, and every deploy and destroy would wait the full 5 minutes.
- **`/health` only says "the program is up", not "DynamoDB is up".** If it checked DynamoDB, one short DynamoDB problem would make every task fail its health check, and ECS would replace all of them at once, turning a small problem into an outage. (Course 11 argues for the deep check; the trade-off is written out in lesson 11's choice 3.)
- **A failed deploy rolls back by itself** (the *deployment circuit breaker*). The course doesn't show it, but without it a broken image is retried forever.

##### Before starting (I write and apply this myself)

- [ ] **0. Permissions for the CI apply role, for lessons 10 and 11 at once.** In `00-setup/github-oidc/terraform/iam-apply.tf`:
  - add `"ecr:*"`, `"ecs:*"` and `"elasticloadbalancing:*"` (this lesson) and `"autoscaling:*"` (lesson 11) to the `ManageTutorialResources` list, and reword its "all at once so this role only changes once" comment, which is no longer true;
  - add the instance profile actions (`iam:CreateInstanceProfile`, `DeleteInstanceProfile`, `GetInstanceProfile`, `AddRoleToInstanceProfile`, `RemoveRoleFromInstanceProfile`, `TagInstanceProfile`) to `ManageTutorialIAM`, with `instance-profile/aws-hands-on-*` next to the role and policy names (lesson 11);
  - turn the `iam:CreateServiceLinkedRole` statement's one role into a list of four: ElastiCache's (there today), ECS's, the load balancer's and Auto Scaling's (`AWSServiceRoleForECS`, `AWSServiceRoleForElasticLoadBalancing`, `AWSServiceRoleForAutoScaling`). Rename it from `CreateElastiCacheServiceRole` to `CreateServiceLinkedRoles`, and make its comment about all four.
  **Why:** the apply job will push images and create the cluster, the service and the load balancer, and in lesson 11 the Auto Scaling group and the instance profile. And the first ECS cluster, load balancer or Auto Scaling group in an account makes AWS create a role for *itself*, which the `aws-hands-on-*` name limit would block. That's the same as ElastiCache in lesson 6. Both lessons in one change, so `00-setup` is planned and applied once, not twice.
  *Check:* `terraform plan` in `00-setup/github-oidc` shows only the apply role's policy changing; then I apply it. *Seen in lesson 6.*

##### Part A — The Go service, on my machine (free, no AWS)

- [ ] **1. The recommendation rule.** A plain function in a new package, `internal/recommend`: given a product and the products in its category, return up to 3 others, never the product itself, sorted by id so the answer is always the same.
  **Why:** the "business" part is kept apart from HTTP and DynamoDB, so it can be tested with plain data, no fakes. It's a gentle start: plain Go, nothing new.
  *Check:* unit tests: `prod_001` gets `prod_002`, a product alone in its category gets an empty list, and never more than 3. *Files:* `recommend/recommend.go`, `recommend/recommend_test.go`.

- [ ] **2. The HTTP handler.** `RecommendationHandler` in `internal/api`, holding the `ProductStore` interface, with two routes, `GET /health` and `GET /recommendations/{id}`. It uses Go's own router (`http.ServeMux`); since Go 1.22 it reads `{id}` with `r.PathValue("id")`, where the Lambdas read `PathParameters`. A missing product answers 404 in 06's error shape. The `request_id` is the `X-Amzn-Trace-Id` header the ALB adds to every request, which plays the part of API Gateway's request id.
  **Why:** a Lambda gets its request as an event; a container program gets real HTTP requests, so it needs ordinary `net/http` handlers. *Recap:* the handler takes the store through an interface, so the tests hand it the in-memory repository (lesson 4).
  *Check:* unit tests with `httptest`, Go's fake request and response recorder, labelled Arrange / Act / Assert the first time: 200 with `prod_002`, 404, and `/health` 200. *Files:* `api/recommendation_handler.go`, `api/recommendation_handler_test.go`. *New:* `net/http` handlers, `httptest`.

- [ ] **3. The program that listens.** `cmd/recommendations/main.go` reads `PRODUCTS_TABLE` and `PORT` (8000 by default), builds the store with lesson 6's `repository.NewStore` (no cache address), and serves the two routes. `build.sh` skips this folder, because it isn't a Lambda.
  **Why:** a Lambda's runtime calls my handler for me. A container has no runtime around it, so my program has to open the port and answer requests itself, and keep running.
  *Check:* `go run ./cmd/recommendations` with `PRODUCTS_TABLE` set, then `curl localhost:8000/health` answers `{"status":"ok"}`. *Files:* `cmd/recommendations/main.go`, `build.sh`. *New:* a long-running server.

- [ ] **4. Stopping cleanly.** When the program gets `SIGTERM`, it stops taking new requests, finishes the ones in flight (up to 20 seconds), then exits.
  **Why:** ECS stops tasks all the time, on every deploy, scale-in and replacement. It sends `SIGTERM`, waits 30 seconds, then kills the task. Without this, a deploy cuts requests off halfway. Lambda never needed it, because Lambda decides when a function stops.
  *Check:* run it, press Ctrl+C: a "shutting down" log line, then a clean exit. *File:* `cmd/recommendations/main.go`. *New:* signals, `http.Server.Shutdown`.

- [ ] **5. A log line per request.** A small wrapper around the handlers logs one JSON line per request: `method`, `path`, `status`, `duration_ms`, `request_id`. Same `internal/logging` as the Lambdas.
  **Why:** a container writes its logs to stdout, the same as a Lambda, but nothing logs requests for me. Lambda's `START`/`END`/`REPORT` lines don't exist here. The fields go into `docs/logs-insights.md` (the fields table, for the new log group).
  *Check:* each `curl` prints one line with the five fields. *Files:* `cmd/recommendations/main.go`, `docs/logs-insights.md`. *New:* middleware (a handler that wraps another handler).

##### Part B — The image, on my machine (free)

- [ ] **6. The Dockerfile.** In `cmd/recommendations/`, built from the `golang/` folder (it needs the whole module). Stage 1, `public.ecr.aws/docker/library/golang:1.26`, copies `go.mod` and `go.sum` and runs `go mod download` *before* copying the code, then builds a static binary (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64`). Stage 2, `gcr.io/distroless/static-debian12:nonroot`, gets only the binary. A `.dockerignore` keeps `build/` (the Lambda binaries) out.
  **Why:** the image is what ECS runs. Two stages, because the Go compiler (hundreds of MB) is only needed to build. Dependencies before code is Dave's layer-order point, in Go: a code change skips the slow download. The Go image comes from ECR Public, as the course's do, because Docker Hub limits how often an unknown user can pull. Distroless comes from Google's registry (`gcr.io`), where Google publishes it.
  *Check:* `docker build -f cmd/recommendations/Dockerfile -t recommendations:dev .` works, and `docker images` shows about 15 MB. *Files:* `cmd/recommendations/Dockerfile`, `golang/.dockerignore`. *New:* a Dockerfile, a multi-stage build.

- [ ] **7. Run it as a container.** `docker run --rm -p 8000:8000 -e PRODUCTS_TABLE=none recommendations:dev`, then `curl localhost:8000/health`. Then `docker stop`: it sends `SIGTERM`, as ECS does, so step 4's shutdown line appears. Then change one line of Go and build again: Docker reports the dependency layers `CACHED`, Dave's demo.
  **Why:** mistakes in the image (a wrong port, a binary that isn't static, missing certificates) are found here, in seconds and for free, not in AWS after a deploy. `/health` doesn't touch DynamoDB, so no AWS credentials are needed.
  *Check:* `/health` answers; the shutdown line appears on `docker stop`; the second build is mostly cached. *No files.* *New:* running a container, port mapping (`-p mine:its`).

- [ ] **8. The image builds on every push.** The workflow's test job runs the same `docker build` (no push).
  **Why:** a broken Dockerfile is caught on any branch, before the apply button. *Recap:* the test job runs on every push (the interlude).
  *Check:* the test job is green. *File:* the workflow. *Seen in the interlude.*

##### Part C — The image shelf (ECR), kept between sessions

- [ ] **9a. The repository.** A new, small Terraform folder, `terraform/registry/`, with its own state file in the same S3 bucket. In it, `aws-hands-on-06-recommendations`, with scan on push (ECR checks each new image for known security holes; the basic scan is free) and immutable tags. Its address as an output. I run `init`, `plan` and `apply` there myself, once.
  **Why:** choice 1. The shelf has to exist before anything can be pushed, and has to survive the destroy button. *Recap:* a Terraform folder with its own state is what `00-setup/` already does.
  *Check:* `terraform plan` shows 1 resource; after apply, `aws ecr describe-repositories` lists it. *Files:* `registry/providers.tf`, `registry/ecr.tf`, `registry/outputs.tf`. *New:* ECR.

- [ ] **9b. The lifecycle policy.** Dave's two rules: untagged images expire after 1 day (priority 1); of the tagged ones, keep the 10 newest (priority 2, the tag filter `*`, which ECR requires on a tagged rule).
  **Why:** nothing deletes images by itself. Every deploy adds one, and every stored image is paid for. Count, not age, for tagged images: an age rule would delete my last good image after a month without deploys.
  *Check:* `terraform plan`; after apply, the console's "preview" shows nothing to expire yet (Dave's check). *File:* `registry/ecr.tf`. *New:* lifecycle policies.

- [ ] **10. Push an image by hand.** `scripts/push-recommendations-image.sh`: it gets the account id from `aws sts get-caller-identity` (Dave: derive it, don't type it), logs Docker in with `aws ecr get-login-password | docker login --username AWS --password-stdin …`, builds, tags `local-<date-time>`, pushes, and prints the tag.
  **Why:** Docker doesn't understand IAM, only a username and password, so ECR hands out a password valid for 12 hours, and the username is always `AWS`. The tag starts with the registry's address, which is how Docker knows where to push.
  *Check:* the tag is printed and `aws ecr list-images` shows it; a second push after a one-line change says `Layer already exists` for nearly every layer. *File:* `scripts/push-recommendations-image.sh`. *New:* `docker login` with an ECR token; tag and push.

##### Part D — The switch, and the network: a front door and a way out

*Recap:* lesson 6 built the VPC with two private subnets, no way to the internet, and a free gateway endpoint for DynamoDB ([`notes/06-2-vpc.md`](./notes/06-2-vpc.md)).

- [ ] **11a. An internet gateway and two public subnets.** `10.0.101.0/24` in `eu-west-1a` and `10.0.102.0/24` in `eu-west-1b`, with their own route table: "anything not in the VPC goes to the internet gateway", and a link (`aws_route_table_association`) from each public subnet to it. A subnet without one quietly uses the VPC's main route table, and stays private. Always built, whatever the switch says: none of them cost anything.
  **Why:** an internet-facing load balancer has to sit in subnets with a route to the internet, and in at least two availability zones. A subnet is "public" only because of that route.
  *Check:* `terraform plan`. *File:* `vpc.tf`. *New:* internet gateway, public subnets, route tables and their links.

- [ ] **11b. The switch.** A variable `recommendations_platform`, default `none`, with a `validation` block that only allows `none`, `fargate` or `ec2`; and a local, `recommendations_on`, true unless it's `none`.
  **Why:** the agreed one-at-a-time design (top of this lesson). `none` is the default so a plain `apply`, in this lesson's early steps or any later lesson that doesn't need the service, builds none of the billed pieces. The validation turns a typo (`fargte`) into a clear error instead of quietly building nothing.
  *Check:* `terraform plan -var recommendations_platform=fargte` fails with the validation's message; a plain `terraform plan` shows no changes. *Files:* `variables.tf`, `recommendations.tf`. *New:* variable validation.

- [ ] **11c. A NAT gateway, only while a platform is on.** One, in the `eu-west-1a` public subnet, with a fixed public address (an *Elastic IP*), and one new route (`aws_route`) in the VPC's **main** route table, the one the private subnets use since they have none of their own (lesson 6's DynamoDB route is there too): "anything not in the VPC goes to the NAT". All three with `count = local.recommendations_on ? 1 : 0`.
  **Why:** choice 2. The tasks have no public address, but they must reach ECR (for the image) and CloudWatch (for logs). Through the NAT they can call out, and nothing outside can call in. Billed by the hour, hence the `count`: `1` builds it, `0` doesn't. A real production VPC has one per zone; one is enough here. The Lambdas share that table, so while a platform is on they could reach the internet too: harmless, and gone at `none`. DynamoDB still goes through its endpoint, because the more exact route wins.
  *Check:* `terraform plan` shows nothing new; `terraform plan -var recommendations_platform=fargate` shows the NAT, its address and the route. *File:* `recommendations.tf`. *New:* NAT gateway, Elastic IP, `count` to switch a resource on or off.

- [ ] **12. The load balancer's security group.** In, port 80 from anywhere. The rule out to the tasks comes in step 13b, from the module, since the tasks' group lives there. With the same `count` as the NAT.
  **Why:** Dave's "the load balancer is reachable, the tasks are not". It's here, not in the module, because lesson 11's instances sit behind the same load balancer.
  *Check:* `terraform plan -var recommendations_platform=fargate`. *File:* `recommendations.tf`. *Seen in lesson 6.*

##### Part E — ECS on Fargate, in its own module, one piece at a time

Each step here is checked with `terraform plan -var recommendations_platform=fargate` (step 16 onwards adds `-var recommendations_image_tag=test`). Nothing is applied until Part F, so it's fine for the plan to show pieces that can't run yet. File names below are inside `terraform/modules/recommendations-fargate/` unless they say otherwise.

- [ ] **13a. The module, empty.** The folder with a `variables.tf` for its inputs (the name prefix, the VPC and private subnet ids, the table's name and ARN, the load balancer's ARN and security group) and an `outputs.tf`. In `recommendations.tf`, `module "recommendations_fargate"` with `source = "./modules/recommendations-fargate"`, `count = var.recommendations_platform == "fargate" ? 1 : 0`, and the inputs. Inputs are added as later steps need them.
  **Why:** everything that is Fargate in one place, switched on or off as one. A module is to Terraform what a function is to Go: the stack calls it with arguments, and it can't see anything it isn't given.
  *Check:* `terraform init` first (Terraform has to find a new module before it can use it; CI's `init` does it every run), then `terraform plan` shows no changes. *Files:* `variables.tf`, `outputs.tf`, and `terraform/recommendations.tf`. *New:* modules, `count` on a module.

- [ ] **13b. The tasks' security group.** In, port 8000 only from the load balancer's group (an input); out, anything. And the load balancer's rule out: port 8000 to this group.
  **Why:** the tasks only take requests that come through the load balancer. By group, not address, because task addresses change. *Recap:* exactly lesson 6's cache group, which only lets the Lambdas in.
  *Check:* `terraform plan`. *File:* `security_groups.tf`. *Seen in lesson 6.*

- [ ] **13c. The log group and the execution role.** The log group `/ecs/aws-hands-on-06-dev-recommendations`, with a retention period so old logs don't pile up. The execution role `aws-hands-on-06-dev-recommendations-execution`: trusted by `ecs-tasks.amazonaws.com`, with AWS's own `AmazonECSTaskExecutionRolePolicy` (pull from ECR, write logs).
  **Why:** the first of the two roles: what ECS needs *before* my code runs. Without it, the task can't even download its image. *Recap:* a trust policy says who may use a role; the Lambdas' says `lambda.amazonaws.com`.
  *Check:* `terraform plan`. *Files:* `iam.tf`, `ecs.tf`. *New:* the execution role.

- [ ] **14. The task role.** `aws-hands-on-06-dev-recommendations-task`: trusted by `ecs-tasks.amazonaws.com`, allowed `dynamodb:GetItem` on the table and `dynamodb:Query` on its `category-index`, nothing else.
  **Why:** the second role: what my Go code gets. The SDK in the container finds these credentials by itself, as it does in a Lambda.
  *Check:* `terraform plan`. *File:* `iam.tf`. *New:* the task role.

- [ ] **15. The cluster.** `aws-hands-on-06-dev`, with Container Insights explicitly off.
  **Why:** the box the service lives in. Creating it starts nothing and costs nothing (Dave). Container Insights bills per metric; phase 6 is about monitoring.
  *Check:* `terraform plan`. *File:* `ecs.tf`. *New:* ECS cluster.

- [ ] **16. The task definition.** Fargate, `awsvpc` networking, 256 CPU (a quarter of a CPU) and 512 MB, Linux on `X86_64` (Dave: "architecture is not cosmetic"; the image is built for amd64). Both roles. One container: the image from the registry (a `data` lookup by name) with the tag from a new variable, `recommendations_image_tag`; port 8000; `essential`; `PRODUCTS_TABLE` and `PORT` as environment variables; logs to step 13c's group.
  **Why:** the instruction card from the table at the top. The stack's `recommendations_image_tag` defaults to empty, with a `validation` that refuses an empty tag when the switch is `fargate`: a forgotten tag stops the apply instead of deploying something old, and with the switch off nobody has to pass a tag. Locally I pass it with `-var recommendations_image_tag=…`.
  *Check:* `terraform plan -var recommendations_platform=fargate` without a tag fails with the validation's message; with `-var recommendations_image_tag=test` it shows the container definition. *Files:* `ecs.tf`, `variables.tf`, and `terraform/variables.tf`. *New:* task definitions, a validation that reads another variable.

- [ ] **17a. The target group.** Port 8000, target type `ip` (each task has its own address, from `awsvpc`), health check `GET /health` expecting 200, and draining (`deregistration_delay`) of 30 seconds.
  **Why:** the list of healthy tasks the load balancer can send requests to. ECS adds and removes the tasks itself, never by hand. The default health check path is `/`, which every task would fail (Dave).
  *Check:* `terraform plan`. *File:* `alb.tf`. *New:* target groups, health checks.

- [ ] **17b. The load balancer, and its listener in the module.** In `terraform/recommendations.tf`, with the switch's `count`: an internet-facing ALB in the two public subnets with step 12's security group, and the output `recommendations_url` (`http://` plus its DNS name, empty while the switch is `none`). In the module: a listener on port 80 forwarding to step 17a's target group.
  **Why:** the one stable address, shared by both platforms; the listener belongs to whichever module is on, so the switch decides where `:80` leads. No HTTPS yet: it needs a domain name and a certificate (see "After the course"). **The switch only changes from `none`.** To go from Fargate to EC2, apply `none` (or destroy) first. Straight across, the new listener is added while the old one is still draining, and AWS refuses a second listener on port 80 (`DuplicateListener`). Running apply again fixes it.
  *Check:* `terraform plan`. *Files:* `alb.tf`, and `terraform/recommendations.tf`, `terraform/outputs.tf`. *New:* the ALB, listeners.

- [ ] **18a. The service.** On the cluster, with the task definition, `desired_count = 2`, Fargate, in the private subnets, with the tasks' security group, and no public IP.
  **Why:** the part that keeps the tasks running. ECS spreads the 2 copies across the two zones by itself.
  *Check:* `terraform plan`. *File:* `ecs.tf`. *New:* ECS services.

- [ ] **18b. The service behind the load balancer.** A `load_balancer` block (the target group, the container's name and port 8000), a short grace period before health checks count, and a `depends_on` on the listener.
  **Why:** this is what makes ECS register each new task with the target group, and remove it when it stops. The grace period gives a starting task a few seconds before a failed health check counts against it.
  *Check:* `terraform plan`. *File:* `ecs.tf`.

- [ ] **18c. A failed deploy rolls back by itself.** The deployment circuit breaker, with rollback on.
  **Why:** if new tasks keep failing to start or fail their health checks, ECS gives up and goes back to the last working task definition, instead of retrying forever.
  *Check:* `terraform plan`. *File:* `ecs.tf`. *New:* the deployment circuit breaker.

##### Part F — For real, by hand first

- [ ] **19. The first deploy.** In order: step 10's script (it prints the tag), `./build.sh`, then `terraform apply -var recommendations_platform=fargate -var recommendations_image_tag=<the tag>`. Then `curl $(terraform output -raw recommendations_url)/health` and `/recommendations/prod_001`. In the console: 2 tasks running, 2 healthy targets, one in each zone, and the log lines in the new log group.
  **Why:** the whole chain from the top of this lesson, run once by hand so I can see each piece appear.
  *Check:* mine. Both `curl`s answer, `prod_001` gets `prod_002`, and the log line has its five fields.

- [ ] **20. Watch it heal.** With a `curl` loop running, I stop one task by hand (`aws ecs stop-task`; I run it). The service starts a replacement within about 30 seconds, and the loop keeps getting answers from the other task.
  **Why:** Dave's "desired count is a contract, not a starting value". This is what the service is for.
  *Check:* mine. Back to 2 running; no failed `curl`.

- [ ] **21. Roll out a new version.** A small visible change (say, a `count` field in the answer), a new image with step 10's script, and `apply` with the switch at `fargate` and the new tag. The plan shows a new task definition revision; ECS starts 2 new tasks, waits for them to be healthy, then drains and stops the old ones.
  **Why:** this is what every future deploy looks like. The `curl` loop shows the answer change with no failed requests in between.
  *Check:* mine. The new field appears; ECR holds both images; the task definition is at revision 2.

##### Part G — The apply button does it all

- [ ] **22a. The switch on the apply button.** A second `workflow_dispatch` input, `recommendations_platform`, a choice of `none`, `fargate` and `ec2` (`ec2` only works from lesson 11), default `none`. The input's `description` says "change platform only from none", so the rule shows on the button itself. The plan and apply jobs pass it with `-var`, plus `-var recommendations_image_tag=${{ github.sha }}`. On a push there's no input, so the plan job plans `fargate`, the platform being built. The destroy job passes nothing: `terraform destroy` removes everything in the state, whatever the switch says.
  **Why:** the button picks the platform as I pick it locally with `-var`. The plan never pulls the image, so the tag only has to look right.
  *Check:* a push: the plan job is green and shows the Fargate pieces. *File:* the workflow. *New:* a `choice` input feeding Terraform.

- [ ] **22b. The apply job pushes the image, when the switch is `fargate`.** After the Go build, steps with `if: inputs.recommendations_platform == 'fargate'`: log in to ECR (`aws-actions/amazon-ecr-login`), `docker build`, and `docker push` tagged with `github.sha`; then `terraform apply` with the same tag.
  **Why:** the same order as step 19, by machine. The image must be on the shelf before Terraform points the service at it. *Recap:* the apply job already builds the Go binaries before `apply`, for the same reason.
  *Check:* the apply button with `fargate` is green, and ECR has an image tagged with the commit; with `none`, the push steps are skipped. *File:* the workflow. *Seen in the interlude.*

- [ ] **23. End-to-end tests for the service.** In `golang/e2e/`: `/health` answers 200, and `/recommendations/prod_001` contains `prod_002`. The apply job passes `RECOMMENDATIONS_URL` from the Terraform output, as it already does for the API's address; when it's empty (the switch at `none`), the tests skip with `t.Skip`. They only talk to the `:80` door, so lesson 11 reuses them unchanged.
  **Why:** proves the deployed chain works on every apply, not just the first time I tried it. *Recap:* lesson 5's end-to-end tests.
  *Check:* the apply button is green with `fargate` (the tests run) and with `none` (they're skipped). *Files:* `e2e/recommendations_test.go`, the workflow. *Seen in lesson 5.*

- [ ] **24. Notes and clean-up.** Lesson 10 in the README (what I built, what tripped me up), `docs/notes/10-1-containers.md`, then destroy. The ECR repository stays, on purpose (choice 1).

Not built, and why (proposed 2026-10-10):
- **Amazon EKS (Kubernetes):** the course only mentions it, for teams already on Kubernetes; it has more to run and look after.
- **The EC2 launch type:** not having servers to look after is the whole point of Fargate. Phase 3's EC2 lesson covers EC2.
- **Service auto scaling** (the desired count follows a metric): Dave's "in production" advice. A fixed 2 is enough to learn the service; it's in "After the course".
- **HTTPS on the load balancer:** it needs a domain name and an ACM certificate; it's in "After the course".
- **Container Insights:** it bills per metric; phase 6 is about monitoring.
- **Fargate Spot:** cheaper, but AWS can take the task back with two minutes' warning. Not worth it for two tiny tasks.
- **Calling the service through API Gateway:** it needs a VPC link. The course calls the load balancer directly; it's in "After the course".
- **The cache for the service:** one more security group rule and nothing new to learn; the recommendations read two small items.
- **The course's Flask app:** 06 is Go.

### Lesson 11 — Building APIs on Amazon EC2

The course's *AWS Developer - Building APIs on Amazon EC2*: one module in four lessons. First, choosing EC2 or Lambda, instance types, and connecting with SSH or Session Manager. Second, setting up an instance (user data, IAM roles, environment variables). Third, running the API under a process manager (Gunicorn, systemd). Fourth, a load balancer and Auto Scaling. The course's code is in `aws-skill-builder/training/aws_developer/11-building_apis_on_amazon_ec2/`. Comes after lesson 10 and builds on it: same VPC, same load balancer, same Go program, and lesson 10's switch set to `ec2`.

**Who writes it:** Claude, one step at a time, and I review.

**Scope agreed, 2026-10-11: the full build, CI included**, though the store doesn't need EC2; it's built to learn the platform. The other options were notes only, or one instance for one session. **One platform at a time** (agreed the same day): everything EC2 is its own module, built when lesson 10's switch `recommendations_platform` is `ec2`, so Fargate and EC2 are never up together. After this lesson I choose which one is the default. **The steps and the choices below are still proposed, to be agreed on the day lesson 11 starts.** Small steps, each with a **why**, as in lesson 10.

#### The lesson in plain words (read this first)

**EC2 is a whole computer I rent.** Lambda runs a function. Fargate runs a container, and AWS looks after the machine under it. EC2 gives me the machine itself: a Linux server where I choose the operating system, install what I need, and keep it running. It's the most control and the most to look after. Its reasons are the same three as lesson 10's (long jobs, my own runtime, staying up), plus "I need the operating system itself".

**The pieces, in the order they're used:**

| # | Piece | In plain words |
|---|---|---|
| 1 | **AMI** | The disk image a new instance starts from. Amazon Linux 2023 here. |
| 2 | **Instance type** | The size of the computer. `t3.micro` is 2 small CPUs and 1 GB. *Burstable*: it saves up CPU credits while idle and spends them in bursts (Joe's video). |
| 3 | **User data** | A script that runs **once**, as root, the first time the instance boots. It sets the machine up, so nobody has to log in and do it by hand. |
| 4 | **systemd** | Linux's own process manager. It starts my program when the machine boots and restarts it if it crashes. The course's Gunicorn + systemd. |
| 5 | **Instance profile** | How an EC2 instance gets a role. My Go code finds the credentials by itself, as in a Lambda or a container. Never keys in a file. |
| 6 | **Session Manager** | A way in without SSH: no key file, no open port. The instance's agent calls *out* to AWS, and I get a shell through that (Dave's demo). |
| 7 | **Launch template** | The recipe for an instance: AMI, size, role, security group, user data. EC2's version of lesson 10's task definition. |
| 8 | **Auto Scaling group** | "Keep at least 2 instances running, at most 4." It replaces a broken one and adds more when it's busy. EC2's version of lesson 10's service. |
| 9 | **Load balancer** | The same idea as lesson 10, and here the same ALB: the switch decides whether its `:80` door leads to Fargate or to EC2. |

**Two kinds of "fix it by itself":**
- **The program crashes:** systemd restarts it, on the same machine, in 3 seconds.
- **The program is stuck, or the machine is broken:** the load balancer's health check fails, so the Auto Scaling group throws the machine away and launches a new one from the launch template.

**What Go changes.** The course installs Python, `pip`, a virtual environment and Gunicorn with 4 workers. A Go program is one file with no runtime to install, and Go's `net/http` already serves each request in its own goroutine on every CPU core. So the user data only has to download one binary and start it; there's no Gunicorn and no `-w 4`.

```text
a request:  curl ──► ALB :80 ──► instance (private subnet, port 8000) ──► systemd keeps the Go binary running ──► DynamoDB
a deploy:   go build ──► upload the binary to S3 ──► terraform apply (a new launch template version)
            ──► instance refresh: new instances boot, user data downloads the binary, /health passes ──► old instances are terminated
```

#### What 06 builds

**The same recommendations program from lesson 10, now on EC2:** 2 `t3.micro` instances in an Auto Scaling group, in the private subnets, behind lesson 10's load balancer on port 80. Same Go code and same answers, with no change to the Go: the program is started by systemd instead of ECS, and gets its credentials from an instance profile instead of a task role. All of it sits in `terraform/modules/recommendations-ec2/`, built when the switch is `ec2`; with the switch at `fargate` it's lesson 10's tasks instead. Lesson 10 and 11 are the same service on two platforms: what Fargate did for me, and what I do myself on EC2.

**To be honest about it**, as in lesson 10: the store doesn't need EC2, and a real project wouldn't build one service for two platforms. It's done to learn EC2 and compare it with Fargate, and the product API stays on Lambda.

**Cost:** lesson 10's front door (load balancer and NAT gateway, about $0.075/h) plus 2 `t3.micro` instances, about $0.025/h. Roughly $0.10/h, as Fargate, since the two are never up together. Destroy straight after each session.

**Choices to agree:**
1. **What runs on EC2: lesson 10's recommendations program, picked by the switch** (agreed 2026-10-11). *The other ways:* move the product API to EC2, which means rewriting every Lambda handler as an HTTP server (a lot of code, nothing new to learn about EC2); or both platforms up at once on two doors (`:80` and `:8080`), which doubles the cost of a session and makes the plan say "both" everywhere.
2. **How the program gets onto an instance. Recommended: the Go binary from an S3 bucket, started by systemd**, the course's way minus Python. *The other way:* Docker on the instance, running lesson 10's image. That works, but it's containers again, and the course's lesson is the process manager.
3. **What `/health` checks. Recommended: still "the program is up", as in lesson 10, even though this course argues the other way.** Joe and Melissa's story: a check that never touched the database stayed green while customers got 500s, so they made `/health` run a small query. That's right for *their* failure, a connection pool used up on one instance: a deep check finds a problem local to one machine. But when the shared thing fails for *everyone* (DynamoDB has a bad minute), a deep check fails on every instance at once, and the Auto Scaling group throws them all away and launches new ones, which fail too. A short outage becomes a longer one. 06's Go program has no connection pool to use up (the SDK makes HTTPS calls to DynamoDB), so its local failures are the program hanging or dying, and the shallow check catches exactly those. *The other way:* the course's deep check. It's a real trade-off that people argue about, and their checklist (a lightweight check with no side effects, thresholds tuned to the traffic) applies either way.
4. **No SSH at all: Session Manager only**, Dave's verdict: no key pair, no port 22, every session through IAM. The instances are in private subnets, and the NAT from lesson 10 gives the agent its way out to Systems Manager. *The other way:* a key pair and port 22 from my IP, which needs a public address or a bastion host.

Where I go a different way from the course, on purpose:
- **No `dnf update` at boot, and nothing to install.** The AMI is the latest Amazon Linux 2023, and Go needs no runtime. The course's own security note says not to install build tools on servers.
- **The program runs as its own user, not `ec2-user`.** `ec2-user` can `sudo`. If someone breaks into the program, they should land as a user that can do nothing else.
- **CPU credits in *standard* mode.** A `t3` launched by Terraform defaults to *unlimited*, which bills extra when the credits run out instead of slowing down. For a learning stack, slow is better than a surprise bill (Joe's credits, applied to the bill).
- **Deploys through CI, never `git pull` or `rsync` on a server**, the course's own answer in its knowledge check.

##### Before starting (I write and apply this myself)

- [ ] **0. Permissions for the CI apply role: done in lesson 10's step 0.** It added `"autoscaling:*"`, the instance profile actions with `instance-profile/aws-hands-on-*`, and Auto Scaling's own role (`AWSServiceRoleForAutoScaling`). Nothing to change or apply.
  *Recap:* the apply job will create the launch template, the Auto Scaling group and the instance profile, and the first Auto Scaling group in an account makes AWS create a role for itself.
  *Check:* none; ticked with lesson 10's step 0. *Seen in lessons 6 and 10.*

##### Part A — The program as a plain Linux service, on my machine (free)

- [ ] **1. Build the program as a plain binary.** `build.sh` also builds `cmd/recommendations` into `build/server/recommendations` (static, linux/amd64), apart from the Lambdas' `bootstrap` files.
  **Why:** EC2 runs a normal Linux program, with no Lambda runtime and no Docker. Go's single static binary is everything an instance needs.
  *Check:* `./build.sh`; `file build/server/recommendations` says "statically linked"; it runs on my machine and answers `/health`. *File:* `build.sh`.

- [ ] **2. The systemd unit.** `terraform/modules/recommendations-ec2/templates/recommendations.service`: run `/opt/recommendations/recommendations` as the user `recommendations`, with `PRODUCTS_TABLE` and `PORT=8000`; `Restart=always`, `RestartSec=3`; start after the network is up; enabled for boot.
  **Why:** the course's process manager. On boot it starts the program; on a crash it restarts it after 3 seconds. It stops the program with `SIGTERM`, so lesson 10's clean shutdown works here too.
  *Check:* `systemd-analyze verify` on the file (my machine is Linux, so it can check the syntax). *File:* `templates/recommendations.service`. *New:* systemd.

- [ ] **3. The user data script.** `terraform/modules/recommendations-ec2/templates/user-data.sh.tftpl`: create the `recommendations` user, download the binary from S3 with the AWS CLI (already on Amazon Linux), install the unit from step 2, then `systemctl enable --now`. Terraform fills in the bucket, the version and the table name.
  **Why:** every new instance (the first two, a replacement, a scale-out) sets itself up the same way, with nobody logging in. It runs once, at first boot, as root; its output goes to `/var/log/cloud-init-output.log` on the instance.
  *Check:* `bash -n` on the rendered script. *File:* `templates/user-data.sh.tftpl`. *New:* user data.

##### Part B — A shelf for the binary

- [ ] **4. An artifacts bucket in `terraform/registry/`.** `aws-hands-on-06-artifacts-<account-id>`, all public access blocked, next to lesson 10's ECR repository. No age rule to delete old binaries: Dave's point from lesson 10, that an age rule would delete the last good release after a quiet month, matters even more here, since a replacement instance downloads the binary *when it boots*.
  **Why:** the same reason as ECR: it survives the destroy button, and CI uploads before `apply`. A 15 MB binary per deploy costs almost nothing.
  *Check:* `terraform plan`, then I apply it. *Files:* `registry/s3.tf`, `registry/outputs.tf`. *Seen in lesson 6* (an S3 bucket).

- [ ] **5. Upload a binary by hand.** `scripts/push-recommendations-binary.sh`: build, upload to `recommendations/local-<date-time>/recommendations`, print the version.
  **Why:** the binary must be on the shelf before an instance can download it. A new folder per version, so an instance never gets half of an old binary and half of a new one.
  *Check:* `aws s3 ls` shows it. *File:* `scripts/push-recommendations-binary.sh`.

##### Part C — The module, the instance's identity and firewall

Each step from here is checked with `terraform plan -var recommendations_platform=ec2` (step 8a onwards adds `-var recommendations_binary_version=test`). File names are inside `terraform/modules/recommendations-ec2/` unless they say otherwise.

- [ ] **6a. The module, empty.** The folder (steps 2 and 3 already put `templates/` in it) with a `variables.tf` for its inputs (the name prefix, the VPC and private subnet ids, the table's name and ARN, the artifacts bucket, the load balancer's ARN and security group) and an `outputs.tf`. In `recommendations.tf`, `module "recommendations_ec2"` with `count = var.recommendations_platform == "ec2" ? 1 : 0`.
  **Why:** the agreed one-at-a-time design. *Recap:* lesson 10's step 13a, the same shape for the other platform; `terraform init` again so Terraform finds it.
  *Check:* `terraform init`, then `terraform plan -var recommendations_platform=ec2` shows lesson 10's NAT and load balancer, and nothing from Fargate. *Files:* `variables.tf`, `outputs.tf`, and `terraform/recommendations.tf`. *Seen in lesson 10.*

- [ ] **6b. The instance role and its instance profile.** `aws-hands-on-06-dev-recommendations-ec2`: trusted by `ec2.amazonaws.com`; AWS's `AmazonSSMManagedInstanceCore` (for Session Manager); `s3:GetObject` on `recommendations/*` in the artifacts bucket; `dynamodb:GetItem` and `Query` as in lesson 10's task role. An instance profile holds the role.
  **Why:** the course's "never store keys on the instance". An instance can't hold a role directly; the *instance profile* is the small wrapper EC2 needs to attach one.
  *Check:* `terraform plan`. *File:* `iam.tf`. *New:* instance profiles.

- [ ] **7. The instances' security group.** In: port 8000 from the load balancer's group only. Out: anything. **No port 22.** And the load balancer's rule out: port 8000 to this group.
  **Why:** Joe's checklist: traffic only through the load balancer, admin access only through Session Manager. *Recap:* lesson 10's step 13b.
  *Check:* `terraform plan`. *File:* `security_groups.tf`. *Seen in lesson 10.*

##### Part D — One instance first, to look inside

- [ ] **8a. The launch template.** The AMI from AWS's public parameter for the latest Amazon Linux 2023 (x86_64), `t3.micro`, the instance profile, the security group, and the user data with a new variable `recommendations_binary_version`. In the stack, it defaults to empty with a `validation` that refuses it empty when the switch is `ec2`, as lesson 10's image tag. No key pair.
  **Why:** the recipe every instance is launched from. Every change makes a new version, like a task definition revision.
  *Check:* `terraform plan -var recommendations_platform=ec2` without a version fails with the validation's message; with one, it shows the launch template. *Files:* `ec2.tf`, `variables.tf`, and `terraform/variables.tf`. *New:* launch templates, AMIs.

- [ ] **8b. Standard CPU credits.** `credit_specification` set to `standard` in the launch template.
  **Why:** Joe's burstable credits. In *unlimited* mode, a `t3` that runs out of credits keeps going and bills extra; in *standard* it slows down to its baseline.
  *Check:* `terraform plan`. *File:* `ec2.tf`. *New:* CPU credits.

- [ ] **9. An Auto Scaling group of exactly one.** Minimum, maximum and desired all 1, in the private subnets, no load balancer yet.
  **Why:** one instance to look inside before there are two behind a load balancer. An Auto Scaling group from the start, rather than a single instance thrown away later.
  *Check:* `terraform plan`. *File:* `ec2.tf`. *New:* Auto Scaling groups.

- [ ] **10. Inside the instance.** `terraform apply -var recommendations_platform=ec2 -var recommendations_binary_version=<step 5's version>`. Connect with Session Manager, first in the browser, then with `aws ssm start-session` (the CLI needs the Session Manager plugin, as in Dave's demo). Look at `systemctl status recommendations`, `curl localhost:8000/health`, `journalctl -u recommendations`, and `/var/log/cloud-init-output.log`.
  **Why:** to see with my own eyes what user data and systemd did, on a machine with no SSH and no public address.
  *Check:* mine. *New:* Session Manager.

- [ ] **11. Crash it on purpose.** `sudo kill -9` the program: systemd starts it again within 3 seconds, and `journalctl` shows it. Then `sudo systemctl stop recommendations`: it stays stopped, because a deliberate stop isn't a crash.
  **Why:** the course's "automatic recovery", and the difference step 15 needs.
  *Check:* mine.

##### Part E — Behind the load balancer, and healing by replacement

- [ ] **12. A target group for instances.** Target type `instance` (lesson 10's was `ip`), port 8000, `/health` with the course's numbers (2 checks to become healthy, 3 to become unhealthy, every 30 seconds), and 30 seconds of draining.
  *Check:* `terraform plan`. *File:* `alb.tf`. *Seen in lesson 10.*

- [ ] **13. The `:80` listener, in this module.** A listener on port 80 forwarding to step 12's target group, as lesson 10's module has.
  **Why:** the switch decides which module owns the `:80` door, so `recommendations_url` and lesson 10's end-to-end tests stay the same, whichever platform is on. *Recap:* the switch only changes from `none` (lesson 10, step 17b), so apply `none` or destroy before `ec2`.
  *Check:* `terraform plan`. *File:* `alb.tf`. *Seen in lesson 10.*

- [ ] **14. Two instances, replaced when the program stops answering.** Minimum 2, desired 2, maximum 4, attached to the target group, `health_check_type = "ELB"`, and a grace period for the user data to finish.
  **Why:** Joe's "availability floor": 2 instances in 2 zones. With ELB health checks, an instance is replaced when *the program* stops answering, not only when the machine dies; with EC2 checks only, a stopped program would sit there forever.
  *Check:* `terraform plan`. *File:* `ec2.tf`. *New:* ELB health checks for an Auto Scaling group.

- [ ] **15. See it heal, for real.** Apply, `curl` `recommendations_url`, then through Session Manager `sudo systemctl stop recommendations` on one instance. After 3 failed checks the load balancer stops sending it requests; the Auto Scaling group terminates it and launches a new one, which sets itself up and turns healthy. A `curl` loop keeps getting answers from the other instance.
  **Why:** step 11's other half. A crash is fixed on the machine (systemd); a dead program gets a new machine (the Auto Scaling group).
  *Check:* mine; the group's activity history shows the replacement.

##### Part F — Scaling and new versions

- [ ] **16. A scaling policy.** Target tracking on average CPU at 70%, Joe's example. The maximum of 4 is the cost guard rail.
  **Why:** the group adds instances when it's busy and removes them when it's quiet, never below 2 or above 4. AWS makes the CloudWatch alarms for the policy by itself.
  *Check:* `terraform plan`; after apply, the two alarms the policy made. *Optional:* a short load test to watch a scale-out. *File:* `ec2.tf`. *New:* target tracking.

- [ ] **17. Roll out a new version.** An `instance_refresh` on the group: when the launch template changes, the instances are replaced a few at a time, keeping at least half healthy. Then a small visible change, a new binary with step 5's script, and `apply` with the new version.
  **Why:** lesson 10's rolling deploy, EC2 style. Without it, a new launch template version only applies to instances launched *later*; the running ones keep the old binary, and the deploy looks done but isn't (a cousin of `AGENTS.md`'s "No changes" trap).
  *Check:* mine. The answer changes, and the `curl` loop sees no failed requests. *File:* `ec2.tf`. *New:* instance refresh.

##### Part G — The apply button does it all

- [ ] **18a. The binary version in the plan and apply jobs.** Both pass `-var recommendations_binary_version=${{ github.sha }}` next to lesson 10's image tag. On a push, the plan job runs a second `terraform plan` with the switch at `ec2`, so both modules are checked on every push. Destroy needs nothing, as in lesson 10.
  *Check:* a push: the plan job is green and its second plan shows the EC2 pieces. *File:* the workflow. *Seen in lesson 10.*

- [ ] **18b. The apply job uploads the binary, when the switch is `ec2`.** After `./build.sh`, a step with `if: inputs.recommendations_platform == 'ec2'` uploads `build/server/recommendations` to `recommendations/<sha>/` in the artifacts bucket; then `terraform apply` with the same version.
  *Check:* the apply button with `ec2` is green. *File:* the workflow. *Seen in lesson 10.*

- [ ] **19. Lesson 10's end-to-end tests, on EC2.** No new tests: they talk to `recommendations_url`, which now leads to the instances.
  *Check:* the apply button with `ec2` is green, and the tests ran (not skipped). *No files.* *Seen in lesson 5.*

- [ ] **20. Notes and clean-up.** Lesson 11 in the README (what I built, what tripped me up), `docs/notes/11-1-ec2.md` (with the Lambda / Fargate / EC2 comparison: what each did for me, what I did myself), then destroy. The artifacts bucket stays, like the ECR repository.

- [ ] **21. Choose the default platform.** With both built and tried, set the switch's default to `fargate` or `ec2` (or keep `none`, and pick on the button each time), with the reason in the README. The other module stays in the code, one dropdown away.
  *Check:* mine. *Files:* `terraform/variables.tf`, the workflow's input default, `README.md`.

Not built, and why (proposed 2026-10-10):
- **Both platforms up at once, on two doors (`:80` and `:8080`):** one at a time, picked by the switch (decided 2026-10-11). Comparing them is done across two sessions, and in the notes.
- **SSH, key pairs and a bastion host:** Session Manager replaces them (choice 4).
- **EC2 Instance Connect and the serial console:** the course only lists them.
- **VS Code Remote-SSH, and `git pull` or `rsync` deploys:** deploys go through CI, the course's own answer for production.
- **Python, Gunicorn, a virtualenv, "Development Tools":** 06 is one Go binary.
- **A custom AMI** with the program already inside: the course's "for production, consider pre-built AMIs". With one small binary, the download at boot takes a second.
- **Step and scheduled scaling:** the course explains all three; target tracking is the one that keeps a metric at a value, the course's 70% CPU example.
- **Savings Plans and Reserved Instances:** for steady, long-running fleets, not a stack destroyed every session.
- **The instances' logs in CloudWatch:** they stay in the journal, read through Session Manager, as in the course. Shipping them needs the CloudWatch agent; it's in "After the course".
- **Session Manager session logging** (Dave's demo): an account-wide setting, in "After the course".
- **HTTPS on the load balancer:** already in "After the course" (lesson 10).

### Lesson 12 — Integration and advanced testing

The course's *AWS Developer - Integration and Advanced Testing*: one module in two lessons. *Integration Testing* covers mocks (`unittest.mock`, moto, LocalStack, SAM Local), mocking outside APIs, time and environment variables, testing event-driven flows, and end-to-end workflow tests. *Advanced Testing* covers deployment testing, AI-assisted tests, and performance testing. The course's code is in `aws-skill-builder/training/aws_developer/12-integration_and_advanced_testing/`.

**Who writes it:** Claude, one step at a time, and I review.

**Scope and steps proposed, 2026-10-11; not agreed yet.**

#### Why this lesson is small

Lesson 5 already built most of this course. Lesson 12 only adds what's new.

| The course says | 06 already has |
|---|---|
| Integration tests against a stand-in AWS: moto, LocalStack, DynamoDB Local | DynamoDB Local and a Valkey container in CI (lessons 5 and 6). moto is Python-only; DynamoDB Local is the course's own "approach 1" |
| Point the code at the stand-in from the test, not from production code | `DYNAMODB_ENDPOINT`, set only in the integration tests |
| Use dummy credentials, so a broken mock fails instead of writing to the real account | The integration tests use placeholder credentials |
| Assert the side effect, not only the status code | The integration tests read the item back from the table |
| Async tests: poll until the result appears | `waitForImageKey` in the end-to-end tests |
| Smoke tests after every deploy | The end-to-end tests after every apply |
| moto never throttles, so fake the error and expect a 503 | `TestFailReturns503WhenUnavailable` (lesson 5) |
| Tech talk: a slow search was a full-table Scan, fixed with an index | The category search already uses `category-index` |

**What's new for 06:**
1. **Checks on the Terraform before it's applied:** a linter and a security scanner. This is the Terraform version of the course's cfn-lint and cfn-nag.
2. **A coverage floor:** the test job fails if coverage drops. This is the course's `--cov-fail-under`.
3. **A load test, and finding the slowest part:** the course's performance testing and Melissa and Joe's tech talk.
4. **X-Ray, next to CloudWatch metrics and Logs Insights:** the three tools from the tech talk, used on the same load test. Joe says X-Ray wasn't needed for their bottleneck, but it's worth knowing for requests that cross several services. 06's first X-Ray: tracing switched on in API Gateway and the Lambdas, with no code changes.

**Where each tool is used:**

| Tool | Terraform | Console (or CLI) |
|---|---|---|
| **CloudWatch metrics** | nothing to create: Lambda and API Gateway send them by themselves | read the graphs and percentiles |
| **Logs Insights** | nothing to create: it searches the log groups the Lambdas already write to | run the queries; every one I use goes in `docs/logs-insights.md` |
| **X-Ray** | switch tracing on (steps 8a and 8b), so it survives the destroy button | one Lambda by hand first (step 7), then the trace map and the traces |

**Moved to lessons 8 and 9:** the course's event-driven tests (a broken message landing in the DLQ, a test of an EventBridge pattern, a broken record landing in `errors/`). They need the queues and streams those lessons build, so they're noted under the steps they test.

**Cost:** Parts A and B are free; they only change CI. Part C needs the stack up for one session at its usual hourly cost. The load test itself is a few thousand requests, a few cents. X-Ray's first 100,000 traces a month are free.

**Choices to agree:**
1. **The load-testing tool. Recommended: k6.** It's one program (written in Go), the test is a short JavaScript file, and *thresholds* turn a run into pass or fail. *The other ways:* Locust, the course's tool, is Python, so a virtualenv just for this; `vegeta` is Go and very simple, but sends one fixed request at a fixed rate, with no mix of shoppers.
2. **The security scanner. Recommended: Checkov, installed with `pip` at a pinned version**, so CI runs no third-party action. *The other way:* Trivy, which does the same job. tflint runs either way; it's a linter, not a scanner.
3. **Where the load test runs. Recommended: by hand, from my machine.** It's an investigation, run once with someone watching the numbers. *The other way:* a `load-test` choice on the Actions button. That's worth it once there's a baseline to compare every release against, not before.

##### Part A — Checks on the Terraform, in the plan job (free)

- [ ] **1a. tflint, report only.** A `.tflint.hcl` with the AWS ruleset and Terraform's recommended rules, both at pinned versions. In the plan job, before `init`: set up tflint, `tflint --init`, then `tflint`, which doesn't fail the job yet.
  **Why:** `terraform validate` only checks that the files make sense to Terraform. tflint also catches what's legal but wrong: a variable or local nobody uses, deprecated syntax, an instance type that doesn't exist.
  *Check:* a push. The plan job's log lists what tflint found. *Files:* `terraform/.tflint.hcl`, the workflow. *New:* tflint.

- [ ] **1b. Fix what it found, then let it fail the job.** If the fixes are one identical change across many files, it's one step. Otherwise it's split then.
  *Check:* a push. tflint finds nothing, and the plan job is green.

- [ ] **2a. Checkov, report only.** In the plan job, `pip install` Checkov at a pinned version, then scan `terraform/` with `--soft-fail`.
  **Why:** the course's cfn-nag. It flags security problems: IAM policies that allow too much, open security groups, missing encryption. It runs in seconds and needs no AWS access.
  *Check:* a push. The plan job's log lists the findings. *File:* the workflow. *New:* Checkov.

- [ ] **2b. Go through every finding, together.** Each one is either fixed (as its own small step, if it's real) or skipped in `terraform/.checkov.yaml` with a one-line reason. Many will probably point at later lessons, such as customer-managed KMS keys (phase 4), X-Ray tracing (step 8a of this lesson) and dead-letter queues (lesson 8), so the reason names the lesson.
  **A gap already known (found 2026-10-11): the Lambdas' log groups aren't in Terraform.** Lambda creates `/aws/lambda/<name>` by itself the first time a function runs, so the logs never expire and the destroy button leaves them behind, piling up session after session. The fix is an `aws_cloudwatch_log_group` per function (with `for_each`) and a retention period, so Terraform owns them, keeps them a set number of days, and deletes them on destroy. The groups left from earlier sessions already exist, so the first apply would fail on them: delete them by hand first, or `import` them. Checkov may not flag this, since it only checks log groups that are in the code, so it's listed here either way.
  **Why:** the course's "resilience trade-offs should be explicit", applied to security. A skipped check with a reason is a decision; an ignored warning is not.
  *Check:* mine. Every finding is fixed or has a written reason. *File:* `terraform/.checkov.yaml`.

- [ ] **2c. Let it fail the job, and see it go red.** Take out `--soft-fail`. Then, on a branch, add a security group rule that opens port 22 to the world: the plan job goes red. Delete the branch.
  *Check:* red with the open port, green without it. *Seen in the interlude* (a red check on purpose).

##### Part B — A coverage floor (free)

- [ ] **3. Measure first.** `go test -tags unit ./... -coverprofile=coverage.out`, then `go tool cover -func=coverage.out` for the numbers and `go tool cover -html=coverage.out` to see the untested lines in red. Compare with lesson 5's table.
  **Why:** Dave's demo: "measure before deciding". Go measures statements, not branches (the demo's `--cov-branch`), but the HTML view shows an untested `if` branch as red lines anyway.
  *Check:* mine. Lesson 5's table gets today's numbers. *New:* coverage profiles.

- [ ] **4. The floor in the test job.** After the unit tests, a small step reads the total from `go tool cover -func` and fails the job below a number just under today's. `coverage.out` goes in `.gitignore`.
  **Why:** the demo's CodeBuild gate. It isn't a target ("No fixed target" at the top of this plan still stands); it's a floor, so coverage can only stay or go up. I raise it when it goes up.
  *Check:* a push is green. On a branch, a floor of 100 turns it red. *Files:* the workflow, `.gitignore`. *New.*

##### Part C — The load test, read with metrics, Logs Insights and X-Ray (the stack up)

- [ ] **5. Know the limits first.** `aws lambda get-account-settings` shows how many Lambdas may run at once in the account. `aws apigateway get-account` shows the API's request rate limit. Each Lambda's timeout is 10 seconds.
  **Why:** the tech talk's "secondary effects: DynamoDB capacity, Lambda concurrency, connection limits". Load past the concurrency limit only measures throttling, so step 6's numbers come from these.
  *Check:* the numbers are written here. *New.*

- [ ] **6. The k6 script.** `scripts/load-test.js`, the course's shopper in 06's version, with three requests in a 3 : 2 : 1 mix: one product, one category, all products. It sends only `GET`s, so the catalog is unchanged and there's nothing to clean up. Each request is tagged with its route, so the results come per route, and it sends lesson 9's `X-Traffic-Source` header so its views don't count as shoppers. It has two scenarios, chosen with an environment variable: **baseline** (a few users, steady) and **stress** (users added step by step). Thresholds: under 1% errors, and a p95 set from the baseline. I install k6 myself, at a pinned version.
  **Why:** the course's Locust user, written in the tool from choice 1. The mix matters: a real shopper looks at products far more often than at the whole list.
  *Check:* a run with 1 user and 1 iteration against the deployed API passes (in step 9's session). *File:* `scripts/load-test.js`. *New:* k6.

- [ ] **7. X-Ray by hand first, on one Lambda (console).** Apply as usual. In the Lambda console, `get_product` → Configuration → Monitoring and operations tools → turn on **Active tracing**. Call `GET /products/prod_001` a few times, then in CloudWatch open **Trace Map** (the service map) and **Traces** (open one to see its timeline: the Lambda's start-up on a cold start, then the call). Turn tracing off again and destroy.
  **Why:** to see where the switch lives and what a trace looks like before Terraform does it for every Lambda. *Watch out:* when the role lacks the permission, the console adds a policy to the role by itself. That role belongs to Terraform, so look at the role in IAM afterwards. If a new policy is attached, detach and delete it before destroying, or the destroy can fail on a role with a policy Terraform doesn't know.
  *Check:* mine. A trace of `get_product` in the console, and the role back as Terraform made it. *New:* X-Ray.

- [ ] **8a. Tracing on every Lambda (Terraform).** `tracing_config { mode = "Active" }` in the one `aws_lambda_function` block (it covers every function), and AWS's `AWSXRayDaemonWriteAccess` policy attached to each Lambda role with `for_each`, as lesson 6 attached the VPC policy.
  **Why:** step 7 for real. Terraform switches it on every session, after every destroy, and nothing changes behind its back. The permission lets a Lambda send its traces to X-Ray.
  *Check:* `terraform plan` shows every function changing in place, plus one attachment per role. *Files:* `lambda.tf`, `iam.tf`. *Seen in lesson 6* (`for_each` attachments).

- [ ] **8b. Tracing on API Gateway.** `xray_tracing_enabled = true` on the stage.
  **Why:** with it, a trace starts at API Gateway, not at the Lambda, so the timeline shows the whole request, API Gateway's own time included.
  *Check:* `terraform plan` shows the stage changing in place; after the apply, the trace map shows API Gateway → Lambda. *File:* `api_gateway.tf`.

- [ ] **9. The baseline: what normal looks like.** Apply, seed, run **baseline**. Read the same run through all three tools:
  - **k6's summary:** p50, p95 and p99 per route.
  - **CloudWatch metrics:** the tech talk's three numbers (Lambda duration p99, Lambda errors, API Gateway latency p99), plus throttles.
  - **Logs Insights:** duration percentiles per Lambda, and how many cold starts. "Queries to try" in `docs/logs-insights.md` already has the REPORT-line queries; they move up with `pct(@duration, 99)` added.
  - **X-Ray:** the trace map's average time per service, and the slowest traces' timelines. Not every request gets a trace: by default X-Ray *samples* the first request each second and 5% of the rest.

  All four are read in the console (menu names can move a little between console versions):
  - **Metrics:** CloudWatch → Metrics → All metrics → Lambda → By Function Name → `Duration`, with the statistic set to p99; the same for API Gateway's `Latency`. A function's own **Monitor** tab in the Lambda console shows the same graphs, quicker.
  - **Logs Insights:** CloudWatch → Logs → Logs Insights. Pick the log groups, paste the query, set the time range to the run.
  - **X-Ray:** CloudWatch → X-Ray traces → Trace Map, and Traces (sort by response time and open the slowest).

  **Why:** Melissa: "you can't know what's slow if you don't know what normal is". The same run in each tool also shows what each one is good at.
  *Check:* mine. The numbers go in a table in the notes. *Seen in lesson 6* (Logs Insights).

- [ ] **10. Push until something gives.** Run **stress**, up to step 5's limit, and watch where it bends: errors, throttles, or p99. Then find the slowest part:
  - **X-Ray** shows where a slow request spent its time: API Gateway, a cold start, or the function itself.
  - **Logs Insights** goes inside the function: lesson 6's cache log lines already say hit or miss, and in how many milliseconds.

  *Optional:* point the same script at `recommendations_url` in two sessions, once with the switch at `fargate` and once at `ec2`, and on EC2 watch target tracking add an instance (lesson 11's step 16).
  **Why:** the tech talk's next two steps: find the worst operation, then find why.
  *Check:* mine. The slowest operation is named, with the trace or the query that shows it.

- [ ] **11. Fix it, and test again.** Only if step 10 finds something worth fixing. The fix is agreed then, as its own steps. Then the same run again: the tech talk's "you haven't validated it under load". If nothing needs fixing, that's the answer, written down with the numbers.
  *Check:* mine. Before and after numbers.

- [ ] **12. Notes and clean-up.** Lesson 12 in the README (what I built, what tripped me up), and `docs/notes/12-1-testing.md` with:
  - the demo's rules: assert the side effect, not only the status; would this test still fail if the integration broke? pin versions; review every AI-written test;
  - when I'd reach for metrics, Logs Insights or X-Ray.

  Then destroy.

Not built, and why (proposed 2026-10-11):
- **moto, LocalStack and SAM Local:** 06 already uses DynamoDB Local and a Valkey container. moto is Python-only, and Dave's demo shows LocalStack's current releases now need an account and an auth token.
- **Mocking HTTP calls, time and environment variables:** 06 calls no outside API. In Go these are `httptest`, a time passed in as a value (lesson 7's step 2 already does this) and `t.Setenv`.
- **The payment, shipping and checkout tests:** 06 has no orders.
- **The event-driven tests:** moved to lessons 8 and 9, as above.
- **Step Functions' execution history:** 06 has no Step Functions.
- **Reviewing the saved plan before apply** (the course's change set review): the apply job makes a fresh plan and applies it. Applying the exact plan someone reviewed, with an approval, belongs to phase 5's dev and prod environments.
- **Canary deploys with CodeDeploy, and rollback on alarms:** the course calls it "a deeper topic". It needs alarms (phase 6) and fits phase 5's blue-green deployments.
- **Kiro, and a CodeBuild gate:** Claude is already the AI assistant here, and GitHub Actions is the gate (step 4). The course's warning still applies: review every generated assertion.
- **Spike tests, and 24-hour endurance tests:** the stack is destroyed every session, and 24 hours of it costs 24 hours of the stack.
- **X-Ray inside the function** (the DynamoDB call and the cache call as their own bars on the timeline): that needs the Go code to report them, and AWS now points new code to OpenTelemetry for it, not the X-Ray SDK. That's phase 6's "X-Ray and OpenTelemetry tracing". Steps 8a and 8b only need Terraform.
- **The load test in CI:** choice 3.

## Phase 4 — Security

Cognito, IAM roles for access control, Secrets Manager, KMS encryption, and audit logging.

## Phase 5 — Infrastructure & deployment

The course uses AWS CDK and CodePipeline. I do the same ideas with Terraform and GitHub Actions, and the course's CDK code stays in the lesson notes to read:

- Build on the pipeline from the interlude after lesson 4.
- Dev and prod as separate environments, and promoting from one to the other.
- Blue-green deployments.

## Phase 6 — Operations

CloudWatch dashboards and alarms, X-Ray and OpenTelemetry tracing, and cost optimisation.

---

## After the course — A showcase frontend (an idea, 2026-10-11)

A small web page that shows off what the backend does, so the store can be seen and clicked, not only `curl`ed. Not a real shop: no cart, no checkout, no design work. Built **after the whole course** (decided 2026-10-11), so it shows the finished backend, Cognito's login (phase 4) included from the start, and nothing has to be reworked as later lessons change the API.

**Who writes it:** Claude, and I review.

**Stack (my choice):** Vue 3, TypeScript and Vite, tested with Vitest (and Vue Test Utils for components), in `06-online_store_product_catalog_api/frontend/`. `vue-tsc` checks the types.

**What it would show, one page or panel per backend piece:**
- **Lessons 3–4:** the product list, filtered by category (the GSI), a product page, create and update, with the error shape's messages on a bad form (400) and a conflict when two edits race (409, optimistic locking).
- **Lesson 6:** the product's photo through a presigned URL, and an upload form: a presigned PUT straight from the browser to S3, then waiting until the S3 trigger has saved `image_key`.
- **Lessons 10–11:** "you might also like" from the recommendations service, whichever platform the switch has on.
- **Lesson 9:** opening a product page sends a real `product_view` (no `X-Traffic-Source: e2e`), so my clicks land in Firehose.

**What it would need on the AWS side, to agree when it's planned:**
- **Hosting:** a private S3 bucket behind CloudFront (origin access control), in Terraform. CloudFront's free tier covers it.
- **CORS, for real at last:** the Lambdas already send CORS headers, but no browser has used them yet. The image bucket needs its own CORS rule for the browser's upload (lesson 6 skipped it: "`curl` and the Go tests don't need it").
- **The recommendations service over HTTPS:** the load balancer is HTTP only, and a page served over HTTPS may not call an HTTP address (the browser blocks *mixed content*). CloudFront can pass `/recommendations/*` on to the load balancer, so the browser only ever talks HTTPS to CloudFront.
- **The API's address at build time:** Vite bakes `VITE_API_URL` into the files, so the apply job would build the page *after* `terraform apply` (it needs the output), then `aws s3 sync` and a CloudFront invalidation.
- **CI:** a job for `npm ci`, `vue-tsc`, Vitest and the build, on every push.
- **Login:** Cognito's sign-in from phase 4, and the token sent with every request.

## After the course — things it mentions but never builds

When a lesson names something and doesn't build it, it goes here. If no later lesson builds it either, I do it myself at the end.

| What | Where it came up | Why it waits |
|---|---|---|
| **API keys** (basic API security) | the course's description of phase 1 | no phase 1 lesson taught them |
| **A DLQ for the S3 trigger** | lesson 5 taught DLQs; lesson 6 adds 06's first async Lambda | keeps lesson 6 small; now planned in lesson 8, module 1 (S3 → SQS → Lambda with a DLQ) |
| **Upload size limits** | lesson 6's security list | needs a presigned POST instead of a PUT |
| **Virus scanning of uploads** | lesson 6's security list | the course only says "consider" it |
| **IAM authentication on the cache** | lesson 6, Dave's demo: "in production, enable IAM authentication and disable the default user" | the demo leaves it off; the security group does the work |
| **Alarms on the cache's hit rate and memory** | lesson 6's monitoring section | phase 6 is about alarms |
| **A change history of every product** (rule → Lambda → `AnalyticsEvents` table) | lesson 8, module 2: the course's `analytics_processor`, a light version of event sourcing | agreed to wait; the `AnalyticsEvents` table may come with phase 2's analytics lessons (Kinesis). Lesson 9 shows a no-code way: a second rule on lesson 8's bus, sending to a Firehose stream into S3 |
| **An alarm on the view stream's delivery** (fires when delivery to S3 fails or falls behind) | lesson 9, module 2's monitoring section; step 3's terminal check is a one-off, not run in CI (decided 2026-10-04) | phase 6 is about alarms |
| **Querying the view log with Athena** | lesson 9, Dave's demo: Athena reads the gzipped JSON lines as they are | the course mentions it and never queries anything |
| **Service auto scaling** for the recommendations service | lesson 10, Dave's demo: "add service auto scaling, so the desired count follows a metric" | a fixed 2 tasks is enough to learn the service |
| **HTTPS on the load balancer** | lesson 10, Dave's demo: "terminate TLS on the load balancer with an ACM certificate" | it needs a domain name and a certificate |
| **The recommendations through API Gateway** | lesson 10: the course gives the containers their own load balancer, next to API Gateway, so the store has two addresses | one address for both needs API Gateway to call the load balancer through a VPC link; the course doesn't do it either |
| **The EC2 instances' logs in CloudWatch** (the CloudWatch agent) | lesson 11: the course reads them with `journalctl` on the instance | phase 6 is about monitoring |
| **Session Manager session logging** to CloudWatch | lesson 11, Dave's demo: every session and command recorded | an account-wide setting; phase 4 is about audit logging |
