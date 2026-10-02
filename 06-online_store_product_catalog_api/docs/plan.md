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
    internal/api/             ProductHandler (one method per route) and the response helpers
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

- [ ] **5. Smoke test.** At the end of the apply job, a few real requests to the deployed API: `GET /products` and `GET /products/prod_001` must answer 200 (`curl --fail`), with a few retries for the seconds API Gateway needs after a deploy. If they don't, the job goes red — so "Apply complete" can't hide a broken API, like a Lambda without permission to read the table. Lesson 5 grows it into the end-to-end tests (step 11).
  *Check:* a normal run is green; with the `PRODUCTS_TABLE` variable briefly removed from `lambda.tf`, the job goes red. *New.*

- [x] **6. The destroy button.** **destroy**: `terraform destroy` with the apply role — the end-of-session clean-up without a terminal.
  *Check:* the URL no longer answers. *Seen in 02b.*

- [x] **7. Notes.** A short pipeline section in the README, and the places that still say "pipeline in phase 5": the root `README.md` and the 06 section of `AGENTS.md`.
  *Check:* nothing in the repo still describes 06 without a pipeline.

### Lesson 5 — Testing and error handling

The course's *Testing and Error Handling*, two modules. What I learnt is in [`notes/testing.md`](./notes/testing.md) and [`notes/error-handling.md`](./notes/error-handling.md). The course's Python code is in `aws-skill-builder/training/aws_developer/05-testing_and_error_handling/`.

**Done, 2026-10-02:** all 23 steps, deployed, checked for real, and destroyed. Both modules as a list to go through on a new project: [`notes/checklist.md`](./notes/checklist.md).

#### Module 1 — Testing, in three tiers

The testing pyramid from the course: many fast tests at the bottom, a few slow ones at the top. Each tier runs at a different stage:

| Tier | Tests | Runs where | Runs when |
|---|---|---|---|
| **Unit** | my Go logic, with the in-memory catalog instead of DynamoDB | my PC and GitHub Actions | `go test ./...`, and every push |
| **Integration** | the real DynamoDB code, against DynamoDB Local | GitHub Actions only | every push |
| **End-to-end** | the deployed API, through API Gateway | GitHub Actions only | after every apply |

So locally I only ever run the unit tests. Nothing needs Docker on my machines.

##### Unit tests

Check coverage at any point with `go test ./... -race -cover`, run from `golang/`.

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
  *Check:* `go test ./...` passes.

- [x] **3. `Update` tests.** 200 with the version bumped; 404 for a missing product; 409 on a stale version; 400 without a version.
  *Check:* `go test ./...` passes.

- [x] **4. `Query` tests.** All products; one category; `[]` for an unknown category.
  *Check:* `go test ./...` passes.

- [x] **5. CORS on every answer.** One table-driven test: the CORS headers are on 200, 201, 400, 404 and 409, not only on success. A header missing on errors breaks a browser.
  *Check:* `go test ./...` passes. *New.*

- [x] **7. The 500 path.** A small `brokenStore` whose methods all return an error. The handler must answer 500 with the generic message, never the real error. A plain struct, not a mock library.
  *Check:* `go test ./...` passes. *New.*

###### `internal/repository`, in-memory catalog — decent: the insert and update rules

No dedicated step: steps 2 and 3 already exercise `InsertProduct` and `UpdateProduct` through the handler, since the handler tests use the in-memory catalog as their data.

###### `internal/models` — 100%, reshaped into a table

- [x] **6. Validation as a table.** `Validate()` is checked against six example products, in one test with a list of named cases: two good products, three each broken in one way (empty title, negative price, unknown category), and one broken in all four ways at once. Each case is named, so `go test -v` points straight at which product failed.
  *Check:* `go test -v` names each case. *New.*

###### Wrap-up

- [x] **8. Coverage report.** No new tests - a check that nothing got missed, and a way to actually see the gaps instead of just a percentage:
  - `go test -coverprofile=cover.out -coverpkg=./... ./...`, from `golang/`. The `-coverpkg=./...` matters: without it, code that one package's tests run through another package (the handler tests run the in-memory catalog) doesn't get counted.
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
  - Without the tag - `go test ./...`, what runs locally and everywhere else in CI - Go skips the file completely, as if it doesn't exist.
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

The smoke test from the interlude already calls the deployed API, so it grows into the end-to-end tests - but in Go, not bash. Chaining requests and pulling values out of a JSON response (the new product's id, its version) is exactly where bash gets unreadable fast, and Go already has `net/http` and `encoding/json` for that. This reuses the same idea as the integration tests: a build tag, `//go:build e2e`, so it's excluded from every other `go test ./...` run and only runs when asked for.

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
  *Check:* `API_URL=<dev URL> go test -tags e2e ./golang/e2e/...` passes, run by hand against the deployed dev API. *New.*

- [x] **12. Run it in GitHub Actions.** Rename the workflow step `Smoke test` → `End-to-end tests`, and replace its `curl` lines with `API_URL=$(terraform output -raw api_url) go test -tags e2e ./golang/e2e/...`. The same "give API Gateway a few seconds after a deploy" idea as the old `curl --retry` flags, but now it's the test's own retry logic instead of a curl option.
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
  *Check:* `go test ./...` passes, after updating any test that reads the old `{"error": "…"}` shape. *New.*

- [x] **14. Validation problems as a list.** Today they're joined into one string (`"Validation failed: title: …, price: …"`), and a client has to cut it apart to find the broken field. Instead: `"details": ["title: …", "price: …"]`, with the message just `"Validation failed"`. A small helper next to `reject()` builds it.
  *Check:* a unit test: the course's bad example answers 400, code `validation_error`, and four entries in `details`. *New.*

- [x] **15. The request id in every error.** Lambda gives each call an id; `lambdacontext.FromContext(ctx)` reads it (part of `aws-lambda-go`, so nothing to `go get`). `reject()` and `fail()` take `ctx` and add `"request_id"`, so a customer's complaint can be matched to my logs.
  *Check:* a unit test with a context from `lambdacontext.NewContext` gets that id back in the body. *New.*

- [x] **16. Look at them side by side.** One table test that sends a request for each error (400, 404, 409, 500) and prints each body with `t.Log`, so `go test -v` shows them all together.
  *Check:* every error has the same shape, and none shows internal details (table names, AWS error text).

##### Better logs

- [x] **17. The request id on every log line.** The WARN lines from `reject()` and the ERROR lines from `fail()` carry `request_id`: the same one the caller got back.
  *Check:* `go test -v` shows `request_id=…` on the log lines. (Tests print plain text; the Lambdas print JSON, because `logging.Setup()` only runs in `main`.) *New.*

- [x] **18. Log enough to debug, and nothing personal.** `fail()` lines also name the operation and the product id (`"op": "update_product", "id": "prod_001"`). A quick read of every log call: no request bodies, and nothing personal. (`callerARN` stays out of the logs.)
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
