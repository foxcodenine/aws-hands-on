# 06 — Online store's product catalog API: build plan

**Continue here:** [Lesson 10 — 22f. Deploy the latest numbered release with Terraform](#current-step). I’ll finish the manual platform check for 22a during 22f. The 2026-12-29 plans showed 161 additions with Fargate and 140 with the default platform, with no changes or deletions. My confirmations for steps 15, 17 and 18, including the diagram reviews, are still open. My 9a plan result, overall step 8 `test` job, step 0 checks and Lesson 9 step 4a code review are also open.

I build my own version of the Skill Builder *AWS Developer* product catalog, one lesson at a time, using Go, Terraform and GitHub Actions. I keep the course notes and Python/CDK samples in `aws-skill-builder/` for reference.

For a new session, read the [session handover](./handover.md) for the current code, decisions and unconfirmed checks. The checkboxes below remain the record of progress.

## How I work on it

- I build one small step at a time and check it works before moving on.
- I keep each step to one or two new ideas. I split larger changes into sub-steps.
- I run `./build.sh` and all Terraform commands myself. Build before each apply: Terraform only zips the compiled binaries.
- I **destroy the dev stack at the end of each session** and apply again when needed. Some services bill even while idle.
- I use **dev only until phase 5**, when I add multiple environments.
- I keep the code simple and test every handler path. Coverage reports help find gaps; there is no fixed target at this stage.

**New** marks an idea I haven't used before. **Seen in 05** points back to [tutorial 05](../../05-multi_lambda_crud_with_api_gateway/README.md).

## Layout

I follow tutorial 05's layout. These are the main folders and files:

```text
06-online_store_product_catalog_api/
  README.md                    what I built and how to run it
  golang/
    cmd/<name>/main.go          one entrypoint per Lambda
    internal/
      api/                     API and S3 handlers, plus response helpers
      models/                  product data and input validation
      repository/              DynamoDB product operations, caching and a test store
      db/                      DynamoDB client setup
      storage/                 S3 client setup, photo links and object keys
      cache/                   Valkey client and an in-memory cache for tests
      settings/                cache settings, Parameter Store reads and five-minute reuse
      logging/                 JSON logs for CloudWatch, copied from 05
    e2e/                       tests against the deployed API
    http/products.http         requests I run by hand
    build.sh                   build each Lambda's bootstrap binary
  terraform/                   AWS resources and remote state configuration
  scripts/seed-products.sh     load the three sample products
  docs/                        this plan, commands, notes and diagrams
```

Unit and integration tests sit beside the code they test. End-to-end tests live in `golang/e2e/`.

Workflow: [06-online_store_product_catalog_api.yaml](../../.github/workflows/06-online_store_product_catalog_api.yaml).

---

## Phase 1 — Build an API

Build the product API with Lambda, API Gateway and DynamoDB: product routes, validation, error handling, and the table and category index.

Keep API keys under **After the course**.

### Lesson 3 — Building your first serverless API

Course reference: [Building your first serverless API sample code](../../aws-skill-builder/training/aws_developer/03-building_your_first_serverless_api/sample_code/).

Build and deploy the API using an in-memory catalog. Keep `POST` and `PUT` returning 501 Not Implemented until lesson 4 adds DynamoDB writes.

Target routes:

```text
API Gateway (REST API, stage: dev)
  ├─ GET     /products            → query_products   (list, optional ?category=)
  ├─ POST    /products            → insert_product   (501 until lesson 4)
  ├─ OPTIONS /products            → options          (CORS preflight)
  ├─ GET     /products/{id}       → get_product
  ├─ PUT     /products/{id}       → update_product   (501 until lesson 4)
  └─ OPTIONS /products/{id}       → options
```

Build locally in Part A, deploy one route in Part B, then add the rest in Part C.

#### Part A — The handlers, on my machine only (no AWS)

- [x] **1. Project setup.**

  - Create `golang/`.
  - Run `go mod init` inside it.
  - Copy `internal/logging` from 05.
  - Add dependencies like `aws-lambda-go` when a step first needs them.

  **Check:** from `golang/`, `go build ./...` and `go vet ./...` run clean. *Seen in 05.*

- [x] **2. Product model and in-memory catalog.**

  - Add `Product` in `internal/models`.
  - Add the three sample products (`prod_001`–`prod_003`) in `internal/repository`.
  - Provide `GetProduct`, `GetAllProducts` and `GetProductsByCategory`.

  **Check:** `go vet ./...` runs clean. *New:* the in-memory stand-in.

- [x] **3. Response and error helpers.**

  - Add helpers in `internal/api` for the status, JSON body and CORS headers.
  - Leave the body empty when none is supplied.
  - Use `{"error": "Product not found"}` for errors at this stage.

  **Check:** `go vet ./...` runs clean. *New:* CORS headers.

- [x] **4. First handler: `get_product`.**

  - Add `ProductHandler.Get`.
  - Add the Lambda entrypoint in `cmd/get_product/main.go`.
  - Return 400 for a missing ID, 404 for an unknown product, and 200 with the product.
  - Introduce the `main()`/`run()` split in lesson 4, when DynamoDB startup can fail.

  **Check:** `go build ./...` runs clean; step 9 checks the deployed route with `curl`. *Seen in 05.*

- [x] **5. `build.sh`.**

  - Add a script that compiles each `cmd/` program into its own `bootstrap` binary.
  - Run it before each Terraform apply.

  **Check:** `./build.sh` produces `build/get_product/bootstrap`. *Seen in 05.*

#### Part B — Terraform, and deploy one endpoint

Deploy `GET /products/{id}` first to check one complete route before adding the others.

- [x] **6. Terraform base.**

  - Set up `providers.tf`.
  - Configure state in the shared S3 bucket.
  - Add variables, including the `dev` environment.
  - Create the Lambda execution role.

  **Check:** `terraform init` and `terraform plan` run clean. *Seen in 05.*

- [x] **7. The `get_product` Lambda.**

  - Use Terraform to zip the compiled `bootstrap` binary.
  - Create the Lambda with runtime `provided.al2023` and handler `bootstrap`.

  **Check:** the plan shows one Lambda to create. *Seen in 05.*

- [x] **8. API Gateway for the first route.**

  - Create the REST API with `/products` and `/products/{id}`.
  - Connect `GET /products/{id}` to `get_product` using Lambda proxy integration.
  - Add permission for API Gateway to invoke the Lambda.
  - Publish a deployment on the `dev` stage.
  - Output the API's base URL.

  **Check:** the plan shows the API resources and a stage called `dev`. *Seen in 05.*

- [x] **9. First deploy.**

  - Run `./build.sh` from `golang/`.
  - Then run `terraform apply` from `terraform/`.

  **Check:** `curl $API_URL/products/prod_001` returns the product, an unknown ID returns 404, and the API's base URL ends in `/dev`.

#### Part C — The rest of the endpoints

For each step, add the handler and entrypoint in `golang/`, plus the Lambda and API routes in `terraform/`.

- [x] **10. `query_products`.**

  - Add `GET /products` to list all products.
  - Filter by category when the optional `category` query parameter is supplied.

  **Check:** `curl $API_URL/products` lists all products; `curl "$API_URL/products?category=Electronics"` lists only Electronics products. *New:* query-string filtering.

- [x] **11. `options` and CORS preflight.**

  - Connect one `options` Lambda to `OPTIONS /products` and `OPTIONS /products/{id}`.
  - Return CORS headers so the browser can check whether the API request is allowed.

  **Check:** `curl -X OPTIONS $API_URL/products -v` shows the CORS headers. *New:* CORS preflight.

- [x] **12. `insert_product` and `update_product` as placeholders.**

  - Add `insert_product` for `POST /products`.
  - Add `update_product` for `PUT /products/{id}`.
  - Return 501 Not Implemented from both until lesson 4 adds the write operations.

  **Check:** both routes return 501. *New:* 501 placeholders.

#### Part D — Finish the lesson

- [x] **13. Minimal tests.**

  - Test the response helpers: CORS headers, the `{"error": ...}` shape and the empty body.
  - Test `get_product`: 400, 404 and 200.
  - Test the category filter.

  They use the in-memory catalog as their data, so they need no fakes and no AWS.

  **Check:** `go test -tags unit ./...` passes.

- [x] **14. Notes and clean-up.**

  - Write a short `README.md`: what I built and what tripped me up.
  - Run `terraform destroy`.

  **Check:** the URL no longer answers.

### Lesson 4 — Adding data to your API

Course reference: [Adding data to your API sample code](../../aws-skill-builder/training/aws_developer/04-adding_data_to_your_api/sample_code/).

Use DynamoDB to store products, in two modules:

- **Module 1 — DynamoDB Fundamentals:** read products from a real `Products` table.
- **Module 2 — Implementing Data Operations:** make `POST` and `PUT` validate input and write to the table.

Keep the in-memory catalog as test data.

#### Module 1 — DynamoDB Fundamentals

Move `GET /products` and `GET /products/{id}` from the in-memory catalog to the `Products` table. Keep `POST` and `PUT` returning 501 until module 2.

Two course topics work differently in Go:

- **Prices:** the Go SDK converts between `float64` and DynamoDB numbers, so there is no Python `Decimal` conversion to write.
- **DynamoDB access:** the Go SDK uses a client, so there is no boto3 "resource vs client" choice.

Keep the existing structure: handlers in `internal/api`, database operations in `internal/repository`, and response helpers in `internal/api/response.go`.

##### Part A — Go, on my machine only

- [x] **1. The stored product.**

  - Rename `name` to `title`, following the course because `name` is a reserved word in DynamoDB expressions.
  - Add `description`.
  - Add the audit fields: `created_at`, `created_by`, `updated_at` and `updated_by`.
  - Add `dynamodbav` tags to map the fields to DynamoDB attributes.
  - Update the in-memory catalog and tests to match.

  Use this model for both modules.

  **Check:** `go test -tags unit ./...` passes. *New:* DynamoDB reserved words.

- [x] **2. A small interface for the handlers.**

  - Define an interface with the three read methods.
  - Add a `ctx` parameter and an `error` return to each method, because database calls can fail.
  - Make `ProductHandler` use the interface.
  - Update the in-memory repository to satisfy it, so tests can keep using it.

  **Check:** `go test -tags unit ./...` passes. *New:* repository interfaces.

- [x] **3. DynamoDB repository.**

  - Add the DynamoDB client setup in `internal/db`, following 05.
  - Name the DynamoDB repository `ProductRepository` and the in-memory one `MemoryProductRepository`.
  - Use `GetItem` to read one product by ID.
  - Use `Scan` to list all products, as in the course. This is suitable for the three sample products, but not a real catalog.
  - Use `Query` on `category-index` to filter by category.
  - Read the table name from `PRODUCTS_TABLE`.

  The repository names leave room for other tables later, such as an `OrderRepository`.

  **Check:** `go vet ./...` runs clean. *Seen in 05; new:* querying a GSI.

- [x] **4. 500 for errors.**

  - Use 05's `fail` helper to log the real error.
  - Return 500 with "Internal server error" to the caller.
  - Use the `main()`/`run()` split to handle errors when creating the DynamoDB client at startup.

  The course returns exception text in the response, although its demo warns against exposing it.

  **Check:** `go build ./...` runs clean. *Seen in 05.*

##### Part B — Terraform, and deploy

- [x] **5. Products table.**

  - Create `aws-hands-on-06-dev-products` in Terraform.
  - Use `id` (string) as the partition key.
  - Add a `category-index` GSI on `category`.
  - Use on-demand billing.

  **Check:** `terraform plan` shows the table and its index. *Seen in 05; new:* the GSI.

- [x] **6. Connect the Lambdas to the table.**

  - Set the `PRODUCTS_TABLE` environment variable to the table name.
  - Grant read permissions (`GetItem`, `Query`, `Scan`) on the table and its indexes.

  **Check:** `terraform plan` shows the policy and the updated functions. *Seen in 05.*

- [x] **7. Seed script.**

  - Create `scripts/seed-products.sh` to put the three sample products into the table.
  - Run it after every apply, because destroy deletes the table and its data.

  **Check:** `aws dynamodb scan` shows three items.

- [x] **8. Deploy.**

  - Run `./build.sh` from `golang/`.
  - Run `terraform apply` from `terraform/`.
  - Run the seed script.

  **Check:** the `GET` requests in `products.http` return the same products as in lesson 3, now from DynamoDB with `title`.

#### Module 2 — Implementing Data Operations

Make `POST` and `PUT` validate input and write to the table. Reads are already covered by module 1.

The course uses Python's Pydantic and Powertools parser, plus a CDK stack. For this Go version:

- Validate the four input fields with a plain `Validate` method.
- Reuse the table's Terraform from module 1 and add write permissions in step 13.

##### Part C — Writes, on my machine only

- [x] **9. Input and validation.**

  - Add `ProductInput` with `title`, `category`, `description` and `price`.
  - Add a `Validate` method that returns one message per invalid field.
  - Require a title of 1–200 characters and a description of 1–1000 characters.
  - Require a price above zero.
  - Allow these categories: `Electronics`, `Audio`, `Computers`, `Accessories` and `Home`.
  - Seed the mug as `Home`. The course uses `Home Goods`, which is outside its allowed list.

  **Check:** `go vet ./...` runs clean. *New:* input validation.

- [x] **10. Real `POST`.**

  - Parse the JSON body; return 400 if it is invalid JSON.
  - Reject a client-sent `id` with 400.
  - Validate the input; return 400 with the field messages if validation fails.
  - Generate a UUID for the product ID.
  - Fill in the audit fields, using the user ARN from the request context or `unknown`.
  - Save with `PutItem` and `attribute_not_exists(id)`; return 409 if the ID already exists.
  - Return 201 with the stored product.

  **Check:** `go build ./...` runs clean. *Seen in 05; new:* the conditional write, and 201.

- [x] **11. Real `PUT`.**

  - Validate the request body.
  - Use `UpdateItem` with `SET` for `title`, `category`, `description` and `price`.
  - Set `updated_at` and `updated_by`.
  - Require `attribute_exists(id)`; return 404 if the product is missing.
  - Keep `created_at` and `created_by` unchanged.
  - Use `ReturnValues: ALL_NEW` to get the stored product and return it with 200.

  **Check:** `go build ./...` runs clean. *Seen in 05.*

- [x] **12. Optimistic locking (optional).**

  - Add a `version` number to each product.
  - Send the version read by the client with each `PUT`.
  - Allow the update only if the stored version still matches.
  - Return 409 with "modified by another user" if the versions differ.

  The course describes this but leaves it out of its code.

  **Check:** two `PUT`s with the same old version: the second gets 409. *New:* optimistic locking.

##### Part D — Terraform, deploy, and finish

- [x] **13. Least-privilege roles.**

  - Split the shared Lambda role into a read role and a read-write role.
  - Give the read Lambdas the read role with `GetItem`, `Query` and `Scan`.
  - Give `insert_product` and `update_product` the read-write role, adding `PutItem` and `UpdateItem` to the read permissions.

  This matches the course's `grant_read_data` and `grant_read_write_data`.

  **Check:** `terraform plan` shows the two roles, and each function on the right one. *New:* a role per kind of Lambda.

- [x] **14. Deploy and try the writes.**

  - Run `./build.sh` from `golang/`.
  - Run `terraform apply` from `terraform/`.
  - Run the seed script, giving each sample product `version: 1`.

  Add and run these requests in `products.http`:

  - A valid `POST`: 201 with the new product.
  - The course's bad `POST` example: 400 with four field messages.
  - A `POST` with a client-sent `id`: 400.
  - A `PUT` with the current version: 200.
  - The same `PUT` again, with the now-stale version: 409.
  - A `PUT` with no version: 400.
  - A `PUT` on a missing product: 404.
  - A `GET` of the new product: 200 with the product.

  **Check:** every request answers as listed.

- [x] **15. Minimal tests.**

  - Test that valid input passes validation.
  - Test that the course's bad example fails on exactly four fields: title, category, description and price.

  The course shows three errors, but its example also leaves out the required description.

  **Check:** `go test -tags unit ./...` passes.

- [x] **16. Notes and clean-up.**

  - Add lesson 4 to the README: what I built and what tripped me up.
  - Run `terraform destroy`.

  **Check:** the URL no longer answers.

### Interlude — A pipeline for 06

Add a GitHub Actions workflow, following 05 and 02b. This is separate from the course lessons; phase 5 will extend it.

- **Push:** check the code and run `terraform plan` with the read-only role.
- **Manual buttons:** apply or destroy with the apply role, on `main` only.

- [x] **1. No named profile.**

  - Comment out `profile = "developer"` in `providers.tf`, as in 05.
  - Remove the `AWS_PROFILE` export from `seed-products.sh`.
  - Locally, run `export AWS_PROFILE=developer` before Terraform or the seed script.

  CI runners have no named profile, so they use the credentials provided by OIDC.

  **Check:** with the export, `terraform plan` still works locally. *Seen in 05.*

- [x] **2. Workflow and the test job.**

  - Create `.github/workflows/06-online_store_product_catalog_api.yaml`.
  - Add a `paths:` filter for pushes that touch the 06 folder or the workflow itself.
  - In the test job, run `go vet -tags unit ./...` from `golang/`.
  - Run `go test -tags unit ./...`.
  - Run `./build.sh`.

  **Check:** a push shows a green run in the Actions tab. *Seen in 05.*

- [x] **3. The plan job.**

  - Run the plan job on the same pushes as the test job.
  - Use the read-only OIDC role.
  - Build the Go binaries first, because `archive_file` zips them during `terraform plan`.
  - Run `terraform fmt -check`, `terraform init`, `terraform validate` and `terraform plan`, in that order.

  **Check:** the job's plan output matches the local plan. *Seen in 05.*

- [x] **4. The apply button.**

  - Add `workflow_dispatch` with a choice of **apply** or **destroy**.
  - Run **apply** with the apply role, on `main` only.
  - Before the first run, check the role's policy in `00-setup/github-oidc` covers 06: IAM names starting `aws-hands-on-`, DynamoDB, Lambda, API Gateway and logs.
  - Build the Go binaries in the apply job.
  - Run `terraform apply`.
  - Run the seed script.

  **Check:** after running **apply**, the `GET` requests in `products.http` answer. *Seen in 02b.*

- [x] **5. Smoke test.**

  - At the end of the apply job, call `GET /products` and `GET /products/prod_001`.
  - Require 200 responses, using `curl --fail`.
  - Add a few retries while API Gateway becomes ready after deployment.
  - Fail the job if either request fails, even if Terraform reports "Apply complete".

  Lesson 5 (steps 11–12) replaces these `curl` requests with Go end-to-end tests and names the workflow step **End-to-end tests**.

  With those tests, removing `PRODUCTS_TABLE` causes Lambda startup failures, 502 responses from API Gateway, and a failed `GET /products` after about 30 seconds of retries.

  **Check:** a normal run is green. Briefly remove `PRODUCTS_TABLE` from `lambda.tf` and run **apply**: the job goes red. Restore it and run **apply** again: the job is green. *New:* checking the deployed API in CI.

- [x] **6. The destroy button.**

  - Run `terraform destroy` when **destroy** is selected.
  - Use the apply role, on `main` only.
  - Use this button to clean up at the end of each session.

  **Check:** the URL no longer answers. *Seen in 02b.*

- [x] **7. Notes.**

  - Add a short pipeline section to 06's README.
  - Update the "pipeline in phase 5" references in the root `README.md` and the 06 section of `AGENTS.md`.

  **Check:** nothing in the repo still describes 06 without a pipeline.

### Lesson 5 — Testing and error handling

Cover testing in module 1 and error handling in module 2.

Course reference: [Testing and Error Handling](../../aws-skill-builder/training/aws_developer/05-testing_and_error_handling/).

Lesson notes: [Testing](./notes/05-1-testing.md), [Error handling](./notes/05-2-error-handling.md) and [Checklist for a new project](./notes/05-3-checklist.md).

**Completed 2026-10-02:** all 23 steps, deployed, checked and destroyed.

#### Module 1 — Testing, in three tiers

Follow the course's testing pyramid: many fast unit tests, fewer integration tests, and a small set of end-to-end tests.

| Tier | What it tests | Where | When |
|---|---|---|---|
| **Unit** | Go logic using the in-memory catalog | my machine and GitHub Actions | locally with `go test -tags unit ./...`; on every push |
| **Integration** | the DynamoDB repository against DynamoDB Local | GitHub Actions only | every push |
| **End-to-end** | the deployed API through API Gateway | GitHub Actions; one manual check in step 11 | after every apply |

For regular local testing, run only unit tests. Keep Docker in GitHub Actions; nothing needs installing on my machines.

Give every test file a `unit`, `integration` or `e2e` build tag. Pass the tag to select one tier. Plain `go test ./...` runs no tests.

##### Unit tests

Run unit test commands from `golang/`. Check coverage at any point with `go test -tags unit ./... -race -cover`.

Focus coverage on behavior. Use these starting figures and goals for this lesson:

| Package | Before this lesson | Aim |
|---|---|---|
| `internal/api` | 22.5% | high: every handler path |
| `internal/repository`, in-memory catalog | 7% | decent: the insert and update rules |
| `internal/models` | 100% | the same, reshaped into a table |
| `internal/repository`, DynamoDB code | 0% | cover with integration tests |
| `cmd/*`, `internal/db`, `internal/logging` | 0% | leave setup code to end-to-end tests |

Check status codes and success bodies. Keep error-message checks light here, because module 2 changes the error body's shape.

###### `internal/api` — high: every handler path

- [x] **1. Event helpers.**

  - Add request builders in the handler tests: `getEvent(id)`, `postEvent(body)`, `putEvent(id, body)` and `queryEvent(category)`.
  - Update the existing `Get` tests to use them.

  These are the Go version of the course's event factory.

  **Check:** the existing `Get` tests use the helpers and still pass. *New:* test event helpers.

- [x] **2. `Insert` tests.**

  - Test that valid input returns 201 with a new ID and `version` 1.
  - Test that the course's bad example returns 400.
  - Check that invalid input leaves the catalog unchanged, covering the course's `assert_not_called` idea.

  **Check:** `go test -tags unit ./...` passes.

- [x] **3. `Update` tests.**

  - Test a valid update: 200 with the version increased.
  - Test a missing product: 404.
  - Test a stale version: 409.
  - Test a missing version: 400.

  **Check:** `go test -tags unit ./...` passes.

- [x] **4. `Query` tests.**

  - Test listing all products.
  - Test filtering by one category.
  - Test an unknown category: return `[]`.

  **Check:** `go test -tags unit ./...` passes.

- [x] **5. CORS on every answer.**

  - Add one table-driven test for CORS headers on 200, 201, 400, 404 and 409 responses.
  - Check both success and error responses; browsers need the headers on both.

  **Check:** `go test -tags unit ./...` passes. *New:* table-driven tests.

- [x] **7. The 500 path.**

  - Add a plain `brokenStore` struct whose methods all return an error.
  - Use it to trigger handler failures.
  - Check for 500 with the generic message, without exposing the real error.

  **Check:** `go test -tags unit ./...` passes. *New:* a test store that returns errors.

###### `internal/repository`, in-memory catalog — decent: the insert and update rules

Cover `InsertProduct` and `UpdateProduct` through the handler tests in steps 2 and 3, using the in-memory catalog. No separate step is needed.

###### `internal/models` — 100%, reshaped into a table

- [x] **6. Validation as a table.**

  - Reshape the `Validate()` test into a table of six named cases.
  - Include two valid products.
  - Include three products with one error each: an empty title, a negative price or an unknown category.
  - Include one product failing all four fields: title, category, description and price.

  Named cases make the failing input easy to find in verbose test output.

  **Check:** `go test -tags unit -v ./internal/models` names each case. *New:* table-driven validation tests.

###### Wrap-up

- [x] **8. Coverage report.**

  - From `golang/`, run `go test -tags unit -coverprofile=cover.out -coverpkg=./... ./...`.
  - Run `go tool cover -func=cover.out` to see coverage per function.
  - Run `go tool cover -html=cover.out -o cover.html`.
  - Open `cover.html` in a browser: green lines were tested; red lines were not.
  - Add `cover.out` and `cover.html` to `.gitignore`; keep these generated files out of commits.

  Use `-coverpkg=./...` to count code exercised across packages, including the in-memory catalog used by handler tests.

  **Check:** review every red line. Add a useful test where needed, or leave it uncovered for a clear reason, such as setup code checked by end-to-end tests. *New:* reading coverage reports.

##### Integration tests

Unit tests use the in-memory catalog, so they cannot catch mistakes in DynamoDB expressions. For example, `attribute_not_exist(id)` compiles in Go, but DynamoDB rejects it; the correct spelling is `attribute_not_exists(id)`.

Run the real `ProductRepository` and AWS SDK calls against **DynamoDB Local**, which runs in Docker and provides the DynamoDB API without using the AWS service.

- Run it only in GitHub Actions, as a **service container** next to the test job.
- GitHub starts the container at a known address and removes it when the job ends.
- Install nothing locally; no AWS account or real AWS credentials are needed for these tests.

`NewProductRepository(client, tableName)` already accepts a client. Pass one configured for DynamoDB Local; the repository needs no changes.

- [x] **9. The DynamoDB tests.**

  - Add an integration test file for `ProductRepository`.
  - Put `//go:build integration` on its first line, then a blank line before `package repository`.
  - Point the test client at DynamoDB Local using `DYNAMODB_ENDPOINT`.
  - Create a table for each test, matching the `id` key and `category-index` in `dynamodb.tf`.
  - Delete the table after each test so leftover data cannot affect another test.

  The build tag tells Go when to include the file: `go test -tags unit ./...` skips it; `go test -tags integration ./...` runs it.

  Cover these ten cases:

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

  **Check:** run these tests in step 10's CI job with `go test -tags integration ./...`. *New:* DynamoDB integration tests.

- [x] **10. Run them in GitHub Actions.**

  - Add DynamoDB Local as a service container in the workflow's `test` job.
  - Set `DYNAMODB_ENDPOINT` to the container's address.
  - Run `go test -tags integration ./...` from `golang/`.
  - Run this job on every matching push, on any branch.

  DynamoDB Local does not check real AWS credentials, so the job needs no access to the AWS account.

  **Check:** the integration step is green. Temporarily break a condition expression and confirm it turns red, then restore it and confirm it is green again. *New:* service containers in CI.

##### End-to-end tests

Grow the interlude's smoke test into Go end-to-end tests. Use `net/http` and `encoding/json` to chain requests and read the new product's ID and version from responses.

Use the `//go:build e2e` tag to select these tests with `go test -tags e2e ./...`, from `golang/`.

- [x] **11. The end-to-end test file.**

  - Create `golang/e2e/e2e_test.go` with the `//go:build e2e` tag.
  - Read the deployed API's URL from `API_URL`, as integration tests read `DYNAMODB_ENDPOINT`.
  - Call the deployed API over HTTP.
  - Keep the first three smoke checks first, then test each route's normal behavior and the listed error cases.

  Cover these requests:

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

  Keep validation errors, invalid JSON and missing-version checks in the unit tests.

  Leave the test product in the table: there is no `DELETE` route, and destroy removes the dev table.

  **Check:** from `golang/`, run `API_URL=<dev URL> go test -tags e2e ./...` by hand against the deployed dev API. All tests pass. *New:* end-to-end API tests.

- [x] **12. Run it in GitHub Actions.**

  - Rename the workflow step `Smoke test` to `End-to-end tests`.
  - Set its working directory to `golang/`.
  - Replace the `curl` commands with `API_URL=$(terraform -chdir=../terraform output -raw api_url) go test -tags e2e ./...`.
  - Add retry logic in the Go tests to give API Gateway time to become ready after deployment, as the old `curl --retry` flags did.

  **Check:** after running **apply**, the step is green and its log shows each check passing. *New:* end-to-end tests in CI.

Left out on purpose:

- **SAM CLI:** built around SAM templates; 06 is Terraform.
- **flake8/mypy:** use the Go compiler, `go vet` and `gofmt` for these checks.
- **`patch.dict(os.environ)`:** Go has `t.Setenv`, but the repository tests do not need it because `NewProductRepository` takes the table name as an argument.
- **Integration tests against real AWS:** need the apply role on `main` and can leave tables behind. End-to-end tests already cover real AWS, including IAM.
- **A bash test script in `scripts/`:** use the Go end-to-end test package for chained requests and JSON responses.

#### Module 2 — Error handling

**Scope agreed 2026-10-01**, after checking the course's sample code.

Improve error responses and logs using the error handling already in place. The course's first example, `sample_code/02-…/01-synchronous_error_handling.py`, covers these same three parts:

| The course (Python) | 06 before lesson 5 (Go) |
|---|---|
| its own error types: `DatabaseConnectionError`, `ValidationError` | **sentinel errors** in the repository: `ErrProductNotFound`, `ErrProductExists`, `ErrVersionConflict` |
| `except` blocks that turn each error into a status code | the handler's `errors.Is(err, ErrProductNotFound)` → 404 |
| a last `except Exception` → 500 "Internal server error" | `fail()`: logs the real error, answers a plain 500 |

At this point in the build, API Gateway waits for each Lambda's response, so request errors return to the caller.

The course also builds a DLQ, Destinations, a retry policy manager and a circuit breaker. Keep these choices for 06:

- **DLQs and Destinations:** revisit in phase 2 when event-driven work arrives. There are no background events to handle in lesson 5.
- **Retries:** use the AWS SDK's retries rather than a separate retry manager.
- **Circuit breaker:** defer while DynamoDB is the only dependency and is required for every product request. Revisit with an optional dependency, such as the cache.

**Where each step comes from:**

| Steps | From the course |
|---|---|
| 13–16, better error answers | `01-synchronous_error_handling.py`, `02-structured_error_response.py`, and the video's "three parts of a good error response" |
| 17–18, better logs | the video's logging rules |
| 19–20, 503 for temporary failures | `01-…`: `DatabaseConnectionError` → 503; and the retries video: the SDK already retries |
| 21–22, timeout and deploy | extra work in 06: allow time for SDK retries within Lambda's time limit |

##### Better error answers

Before lesson 5, an error answered `{"error": "Product not found"}`: a message only.

Run Go test commands from `golang/`.

- [x] **13. An error code.**

  - Return errors as `{"error": {"code": …, "message": …}}`.
  - Use these codes: `bad_request`, `validation_error`, `not_found`, `conflict` and `internal_error`.
  - Add a `code` argument to `reject()`.
  - Set `fail()` to use `internal_error` at this stage.
  - Set the code in each handler's `reject()` call.
  - Update tests that read the old `{"error": "…"}` shape.

  The code is for programs; the message is for people.

  **Check:** `go test -tags unit ./...` passes. *New:* structured error responses.

- [x] **14. Validation problems as a list.**

  - Add a validation response helper next to `reject()`.
  - Set the message to `"Validation failed"`.
  - Return field problems in `"details": ["title: …", "price: …"]` so clients can read each problem separately.

  **Check:** a unit test of the course's bad example returns 400, code `validation_error`, and four entries in `details`. *New:* validation details.

- [x] **15. The request ID in every error.**

  - Read Lambda's request ID with `lambdacontext.FromContext(ctx)`.
  - Add a `ctx` argument to `reject()` and `fail()`.
  - Include `"request_id"` in every error response so a reported error can be matched to its logs.

  `lambdacontext` is part of `aws-lambda-go`; no new dependency is needed.

  **Check:** a unit test using `lambdacontext.NewContext` gets the supplied request ID back in the response body. *New:* Lambda request IDs.

- [x] **16. Compare the error responses.**

  - Add one table-driven test for 400, 404, 409 and 500 responses.
  - Print each response body with `t.Log`.
  - Run `go test -tags unit -v ./internal/api` to see the bodies together.

  **Check:** every error has the same shape and keeps table names and AWS error text out of the response.

##### Better logs

- [x] **17. The request ID in error logs.**

  - Add `request_id` to the WARN lines from `reject()`.
  - Add `request_id` to the ERROR lines from `fail()`.
  - Use the same ID returned to the caller.

  Tests print plain text. Deployed Lambdas print JSON because `logging.Setup()` runs in `main`.

  **Check:** `go test -tags unit -v ./internal/api` shows `request_id=…` on the log lines. *New:* linking responses to logs.

- [x] **18. Log enough to debug.**

  - Add the operation and product ID to `fail()` logs, for example `"op": "update_product", "id": "prod_001"`.
  - Review every log call for request bodies or personal information.
  - Keep request bodies and `callerIdentityARN` out of the logs.

  **Check:** each ERROR line identifies the request, operation, product and error, without personal information. *New:* useful error logs.

##### 503 for temporary failures

A 500 means an unexpected failure. Use 503 when DynamoDB is still limiting requests after the SDK's retries, so the caller knows to try again later.

- [x] **19. The handler side.**

  - Add the sentinel error `ErrUnavailable` in the repository.
  - Map it to 503 with code `service_unavailable`.
  - Use the message "Service temporarily unavailable. Please try again later."
  - Keep other unexpected errors as 500 responses.

  **Check:** two unit tests using an error-returning store: `ErrUnavailable` gives 503; another error gives 500. *New:* temporary service errors.

- [x] **20. The repository side.**

  - Recognize `ProvisionedThroughputExceededException`, `ThrottlingException` and `RequestLimitExceeded`.
  - Return `ErrUnavailable` when one of these errors remains after the SDK's retries.
  - Let the SDK handle retries with backoff and jitter; add no separate retry loop.

  **Check:** read the code to confirm all three errors map to `ErrUnavailable`. DynamoDB Local and a small dev table do not provide a reliable way to force throttling here. *New:* mapping DynamoDB errors.

##### Timeout and deploy

- [x] **21. An explicit Lambda timeout.**

  - Set `timeout = 10` on `aws_lambda_function`.
  - Keep it below the API Gateway timeout used here: 29 seconds.

  The 3-second Lambda default can stop a request during DynamoDB retries, before the handler can return its own error response.

  **Check:** `terraform plan` shows the five functions built so far updated in place, with only `timeout` changing.

- [x] **22. Deploy and check it for real.**

  - Push the changes.
  - Run the **apply** workflow on `main`.
  - Call `GET /products/prod_999` and copy the response's `request_id`.
  - In CloudWatch Logs Insights, use `filter request_id = "<that id>"` to find its logs. The full query is in [logs-insights.md](./logs-insights.md), under "Find one request by its `request_id`".

  **Check:** end-to-end tests are green, the 404 has the new error shape and request ID, and the query finds the matching log line.

Left out on purpose:

- **A separate retry loop:** the SDK already retries DynamoDB calls with backoff and jitter. There are no other downstream services in this lesson.
- **A circuit breaker and graceful degradation:** DynamoDB is essential. Revisit when a non-AWS or optional dependency arrives.
- **`timestamp`, `suggestions` and context-aware messages:** keep this API's errors to a code, message, request ID and validation details.
- **DLQs, Destinations and related alarms:** revisit in phase 2 with SQS, SNS and EventBridge. The deferred example is a failure destination (SNS topic → SQS queue) with a CloudWatch alarm on the queue's depth.

#### Finish the lesson

- [x] **23. Notes and clean-up.**

  - Add lesson 5 to the README: what I built and what tripped me up.
  - Update the "Where 06 is" tables in the [testing notes](./notes/05-1-testing.md) and [error-handling notes](./notes/05-2-error-handling.md).
  - Run `terraform destroy`.

  **Check:** the URL no longer answers.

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

Build on the product API with:

- Product images in S3.
- Caching with ElastiCache for Valkey and CloudFront.
- Event-driven work with SQS, SNS and EventBridge.
- Streaming with Kinesis and Amazon Data Firehose.
- Advanced Lambda patterns and concurrency.

Several services bill by the hour. Destroy the dev stack at the end of every session.

### Lesson 6 — Scaling with data storage

Cover storage in two modules:

- **Module 1 — Amazon S3 for product images:** upload and download product photos.
- **Module 2 — Caching and performance:** cache product reads with ElastiCache for Valkey.

Course reference: [Scaling with Data Storage](../../aws-skill-builder/training/aws_developer/06-scaling_with_data_storage/).

Build and review one step at a time. If I want to write a step myself for practice, decide before it starts.

**Before starting — I write and apply this change myself.**

- [x] **0. Permissions for the CI apply role.**

  - Edit `00-setup/github-oidc/terraform/iam-apply.tf`.
  - In `ManageTutorialResources`, add `"ec2:*"` and `"elasticache:*"` for lesson 6's network and cache.
  - Add `"ssm:*"` for lesson 7's Parameter Store settings.
  - Add `"sqs:*"`, `"sns:*"`, `"events:*"` and `"pipes:*"` for lesson 8's queues and events.
  - Add `"firehose:*"` for lesson 9's Amazon Data Firehose stream.
  - Add a separate statement allowing `iam:CreateServiceLinkedRole` on `arn:aws:iam::*:role/aws-service-role/elasticache.amazonaws.com/AWSServiceRoleForElastiCache`.

  EC2 permissions cover VPCs, subnets, security groups, VPC endpoints and Lambda's network interfaces. Add the later lessons' permissions now so this policy only needs one update.

  ElastiCache creates its service-linked role when the account's first cache is created. Its name falls outside the policy's `aws-hands-on-*` limit, so it needs the separate permission.

  **Check:** `terraform plan` from `00-setup/github-oidc/terraform/` shows only the apply role's policy changing. Then apply the change.

#### Module 1 — Amazon S3 for product images

**Scope agreed 2026-10-03; steps agreed 2026-10-05.**

Keep product data in DynamoDB and photos in S3:

- Store the photo's **object key** on the product.
- Have Lambda generate a **presigned URL**: a signed link allowing one action on one object for a short time.
- Upload and download directly between the client and S3. The photo's bytes do not pass through Lambda.

Choices for 06:

- **Use the S3 trigger to save the photo's key on the product.** The course also offers a client "confirm upload" call, which a client can skip or fake.
- **Generate download URLs when requested.** The bucket is private, so the course's plain `https://bucket.s3…/key` URL would return *Access Denied*.
- **Keep all four public-access blocks enabled.** The course disables two for bucket policies; this API only needs private access with presigned URLs.
- **Read the photo's size from the S3 event.** The course uses `head_object`, but the event already includes the size. The fetched content type is unused, so no extra S3 call or read permission is needed for the trigger.

##### Part A — The bucket

- [x] **1. Images bucket.**

  - Create `terraform/s3.tf`.
  - Create `aws-hands-on-06-dev-product-images-<account-id>`.
  - Enable versioning.
  - Enable all four public-access blocks.
  - Set `force_destroy = true` so destroy can remove the bucket's photos and old versions.
  - Output the bucket name.

  S3 bucket names must be globally unique. Use the account ID in the name; the course uses a random UUID.

  **Check:** `terraform plan` shows the new bucket resources, and nothing else changes. *Seen in 02a and 00-setup.*

- [x] **2. Lifecycle rule.**

  - Apply the rule to objects under `products/`.
  - Move photos to Standard-IA after 30 days.
  - Move them to Glacier Instant Retrieval (`GLACIER_IR`) after 90 days.
  - Expire current photos after 2555 days, about seven years.
  - Delete old versions after 30 days, so replacing `main.jpg` does not keep the previous photo forever.

  Use Glacier Instant Retrieval to keep photos available immediately (choice agreed 2026-10-05). The course uses `GLACIER` (Flexible Retrieval), which requires a restore before download and can take minutes to hours.

  **Check:** after a deploy, `aws s3api get-bucket-lifecycle-configuration` shows the rule. *New:* S3 lifecycle rules.

##### Part B — Upload URL

- [x] **3. The presigner.**

  - Create `internal/storage` with an S3 client and presigner.
  - Add `UploadURL(ctx, key)` and, for step 8, `DownloadURL(ctx, key)`.
  - Give both URLs a one-hour lifetime, as in the course.
  - Use the object key `products/{id}/main.jpg`.
  - Add the S3 package with `go get` and record the command in `docs/go-setup.md`.
  - Add a `setContentType` signing stage to keep `Content-Type` in the upload signature (choice agreed 2026-10-05).

  The Go SDK signs with S3 Signature Version 4 automatically, so no equivalent of the course's `signature_version='s3v4'` setting is needed.

  Unlike the course's boto3 code, the Go SDK drops `Content-Type` when presigning a request without a body. The signing stage adds it back so the client must send the required header.

  **Check:** `go build ./...` runs clean. Unit tests sign with made-up credentials and check the bucket, key, one-hour expiry and `content-type` among the signed headers. *New:* presigned URLs.

- [x] **4. The upload URL handler.**

  - Add `ImageHandler` in `image_handler.go`, requiring both the repository and the presigner.
  - Define a small presigner interface so unit tests can use a plain struct returning a fixed URL or an error.
  - Handle `POST /products/{id}/upload-url`.
  - Return 400 without an ID and 404 if the product does not exist.
  - Return 200 with `upload_url`, `object_key`, `content_type` and `expires_in`.
  - Sign the URL for `Content-Type: image/jpeg` and return `content_type` so the client knows which header to send.

  S3 rejects an upload with a different Content-Type header because it does not match the signature.

  **Check:** unit tests for 200, 404 and 500 pass. *New:* a second dependency in the handler.

- [x] **5. Deploy and upload a real photo.**

  - Add the entrypoint in `cmd/upload_url`.
  - Add its Lambda and API Gateway route in Terraform.
  - Set the `PRODUCT_IMAGES_BUCKET` environment variable.
  - Give its role read access to the table and `s3:PutObject` under `products/`.
  - Deploy and request an upload URL.
  - Upload a photo with `curl -X PUT -H 'Content-Type: image/jpeg' --upload-file photo.jpg "<url>"`.

  The client uploads the photo, but the URL uses the signing Lambda's permissions. That is why its role needs `s3:PutObject`.

  **Check:** the photo is in the bucket (`aws s3 ls`); the same `curl` without the `Content-Type` header is refused with 403. *New:* uploading through a presigned URL.

##### Part C — The S3 trigger

**6. The `process_image` handler**, in five sub-steps. When a photo arrives:

- Read the product ID from the object key.
- Save `image_key`, `image_size` and `image_uploaded_at` on the product.
- Leave `version` unchanged. A `PUT` updates separate fields, so it cannot overwrite the photo metadata.
- Return save errors so Lambda retries the event.

Add `SetImage` to the DynamoDB and in-memory repositories before wiring the handler in 6e. The `ProductStore` interface and test store `brokenStore` must also have the method.

Keep each sub-step to 1–3 files. Build, check and commit each one separately.

- [x] **6a. Read the product ID from the key.**

  - Add `ProductIDFromKey` beside `ImageKey` in `storage`.
  - Return `prod_001` for `products/prod_001/main.jpg`.
  - Reject other keys as "not a product photo".

  **Check:** a table-driven test covers one valid key and four invalid keys. *Files:* `storage/presigner.go`, `storage/presigner_test.go`.

- [x] **6b. Photo fields and DynamoDB `SetImage`.**

  - Add `image_key`, `image_size` and `image_uploaded_at` to `models.Product`, with `omitempty`.
  - Add `SetImage` in the DynamoDB repository.
  - Use one `UpdateItem` to set the three photo fields.
  - Require `attribute_exists(id)` so an upload for a missing product cannot create an incomplete product.

  *Recap:* this uses the same `UpdateItem` pattern as `UpdateProduct` in lesson 4.

  **Check:** `go build ./...` runs clean. *Files:* `models/product.go`, `repository/product_repo.go`.

- [x] **6c. Integration tests for `SetImage` (optional).**

  - Test against DynamoDB Local in CI.
  - Check that all three photo fields are saved and `version` is unchanged.
  - Check that a missing product returns `ErrProductNotFound` and creates nothing.

  These tests exercise the real `UpdateItem` expression before deployment.

  **Check:** the `test` job's integration step is green. *File:* `repository/product_repo_integration_test.go`.

- [x] **6d. `SetImage` in the in-memory repository.**

  - Add `SetImage` with the same rules as the DynamoDB repository, for unit tests.
  - Keep the photo fields when the in-memory `UpdateProduct` replaces a product.

  DynamoDB's `SET` already preserves those fields because it only updates the named fields.

  **Check:** a unit test confirms that a `PUT` after a photo upload keeps the photo fields. *Files:* `repository/memory_product_repo.go`, `repository/memory_product_repo_test.go`.

- [x] **6e. The handler.**

  - Add `SetImage` to `ProductStore` and the test store `brokenStore`.
  - Add `ProcessImage` on `ProductHandler`.
  - For each S3 event record, decode the object key, as in 02a.
  - Skip keys that are not product photos.
  - Call `SetImage` with the key, size and time from the event; no extra S3 call is needed.

  **Check:** unit tests confirm that the photo is saved without changing `version`, unrelated keys are skipped without error, and a missing product returns an error. *Files:* `api/product_handler.go`, `api/product_handler_test.go`. *Seen in 02a and 02b.*

- [x] **7. Wire the trigger.**

  - Add the `process_image` Lambda without an API Gateway route.
  - Add permission for S3 to invoke it.
  - Add a bucket notification for new objects under `products/` ending in `.jpg`.
  - Give its role `UpdateItem` permission on the table.

  The handler writes only to DynamoDB, so it cannot start a loop by writing another object to S3.

  **Check:** after uploading a photo, `GET /products/{id}` shows `image_key` within a few seconds. *Seen in 02a.*

##### Part D — Download URL

**8. `GET /products/{id}/image-url`**, in four sub-steps:

- Return 404 if the product does not exist.
- Return 404 with "Product has no image" if it has no `image_key`.
- Return 200 with `download_url` and `expires_in` when a link is generated.

The course returns 404 when signing fails. Presigning does not check whether an S3 object exists, so use the product's `image_key` to detect a product without a photo. Treat signing failures as 500 errors.

Keep Go and Terraform in separate sub-steps of 1–2 files. Explain, build, check and commit each one separately.

- [x] **8a. The handler.**

  - Add `DownloadURL` on `ImageHandler`, beside `UploadURL`.
  - Read the product and return 404 if it is missing or has no `image_key`.
  - Sign a download link for the stored key using the presigner's `DownloadURL` from step 3.
  - Use `fakeSigner` in the unit tests.

  **Check:** unit tests cover 200 with the signer's link, 404 for a missing product, 404 for a product without a photo, and 500 when signing fails without exposing the error. *Files:* `api/image_handler.go`, `api/image_handler_test.go`.

- [x] **8b. The Lambda's entrypoint.**

  - Create `cmd/image_url/main.go`, following `upload_url`.
  - Read `PRODUCTS_TABLE` and `PRODUCT_IMAGES_BUCKET`.
  - Set up the product repository and presigner.
  - Create the handler with `NewImageHandler`.
  - Start it with `lambda.Start(handler.DownloadURL)`.

  **Check:** `./build.sh` builds `build/image_url/bootstrap`. *File:* `cmd/image_url/main.go`.

- [x] **8c. The Lambda and its role.**

  - Add `image_url` to Terraform's functions list.
  - Create its own role with read access to the table.
  - Grant `s3:GetObject` under `products/` only.

  *Recap from step 5:* the link uses the signing Lambda's permissions, so its role needs access to the photo.

  **Check:** `terraform plan` shows the Lambda, the role and its policy, and nothing else. *Files:* `lambda.tf`, `iam.tf`.

- [x] **8d. The route and download check.**

  - Add the `image-url` path under `{id}`.
  - Connect `GET` to `image_url` and `OPTIONS` to the shared `options` Lambda.
  - Use the existing API permission loop to grant API Gateway access to the new Lambda automatically.
  - Add requests in `products.http`.
  - Deploy and request a download URL.

  **Check:** the link opens the photo in a private browser window without an AWS login. The plain `https://<bucket>.s3.eu-west-1.amazonaws.com/products/<id>/main.jpg` returns *Access Denied*, and `prod_002` (no photo) returns 404. *Files:* `api_gateway.tf`, `products.http`. *New:* downloading through a presigned URL.

##### Part E — Finish

**9. End-to-end photo flow**, in three sub-steps.

Add `TestProductPhotoFlow` in `e2e/e2e_test.go`. Cover the full flow: create a product, request an upload URL, upload bytes, wait for `image_key`, request a download URL and compare the downloaded bytes. Also check 404 for a product without a photo.

Check each sub-step against the deployed dev stack. From `golang/`, run `API_URL=$(terraform -chdir=../terraform output -raw api_url) go test -tags e2e ./... -run TestProductPhotoFlow -v`.

- [x] **9a. Upload.**

  - Start `TestProductPhotoFlow` by creating a fresh product, independent of the seed data.
  - Request its upload URL.
  - Add a `putBytes` helper, because `putJSON` only sends JSON.
  - Try uploading with `Content-Type: text/plain` first and expect 403.
  - Upload a few bytes with `Content-Type: image/jpeg`.

  The bytes do not need to be a real JPEG: S3 checks the signed header here, without validating the file's contents.

  Use `text/plain` for the rejection check so it remains valid if more image types are allowed later (choice agreed 2026-10-07).

  **Check:** the test passes against the live stack. *File:* `e2e/e2e_test.go`.

- [x] **9b. Wait for the trigger.**

  - After uploading, request the product every second.
  - Stop when `image_key` appears.
  - Fail if it has not appeared after about 15 seconds.

  The S3 trigger runs after the upload, so the test must wait for its update.

  **Check:** the test passes against the live stack. *File:* `e2e/e2e_test.go`. *New:* waiting for a background update.

- [x] **9c. Download and compare.**

  - Request a download URL.
  - Download the photo and check that its bytes match the uploaded bytes exactly.
  - Check that a fresh product without a photo returns 404 from `image-url`.

  **Check:** the test passes against the live stack, then the apply job's **End-to-end tests** step is green. *File:* `e2e/e2e_test.go`.

**10. Notes and clean-up**, in three sub-steps. Use the `products.http` requests from step 8d.

- [x] **10a. README.**

  - Add lesson 6, module 1 to the README: what I built.
  - Write what tripped me up in my own words.

  *File:* `README.md`.

- [x] **10b. Notes.**

  - Write the S3 learning notes in `docs/notes/06-1-s3.md`.
  - Use first person, following the style of `05-1-testing.md`.
  - Explain how each point applies to 06 in Go.

  *File:* `docs/notes/06-1-s3.md`.

- [x] **10c. Destroy.**

  - Run the **destroy** workflow button.

  **Check:** the URL no longer answers.

Left out on purpose:

- **`DeleteObject` and `ListBucket` permissions:** the course grants them, but the photo code does not delete or list objects.
- **The course's `update_product_images` call and `image_urls` list:** use the S3 trigger to save the photo's key.
- **Detail photos (`?type=detail_1`):** support only `main` for now; extra photo types add code without a new idea.
- **CORS on the bucket:** needed for a browser uploading directly to S3; `curl` and the Go tests do not need it.
- **CloudFront signed URLs:** revisit in phase 2's CloudFront lesson for links that last longer than Lambda's credentials allow.

#### Module 2 — Caching and performance

**Scope agreed 2026-10-03; steps agreed and split 2026-10-07.** Keep each sub-step to 1–3 files and one or two new ideas. Build, check and commit each one separately.

Use **cache-aside**, the course's pattern for a catalog with frequent reads:

- Check the cache first. A saved copy is a **hit**; no usable copy is a **miss**.
- On a hit, return the cached copy.
- On a miss, read DynamoDB and cache a copy for a limited time.
- After a successful write, delete the affected copies. This is **invalidation**.

ElastiCache for Valkey lives inside a **VPC**, a private AWS network. The Lambdas need access to that network, a way to reach DynamoDB and security groups for firewall rules. The CI role also needs the permissions from step 0.

Build this in two halves:

- **Half 1 — Code, steps 1–7:** build caching in Go and test it against a Valkey service container in GitHub Actions, as with DynamoDB Local in lesson 5. No AWS cache or network resources are needed yet. Without a cache address, the API keeps using DynamoDB directly.
- **Half 2 — AWS, steps 8–12:** build the VPC and ElastiCache, deploy and measure the cache. These resources bill by the hour, so destroy after checking them.

Cache entries, agreed 2026-10-03:

| Data | Cache key | Lifetime |
|---|---|---|
| One product | `product:{id}` | 1 hour |
| All products | `products:all` | 30 minutes |
| One category | `products:category:{category}` | 30 minutes |

Category lists cover the course's search-caching example; 06 has no text search.

Use `valkey-go`, Valkey's Go client. Valkey speaks the Redis protocol, matching the course's `redis.Redis(...)` client. Build commands with calls such as `client.B().Get().Key(k).Build()`.

Choices for 06:

- **Delete known keys directly.** Use `products:all` and one list key for each of the five categories in `Validate`. The course uses `scan_iter` to find keys by a pattern because its search keys vary.
- **Keep invalidation in one place.** Wrap the real repository with a cached repository using the same methods. Route `POST`, `PUT` and the S3 trigger's photo updates through it, so every write clears the relevant copies without changing the handlers.

##### Half 1, Part A — Cache-aside, on my machine only

**1. The cache's shape**, in two sub-steps.

- [x] **1a. The `Cache` interface.**

  - Create `internal/cache` with a `Cache` interface.
  - Add `Get`, returning the value, whether it was found, and an error only if the cache fails.
  - Add `Set` with a TTL: how long the cached value stays valid.
  - Add `Delete` for one or more keys.
  - Store values as strings, using JSON for products.

  *Recap:* `Get` uses the same found-or-not pattern as `GetProduct`.

  **Check:** `go build ./...` runs clean. *File:* `cache/cache.go`. *New:* a cache interface and TTL.

- [x] **1b. The in-memory cache.**

  - Add `MemoryCache`, a map storing each key's value and expiry time.
  - Treat expired values as misses.
  - Use it in unit tests.
  - Optionally add tests for set, get, delete and expiry.

  *Recap from lesson 4:* an interface lets tests use an in-memory implementation, just like `MemoryProductRepository`.

  **Check:** `go build ./...` runs clean. *File:* `cache/memory.go`.

**2. `GetProduct` through the cache**, in three sub-steps. Put `CachedProductRepository` in front of the real repository, using the same methods so handlers can keep their existing calls.

- [x] **2a. The wrapper.**

  - Add `CachedProductRepository`, holding the real repository and a cache.
  - Implement all six `ProductStore` methods by forwarding calls to the real repository.
  - Add a compile-time check that it satisfies `ProductStore`.

  Add the interface methods first, as with `SetImage` in module 1. Caching starts in 2b.

  **Check:** `go build ./...` runs clean and the compile-time interface check passes. *File:* `repository/cached_product_repo.go`. *New:* wrapping a repository.

- [x] **2b. Cache-aside for one product.**

  - Look up `product:{id}` in `GetProduct`.
  - On a hit, read the cached JSON and return the product.
  - On a miss, read the real repository, cache the product as JSON for one hour and return it.
  - Leave missing products out of the cache.

  **Check:** a unit test reads a product, changes it directly in the in-memory repository, then reads through the cache again. The second read returns the original cached copy. *Files:* `repository/cached_product_repo.go`, `repository/cached_product_repo_test.go`. *New:* cache-aside.

- [x] **2c. Use DynamoDB if the cache fails.**

  - Log cache problems as WARN.
  - Add a `keepCopy` helper that saves a cached copy without failing the request if saving fails.

  The cache holds copies; DynamoDB holds the product data. A cache problem should still allow a successful DynamoDB read to reach the caller.

  | What goes wrong | What happens |
  |---|---|
  | reading the cache fails | WARN, then ask DynamoDB, as on a miss |
  | the cached JSON cannot be read | WARN, then ask DynamoDB, as on a miss |
  | saving the new copy fails | WARN, and still answer with the product |

  This follows the course's rule that the cache must not become a single point of failure.

  **Check:** use `brokenCache`, a plain struct that fails every cache operation, like `brokenStore`. `GetProduct` still returns the product without an error. *Files:* `repository/cached_product_repo.go`, `repository/cached_product_repo_test.go`.

- [x] **3. Cache the lists.**

  - Apply the same cache-aside and failure-handling rules to `GetAllProducts` and `GetProductsByCategory`.
  - Use `products:all` for all products.
  - Use `products:category:{category}` for a category.
  - Cache both kinds of list for 30 minutes.

  **Check:** unit tests confirm cache hits and fallback when the cache fails, for both list methods. *Files:* `repository/cached_product_repo.go`, `repository/cached_product_repo_test.go`.

- [x] **4. Invalidation.**

  - In `InsertProduct`, delete the list keys.
  - In `UpdateProduct` and `SetImage`, delete `product:{id}` and all list keys.
  - Delete cached copies only after the real write succeeds.

  Clear every category list because a `PUT` can move a product between categories.

  **Check:** unit tests read, change and read again. The second read has fresh values after a `POST`, `PUT` or photo update. *Files:* `repository/cached_product_repo.go`, `repository/cached_product_repo_test.go`. *New:* invalidation.

##### Half 1, Part B — The real cache code, tested in GitHub Actions

**5. The Valkey cache, `ValkeyCache`**, in two sub-steps.

Implement `Cache` using valkey-go in `cache/valkey.go`. Start with the connection and commands, then add TLS and timeouts separately.

Keep the workflow unchanged until 6a. Go can download the dependency during the build; the Valkey service container comes later.

- [x] **5a. Talking to Valkey.**

  - Add valkey-go with `go get` and record the command in `docs/go-setup.md`.
  - Add `ValkeyCache` with a plain connection.
  - Implement `Get` using `GET`; treat "no such key" as a cache miss.
  - Implement `Set` using `SET … EX`, so Valkey removes the entry when its TTL expires.
  - Implement `Delete` with one `DEL` per key, sent together using `DoMulti`.

  Separate `DEL` commands work with AWS's clustered cache, which rejects a single `DEL` for keys in different parts of the cluster.

  **Check:** `go build ./...` runs clean. *Files:* `cache/valkey.go`, `go.mod`, `go.sum`, `docs/go-setup.md`. *New:* valkey-go.

- [x] **5b. TLS and command timeouts.**

  - Add a TLS option to the constructor.
  - Enable TLS in AWS; ElastiCache Serverless requires encrypted connections.
  - Disable TLS for the local Valkey container in CI.
  - Set a short timeout per command so an unresponsive cache fails quickly and step 2c's DynamoDB fallback takes over.

  Without TLS, the ElastiCache connection can hang while waiting for a response.

  **Check:** `go build ./...` runs clean. *File:* `cache/valkey.go`. *New:* TLS and command timeouts.

**6. Integration tests against Valkey**, in two sub-steps.

*Recap from lesson 5:* use the `integration` build tag and run these tests only in GitHub Actions.

- [x] **6a. Valkey in CI and cache tests.**

  - Add a `valkey/valkey` service container next to DynamoDB Local in the `test` job.
  - Set `VALKEY_ENDPOINT` for the integration test step.
  - Test setting and getting a value with `ValkeyCache`.
  - Test that a value expires after its TTL.
  - Test deleting a value.

  **Check:** the integration step is green. *Files:* the workflow, `cache/valkey_integration_test.go`. *Seen in lesson 5.*

- [x] **6b. The cached repository with Valkey and DynamoDB Local.**

  - Add an integration test using `CachedProductRepository` with Valkey and DynamoDB Local.
  - Check that the first read misses the cache and stores a copy.
  - Check that the next read hits the cache.
  - Change the product and check that the next read returns fresh data.

  **Check:** the integration step is green. Temporarily remove a key from invalidation and confirm the test turns red, then restore it and confirm it is green again. *File:* `repository/cached_product_repo_integration_test.go`.

##### Half 1, Part C — Switch it on only when there's a cache

**7. Use the cache when configured**, in two sub-steps.

Create the cache connection during Lambda startup, **outside the handler**, so later invocations can reuse it. The course's tech talk shows how reconnecting on every request can make caching slower.

- [x] **7a. Build the product store in one place.**

  - Add `repository.NewStore(ctx, tableName, cacheEndpoint)` beside `Store`.
  - Create the DynamoDB repository using the table name.
  - With a cache address, connect using TLS and wrap the repository in `CachedProductRepository`.
  - With no cache address, return the DynamoDB repository directly.
  - If the cache connection fails at startup, log a WARN and return the DynamoDB repository directly.

  *Recap from step 2c:* a cache failure allows requests to continue through DynamoDB. Apply the same rule at startup.

  **Check:** from `golang/`, `go build ./...` and `go test -tags unit ./...` pass. *File:* `repository/new_store.go`.

- [x] **7b. Use the shared setup in seven Lambdas.**

  - Update each of the seven `cmd/…/main.go` files that builds a product repository.
  - Read `CACHE_ENDPOINT` alongside `PRODUCTS_TABLE`.
  - Allow an empty `CACHE_ENDPOINT` to mean caching is disabled.
  - Replace the repository setup with one `repository.NewStore` call.
  - Include `process_image`, so its `SetImage` clears cached copies after a photo upload.

  Keep this as one step: the same change is repeated across seven files.

  **Check:** run `go build ./...` and `./build.sh`, then use the **apply** button. No Lambda has `CACHE_ENDPOINT` yet, so the API keeps using DynamoDB directly and end-to-end tests stay green. *Files:* the seven `main.go` files.

##### Half 2 — The cache in AWS

Build the network, connect the Lambdas to ElastiCache and measure the cache. The cache bills while deployed, starting at step 10a, so destroy at the end of each session.

**8. The network**, in two sub-steps.

- [x] **8a. The VPC and private subnets.**

  - Create a VPC with the address range `10.0.0.0/16`.
  - Add one private subnet in `eu-west-1a` and one in `eu-west-1b`, meeting ElastiCache Serverless's two-zone requirement.
  - Keep the VPC without an internet gateway.

  What each network piece does is explained in the [VPC notes](./notes/06-2-vpc.md).

  **Check:** `terraform plan` shows the VPC and two private subnets. *New:* VPCs and subnets. *File:* `terraform/vpc.tf`.

- [x] **8b. A route to DynamoDB.**

  - Add a **gateway endpoint for DynamoDB**.
  - Attach it to the VPC's main route table, which both private subnets use.

  This gives the Lambdas a private route to DynamoDB. The gateway endpoint is free; a NAT gateway would bill by the hour.

  **Check:** `terraform plan` shows the DynamoDB gateway endpoint and its route-table connection. *New:* VPC endpoints. *File:* `terraform/vpc.tf`.

- [x] **9. Security groups.**

  - Create one security group for the Lambdas and one for the cache.
  - Allow inbound TCP ports 6379 and 6380 on the cache, for its read/write and reader endpoints.
  - Use the Lambda security group as the source, so changing Lambda IP addresses do not break the rule.
  - Leave the cache without outbound rules; replies are allowed automatically.
  - Allow all outbound traffic from the Lambda group. The subnet routes still control which destinations can be reached.

  Details are in the [security-group notes](./notes/06-2-security-groups.md).

  **Check:** `terraform plan` shows the two groups and their rules. *New:* security groups. *File:* `terraform/vpc.tf`.

**10. The cache, and the Lambdas next to it**, in three sub-steps.

- [x] **10a. The cache.**

  - Create ElastiCache Serverless for Valkey in the two private subnets.
  - Attach only the cache's security group.
  - Use Valkey 8, matching the CI container.
  - Set the storage limit to 1 GB.
  - Set the processing limit to 1,000 ECPUs per second.
  - Output its address as `cache_endpoint`, ready for step 10c.

  **Check:** `terraform plan` shows the cache with its subnets, security group and usage limits. *New:* ElastiCache Serverless. *Files:* `terraform/elasticache.tf`, `terraform/outputs.tf`.

- [x] **10b. Move the Lambdas into the VPC.**

  - Add `vpc_config` with the private subnets and Lambda security group to all eight Lambdas.
  - Attach `AWSLambdaVPCAccessExecutionRole` to all five Lambda roles, allowing Lambda to create network interfaces.
  - Use `depends_on` so the policy is attached before the Lambdas move into the VPC.
  - Keep `CACHE_ENDPOINT` unset for this step.

  All eight Lambdas share one Terraform block, including `options`, which does not need VPC access itself. With caching still off, deployed requests reach DynamoDB through step 8b's endpoint; end-to-end tests check that route.

  **Check:** `terraform plan` shows the Lambda VPC settings and role-policy attachments. *New:* Lambdas inside a VPC. *Files:* `terraform/lambda.tf`, `terraform/iam.tf`.

- [x] **10c. Switch the cache on.**

  - Define the address as `local.cache_endpoint` in `elasticache.tf`.
  - Use it for `CACHE_ENDPOINT` in the shared environment block for all eight Lambdas.
  - Use the same local for the `cache_endpoint` output.
  - Run the **apply** workflow.

  A cache connection failure falls back to DynamoDB, so passing API tests alone does not prove the cache works.

  **Check:** end-to-end tests stay green, and the "Any cache trouble?" query in [logs-insights.md](./logs-insights.md) returns no cache WARNs across the eight log groups. *Files:* `terraform/lambda.tf`, `terraform/elasticache.tf`, `terraform/outputs.tf`.

**11. Measure it**, in two sub-steps.

- [x] **11a. A log line per read.**

  - Add `logRead` to the three cached read methods, following the course demo.
  - Write one INFO line named `cache read`, with `key`, `result` and `ms`.
  - Measure time until the answer, including the cache lookup and DynamoDB on a miss.
  - Record the fields and used queries in `docs/logs-insights.md`.
  - Read the same product twice to see a miss followed by a hit, and compare the times.

  **Check:** the "Every cache read, in order" query in [logs-insights.md](./logs-insights.md) shows a miss followed by a hit, with their times. *Files:* `repository/cached_product_repo.go`, `docs/logs-insights.md`.

- [x] **11b. The hit rate.**

  - Open the cache's CloudWatch metrics: `CacheHits`, `CacheMisses` and `CacheHitRate`.
  - Use `Sum` for hit and miss counts during the test period.
  - Compare those counts with the `cache read` log lines from 11a over the same period.

  **Check:** CloudWatch's hit and miss counts match the reads from 11a. *New:* cache metrics.

**12. Notes and clean-up**, in three sub-steps.

- [x] **12a. README.**

  - Add lesson 6, module 2 to the README: what I built and what tripped me up.

- [x] **12b. Notes.**

  - Write the caching notes in `docs/notes/06-2-caching.md`.
  - Use first person and explain how each point applies to 06 in Go.

- [x] **12c. Destroy.**

  - Run the **destroy** workflow as soon as the session finishes; the cache bills while it is deployed.

  Destroy can take longer while AWS removes the Lambdas' VPC network interfaces.

Left out on purpose:

- **Write-through and write-behind:** the course uses these patterns for carts, sessions and inventory counts, which 06 does not have.
- **DAX and Memcached:** the course explains them and chooses ElastiCache for Valkey.
- **The course's stats function:** it reads Valkey's `INFO` command. Use CloudWatch metrics in step 11b without adding a stats function.
- **A TTL table for six kinds of data:** 06 only caches products and lists.

### Lesson 7 — Advanced Lambda patterns

Build on lesson 6's cache with runtime settings and better handling of service failures.

Course reference: [Advanced Lambda Patterns for Optimization and Resilience](../../aws-skill-builder/training/aws_developer/07-advanced_lambda_patterns_for_optimization_and_resilience/).

Build and review one step at a time. If I want to write a step myself for practice, decide before it starts.

**Before starting:**

- [x] **0. The same code gives the same binary.**

  - Add `-buildvcs=false` to `go build` in `golang/build.sh`, leaving Git metadata out of the binaries.
  - Add `-trimpath` to remove local folder paths from the binaries.
  - Set `GOTOOLCHAIN` from `go list -m -f '{{.GoVersion}}'`, so local builds and CI use the Go version in `go.mod`.
  - Print each binary's hash after building it, for comparison with CI.

  The first local build downloads the required compiler if it is not already available.

  **Why:** Git metadata, folder paths and different compilers can change a binary even when its source code is unchanged. A different `source_code_hash` makes Terraform redeploy the Lambda. This can update all eight Lambdas after a commit, with each VPC update taking minutes.

  Inspect a binary's build metadata with `go version -m build/get_product/bootstrap`, including the compiler version and any `vcs.revision` entry. Changes to the Go code still produce a new binary and trigger deployment.

  **Check:** run `./build.sh`, make a commit that does not touch `golang/`, then run `./build.sh` again. The hashes match, and CI's build log shows the same hashes as the local build. *File:* `golang/build.sh`. *New:* reproducible builds.

#### Module 1 — Lambda layers and configuration

**Scope agreed 2026-10-03; steps agreed 2026-10-13.**

**Rebuild reset, 2026-10-30:** the previous settings package, its tests and app wiring were removed after checkpoint commit `6fa708c`. At that point the app returned to lesson 6's fixed cache lifetimes. The replacement is now implemented through step 3b's startup wiring; its local build script check was confirmed on 2026-10-31. Steps 1–3b were reopened, and the checks below track the rebuild. Review the implementation one small part at a time. The behavior below remains the target, while types, function names and wiring can change.

Use Go packages for shared code and Parameter Store for two cache settings.

**Why no Lambda layers:** a layer is a zip that Lambda unpacks into `/opt` and can share across functions. The course uses layers for:

- **Shared code:** validation, response helpers and logging. In Go, packages such as `internal/api` and `internal/repository` are compiled into each Lambda's binary.
- **Shared libraries:** Python loads libraries such as Pillow and Pandas at runtime. This Go build includes its Go dependencies in `bootstrap`.

Layers can still provide external tools such as `ffmpeg` or AWS extensions. The Parameters and Secrets extension reads and caches parameters, but only runs inside Lambda and needs a different layer ARN for each region and CPU architecture. Use the Go SDK here so local runs and unit tests can use the same code.

If a layer is needed later, define it with `aws_lambda_layer_version` and attach it with `layers = [...]`.

**Configuration:** Parameter Store keeps named settings that Lambda can read at runtime. Change a parameter without deploying the API.

- **Environment variables:** keep the table name, bucket name and cache address in Terraform, per environment.
- **Parameter Store:** keep the cache on/off switch and product cache lifetime here, so they can change while the API runs.

##### Part A — On my machine only

- [x] **1. Read the settings.**

  - Create `internal/settings`, avoiding confusion with the AWS SDK's `config` package.
  - Set up a Parameter Store client following `db.NewClient`.
  - Read both parameters below in one `GetParameters` call.
  - Use defaults for missing, empty or unreadable values, and apply limits to the product TTL, following the course's timeout example.
  - Pass the SDK client to `Load(ctx, client, path)`. Unit tests give that client fixed HTTP replies through a plain struct, without AWS calls.

  | Parameter | Default | Limits |
  |---|---|---|
  | `/hands-on/06/dev/cache/enabled` | on | — |
  | `/hands-on/06/dev/cache/product-ttl-seconds` | 3600 seconds (1 hour) | 60–86400 seconds (1 minute–1 day) |

  Include the environment in the path, as in the course's `/store/dev/...`. Module 2, step 1a will bring the AWS client setup together.

  **Check:** unit tests use valid values and handle missing, empty or out-of-range values with the default or nearest limit. *New:* Parameter Store.

  **Rebuilt, 2026-10-30:** `Settings` holds `CacheEnabled` and `ProductTTL`; `Defaults()` returns the default values. `NewClient` prepares the SDK client and `Load` reads both parameters once. The settings unit tests pass. Repository and startup wiring are tracked in steps 3a–3b below.

- [x] **2. Keep the settings for five minutes.**

  - Store the settings and the last read-attempt time in a struct created once during Lambda startup.
  - Reuse the settings for five minutes after each read attempt.
  - After five minutes, let the next request try a refresh, picking up changed values if it succeeds.
  - Limit each Parameter Store read to one second with `context.WithTimeout`, as with cache commands.
  - Update the attempt time even if the read fails, so the next request does not retry immediately.
  - On failure or timeout, log a WARN and keep the last good settings, or defaults if none have been read.
  - Pass time into the code as a plain value so tests can simulate six minutes passing.

  A failed refresh can delay one request by up to one second. Later requests reuse the settings until the next refresh attempt.

  **Check:** unit tests confirm that settings stay unchanged within five minutes, refresh after six, and retain their old values after a failed read without retrying before another five minutes. *Files:* `internal/settings`, `docs/logs-insights.md` (the settings WARN). *New:* refreshing cached settings.

  **Built, 2026-10-30:** `NewRefresher(client, path)` starts with defaults; `Current(ctx, now)` reuses values or calls `Load` when a refresh is due. Tests also cover the exact five-minute boundary, first-load failure, recovery, warnings, the one-second timeout and an earlier caller deadline. The full unit suite passes with race detection. Startup wiring and the confirmed user build check are tracked in step 3b below.

- [x] **3a. Use the settings in the cache.**

  - Pass the settings to `CachedProductRepository` when creating it.
  - Send reads straight to DynamoDB when caching is off.
  - Use the configured product TTL; keep list entries at 30 minutes.
  - Keep deleting cached copies after writes, even when caching is off, so enabling it again does not bring back stale data.

  **Check:** unit tests cover caching off with no copies stored, caching on as in lesson 6, and a write deleting copies while caching is off. *Files:* `repository/cached_product_repo.go` and its tests, `settings/settings.go`, plus the constructor call in `repository/new_store.go`. *New:* controlling the cache with settings.

  **Built, 2026-10-30:** the repository's `CacheSettings` interface accepts `Current(ctx, now)`. A plain `Settings` value returns its values; `Refresher` can supply refreshed ones. Reads follow `CacheEnabled` and `ProductTTL`, while lists keep thirty minutes and writes still invalidate cached copies. Unit tests pass with race detection. The integration fixture uses the new constructor and compiles; its service tests still need CI. Startup selection is tracked in step 3b below.

- [x] **3b. Pass settings into the Lambdas.**

  - Agree how to pass the rebuilt settings through the shared repository setup.
  - Prepare the settings in one place, then update the Lambda entrypoints to supply the required configuration.
  - Use defaults without calling Parameter Store when the path is empty, so local runs and tests need no Parameter Store setup.
  - Fetch settings only when a read needs them. The writers `insert_product`, `update_product` and `process_image` do not fetch them.

  *Recap from lesson 6's steps 7a–7b:* shared setup keeps the entrypoints simple. An empty `CONFIG_PATH` uses defaults, just as an empty `CACHE_ENDPOINT` disables caching.

  **Check:** from `golang/`, `go build ./...`, `go test -tags unit ./...` and `./build.sh` pass. *Files:* `repository/new_store.go`, `cmd/*/main.go` (the same change in each).

  **Implemented, 2026-10-30:** seven entrypoints read `CONFIG_PATH` and pass it to `NewStore`. With Valkey connected, an empty path supplies `settings.Defaults()`; a set path prepares `settings.NewClient` and `settings.NewRefresher`. Values load only during reads. `go build ./...` and the full unit suite with race detection pass.

  **Check passed, 2026-10-31:** I ran `./build.sh` and confirmed eight successful `built build/<name>/bootstrap <hash>` lines, using Go 1.26.5. Step 3b is complete. AWS configuration and deployment checks remain in Part B.

##### Part B — Terraform, deploy, and try it

- [x] **4a. The parameters and permissions.**

  - Create both cache parameters with `aws_ssm_parameter`, using step 1's defaults.
  - Add `ignore_changes = [value]` in each resource's `lifecycle` block, so later applies preserve values changed in AWS.
  - Set `CONFIG_PATH=/hands-on/06/dev` on the Lambdas.
  - Grant `ssm:GetParameters` to the shared read role and the roles for `upload_url` and `image_url`.
  - Scope the permission to the parameter path.

  The photo URL handlers read settings when checking whether a product exists. The writers never fetch settings, so their roles need no Parameter Store permission.

  **Check:** `terraform plan` shows the two parameters, the policy and `CONFIG_PATH` on the Lambdas. *New:* `aws_ssm_parameter` and `ignore_changes`.

  **Naming issue resolved, 2026-11-05:** the first apply rejected both parameter names because their prefix began with reserved `aws`. The prefix was corrected to `/hands-on/06/${var.stage}`; the Lambda environment and IAM ARNs follow it automatically. I then confirmed that the new apply completed without errors. The assistant has not inspected AWS directly; runtime checks remain in step 5.

- [x] **4b. Reach Parameter Store from the VPC.**

  - In `terraform/vpc.tf`, add an **interface endpoint** for `com.amazonaws.eu-west-1.ssm` in both private subnets.
  - Enable private DNS on the endpoint.
  - Give it a security group allowing inbound HTTPS on port 443 from the Lambda security group.
  - Set `enable_dns_hostnames = true` on the VPC, which private DNS requires. This setting changes the VPC in place without an extra charge.

  The endpoint creates a private network interface (ENI) in each subnet. Private DNS makes Parameter Store's usual address resolve to those interfaces.

  **Why:** the VPC has no internet route. Without this endpoint, settings reads time out and use saved settings or defaults; the API works, but parameter changes are not picked up.

  Allow roughly $0.02/h for the two subnet interfaces, plus data processing; see [AWS PrivateLink pricing](https://aws.amazon.com/privatelink/pricing/). Destroy at the end of the session. Lesson 9's Firehose endpoint will reuse the security group and DNS setting.

  **Check:** `terraform plan` shows the VPC changing in place, the security group, its rule and the endpoint. *File:* `terraform/vpc.tf`. *New:* interface endpoints and private DNS. *Recap:* lesson 6's DynamoDB gateway endpoint (8b) and security groups (9).

  **Check passed by user confirmation, 2026-11-05:** `vpc.tf` enables DNS hostnames and adds the shared endpoint security group, HTTPS ingress from the Lambda group, and the SSM interface endpoint in both private subnets with private DNS enabled. Formatting passed locally, and I confirmed applying the corrected configuration without errors. Step 4b is complete. Parameter refresh and cache behavior still need the runtime check in step 5.

- [x] **5. Change a setting without a deploy.**

  - Use the successful deployment and confirm repeated product requests produce cache hits.
  - Switch caching off with `aws ssm put-parameter --name /hands-on/06/dev/cache/enabled --value false --overwrite`.
  - Keep making product requests and allow about five minutes for settings to refresh. The `cache read` log lines stop as reads go directly to DynamoDB.
  - While the parameter is still `false`, run `terraform plan` to confirm it preserves the edited value instead of resetting it to the configured `true`.
  - Set the parameter back to `true` with the same command. After a refresh, the cache log lines and hits return.

  **Check:** the "Every cache read, in order" query in [logs-insights.md](./logs-insights.md) shows the lines stop and return without a deploy. While the parameter is false, `terraform plan` shows no change to its value because of `ignore_changes`; unrelated resources may still have changes. *New:* changing runtime settings.

  **Check passed by user confirmation, 2026-11-06:** the baseline showed cache hits. Switching caching off stopped the `cache read` lines, and my Terraform plan preserved false with no SSM parameter changes. I restored `/hands-on/06/dev/cache/enabled` to `true` through the CLI (version 8), confirmed the stored value, and saw hits return around 1.6–1.8 ms. The settings-refresh warning query for `get_product` returned no rows in the selected hour. I confirmed HTTP 200 for both cache settings and supplied two screenshots showing `200 OK` and the `prod_001` JSON. Both queries and line-by-line explanations are in [logs-insights.md](./logs-insights.md). Step 5 is complete. The earlier plan separately proposed eight Lambda ZIP hash updates and an API Gateway deployment replacement/stage update (1 add, 9 change, 1 destroy); their cause remains unconfirmed, and no apply was requested for this test.

- [x] **6. Notes and clean-up.**

  - Add lesson 7, module 1 to the README: what I built and what tripped me up.
  - Write `docs/notes/07-1-configuration.md`, including why this Go project does not use layers.
  - Run the **destroy** workflow.

  **Progress, 2026-11-06:** I reviewed the existing configuration notes and updated them with the no-layers decision, current Go behavior, private SSM access, Terraform value preservation and confirmed runtime checks. Those notes and step 5's results are committed in `5e9a6d4`. The brief README status and lesson summaries were updated for session handoff. The full README lesson wrap-up and user-run destroy remain; step 6 stays unchecked.

  **Documentation check passed, 2026-11-17:** I reconciled the README with the completed configuration notes: Parameter Store settings and refresh behavior, Go packages instead of layers, private SSM access, `ignore_changes`, the reserved-prefix naming issue and the confirmed cache-switch check. The notes are complete. The README and configuration notes already record my confirmed destroy on 2026-11-08, followed by recreation for module 2. Step 6 is complete using that earlier cleanup confirmation; no new destroy or runtime check was run. Cleanup of the current stack remains explicitly deferred.

Left out on purpose:

- **Layers:** use Go packages for this module's shared code, as explained above.
- **Encrypted parameters (`SecureString`):** these cache settings are not secrets. Secrets Manager comes in phase 4.
- **The course's Powertools parameter cache:** use the Go settings cache from step 2.
- **The course's layer rollback script:** this module creates no layers to roll back.

#### Module 2 — Circuit breakers and retries

**Scope agreed 2026-10-03; steps agreed 2026-10-13.**

Set explicit SDK retries and time limits. Keep circuit breakers out of this build.

The course covers four protections:

- **Timeout:** stop waiting for a service after a time limit.
- **Retry with backoff and jitter:** retry a temporary failure, with increasing and varied waits.
- **Circuit breaker:** temporarily stop calling a service after repeated failures.
- **Bulkhead:** isolate work so one slow service does not hold up everything else.

Follow the course's advice: set timeouts, use the SDK's retries first, consider a circuit breaker only for an important service outside our control, and write down the decisions.

Where 06 starts:

- The SDK already retries AWS calls with backoff and jitter, as chosen in lesson 5; its settings still use defaults.
- The cache falls back to DynamoDB, and API handlers use separate Lambdas.
- The cache has a one-second connection limit and a 500 ms command limit, from lesson 6.
- Module 1's rebuild will add a one-second limit to Parameter Store reads.
- Lambda allows ten seconds, but DynamoDB calls have no explicit timeout yet.

Add DynamoDB time limits so a slow call leaves time for the handler to return an API error before Lambda stops it.

**Time budget:** plan for three attempts of two seconds, plus two waits of at most one second: eight seconds for one AWS operation. Set the whole request's deadline one second before Lambda's ten-second deadline, leaving time to return the response.

##### Part A — On my machine only

- [x] **1a. One place for AWS config.**

  - Create `internal/awsconfig` with `Load(ctx)`, calling `config.LoadDefaultConfig`.
  - Use it in `db.NewClient`, `storage.NewClient` and the settings' Parameter Store client.
  - Keep the existing behavior for this step.

  **Why:** AWS config supplies the region, credentials, retries and HTTP settings. Steps 1b and 2 can then set retry and timeout behavior in one place for all three clients.

  **Check:** from `golang/`, `go build ./...` and `go test -tags unit ./...` pass, with behavior unchanged. *Files:* `awsconfig/awsconfig.go`, `db/client.go`, `storage/client.go`, the settings' client. *New:* shared AWS config.

  **Built and checked, 2026-11-07:** after an explanation, I authorized this step. `awsconfig.Load(ctx)` delegates to the existing SDK loader, and the three client constructors now call it. Existing error handling, SDK defaults and settings refresh behavior are unchanged. `go build ./...` and `go test -tags unit ./...` passed with Go 1.27.3 and `GOCACHE=/tmp/aws06-awsconfig-go-cache`. No dependencies changed; no Terraform, AWS commands or `./build.sh` were run. Review the short function and one caller before step 1b.

- [x] **1b. Explicit retry settings.**

  - Set retry options in `internal/awsconfig` for all three AWS clients.
  - Use **standard** mode: backoff, jitter and a retry quota to limit repeated calls to a struggling service.
  - Set **three attempts in total**, including the first call.
  - Limit the wait between attempts to one second.

  Go's `MaxAttempts` includes the first call. The course's boto3 example counts retries, so the same number there allows one extra call. Keep adaptive mode out of this step; it can delay even the first request.

  **Check:** a unit test reads the configured retryer and confirms three total attempts, as in the course demo. *New:* explicit retry settings.

  **Built and checked, 2026-11-07:** `awsconfig.Load` now supplies a fresh standard retryer for each service client, with `MaxAttempts = 3` and `MaxBackoff = time.Second`. The SDK keeps its retry checks, backoff and retry quota. A unit test confirms standard mode, three total attempts, delays within one second and separate retryers, even when environment variables request adaptive mode and seven attempts. `go build ./...` and `go test -tags unit ./...` passed. No dependencies changed, and no AWS or Terraform commands were run. The two-second HTTP timeout remains in step 2.

- [x] **2. A time limit per attempt.**

  - Set a two-second HTTP client timeout in `internal/awsconfig`.
  - Apply it to the DynamoDB, S3 and Parameter Store clients.
  - Let the SDK retry timed-out attempts within the three-attempt limit.
  - Keep Parameter Store's one-second read deadline from module 1; the shorter limit takes effect first.

  **Check:** from `golang/`, `go build ./...` and `go test -tags unit ./...` pass. *New:* HTTP timeouts.

  **Built and checked, 2026-11-08:** `awsconfig.Load` creates the SDK's HTTP client with `WithTimeout(2 * time.Second)` and supplies it through `config.WithHTTPClient`. All three service constructors already use this configuration. The existing standard retry settings are retained, and Parameter Store's one-second read context still takes precedence. The configuration unit test now also checks the HTTP timeout. Build and unit tests passed using `GOCACHE=/tmp/aws06-awsconfig-go-cache`. No dependencies changed; no Terraform, AWS commands or `./build.sh` were run. The whole-request deadline and timeout-to-503 handling remain in steps 3–4.

- [x] **3a. Prepare a request context.**

  - Add a shared `requestContext` helper in `internal/api`.
  - Read the deadline from the context Lambda gives the handler.
  - Set a request deadline one second earlier.
  - Leave contexts without a deadline unchanged, including the usual unit test contexts.
  - Return a cancel function so handlers can release the timer when they finish.

  This leaves time to return an API response before Lambda's timeout. Build and commit the helper before wiring the handlers in 3b. Step 4 maps timeout errors to 503.

  **Check:** unit tests confirm the earlier deadline, immediate cancellation when that deadline has already passed, preserved request IDs and unchanged contexts without a deadline. *Files:* `api/request_context.go` and its tagged unit test. *New:* request deadlines.

  **Built and checked, 2026-11-08:** step 3 was split before implementation into the helper (3a) and handler wiring (3b), to keep each change small. `requestContext(ctx)` returns a context whose deadline is one second before the supplied deadline, plus its cancel function. Without a deadline, it returns the same context and a cancel function that does nothing. Tagged unit tests cover the deadline, immediate expiry when less than one second remains, preserved request IDs and cancellation without canceling the parent. Build and the full unit suite passed. The helper is not called by handlers yet; review and commit 3a before 3b. No dependencies, Terraform or AWS changes.

- [x] **3b. Pass the request context through the handlers.**

  - Call `requestContext` at the start of the product and photo handlers, including `ProcessImage`.
  - Defer the cancel function until the handler returns.
  - Pass the returned context through repository and signing calls so they stop when its deadline expires.

  **Check:** build and unit tests pass; handler tests confirm repository and signer calls receive the earlier deadline. *Files:* `api/product_handler.go`, `api/image_handler.go`, `api/handler_context_test.go` (the same wiring in each handler). *Recap:* 3a's request context.

  **Built and checked, 2026-11-08:** all seven repository-using handlers call `requestContext` once and defer its cancel function. Their existing repository and signer calls use the returned context. `ProcessImage` shares one context across the whole event; `options` has no dependency calls and needs no change. A tagged unit test uses plain structs to record contexts across all handlers, both query branches and two S3 records. It checks the deadline is exactly one second earlier, the request ID is preserved, the context is shared and canceled on return, and Lambda's original context stays active. Build and the full unit suite passed with `GOCACHE=/tmp/aws06-awsconfig-go-cache`. Existing tests without deadlines still pass. No dependencies, Terraform or AWS changes; timeout-to-503 handling remains in step 4.

- [x] **4. Return 503 for timeouts.**

  - Rename `isThrottled` from lesson 5 to `isTemporary`.
  - Recognize both throttling and timeout errors.
  - Map both to `ErrUnavailable`, which returns 503 with the existing "try again later" message.
  - Keep other unexpected errors as 500 responses.

  **Check:** unit tests map throttling and timeout errors to `ErrUnavailable`, but leave another AWS error unmapped. A handler with an expired deadline returns 503 without waiting. *Seen in lesson 5.*

  **Built and checked, 2026-11-08:** `isTemporary` replaces `isThrottled` in all six DynamoDB repository methods. It recognizes wrapped context deadlines, HTTP/network timeouts and AWS timeout codes alongside the existing throttling codes. Other errors, including cancellation without a timeout, are not classified as temporary. Unit tests check classification and all six methods' mapping, plus the real GET handler/repository/SDK path with fixed HTTP errors. Both a timed-out attempt and an expired request deadline return the existing 503 response with `service_unavailable` and `request_id`; an expired request makes no HTTP attempt. Build and the full unit suite passed with `GOCACHE=/tmp/aws06-awsconfig-go-cache`. No dependencies, Terraform or AWS changes. The live timeout check remains in step 5.

##### Part B — Deploy, check, and write it down

- [x] **5. Check a real timeout response.**

  - Temporarily set the per-attempt timeout to one millisecond.
  - Deploy with the **apply** workflow, as with the interlude's deliberate failure check.
  - Call `GET /products/<fresh-id>` using an ID that has not been queried before, so a cache hit cannot bypass DynamoDB.
  - Check for 503 with code `service_unavailable` and a `request_id` in the response body.
  - Restore the two-second timeout and deploy again.
  - Call `GET /products/prod_001` to confirm normal reads work again.

  The fresh ID does not need to exist: DynamoDB must perform the lookup before it can return "not found". The timeout should produce 06's structured error response rather than API Gateway's 502 or 504.

  **Check:** the deliberately short timeout returns 503. After restoring it, `GET /products/prod_001` returns 200 and end-to-end tests are green. *New:* checking a deployed timeout.

  **Failure check passed, 2026-11-08:** the one-millisecond trial is committed in `140cf1d`. The workflow's e2e step failed with the expected 503s. My fresh-ID request returned HTTP 503, `service_unavailable`, the existing try-again-later message and request ID `cd48b0c5-e8f8-44e0-a7a2-b71c775fd73a` at 19:41 UTC. The assistant restored the source and test to two seconds and passed local build/unit checks. The restoration is committed in `1ad90d8`.

  **Recovery check passed by user confirmation, 2026-11-10:** `GET https://yusqgys9tg.execute-api.eu-west-1.amazonaws.com/dev/products/prod_001` returned HTTP 200 and the expected Wireless Headphones JSON at 18:43 UTC. I also confirmed the recovery workflow's e2e tests passed. An initial 403 came from a duplicated `/dev/dev` path; the corrected path worked. Both halves of step 5 are complete. Next is step 6's decision table, notes and user-run cleanup; do not repeat the deployments or timeout trial.

- [x] **6. Write down the decisions (cleanup deferred).**

  - Add a short resilience table to the README, following the course's advice to make trade-offs explicit.
  - Include rows for DynamoDB, the cache, Parameter Store, S3 presigning and the S3 trigger.
  - Record each one's protection, the reason for it and the lesson or step that added it.
  - Note that presigning does not call S3, while the S3 trigger runs asynchronously with two Lambda retries and a DLQ deferred under "After the course".
  - Write `docs/notes/07-2-resilience.md` in first person, explaining how the decisions apply to 06 in Go.
  - Cleanup is deferred by my 2026-11-10 decision: keep the deployed stack for the next lesson and run the **destroy** workflow when I finish using it.

  *Recap:* cache protections come from lesson 6; settings protections come from module 1.

  **Check:** every listed service or flow has a row with its protections and reasons.

  **Documentation written, 2026-11-10:** the README now has all five service/flow rows, with protections, reasons and lesson/step references. `docs/notes/07-2-resilience.md` explains timeouts, SDK retries, backoff/jitter, request deadlines, 503 errors, fallback, the circuit-breaker decision, isolation and the asynchronous trigger's separate retries and deferred DLQ. The table was checked against the current code and AWS's documented defaults. This is documentation only; no Go, Terraform or AWS checks were rerun. The current stack is still deployed. I then chose to keep the existing infrastructure for the next lesson rather than destroy and recreate it. The documentation check passes, so step 6 is complete with cleanup explicitly deferred. The stack is still deployed; idle charges continue. Lesson 8's proposed steps still need agreement before implementation.

**Not built, and why** (decided 2026-10-03):

- **A circuit breaker:** the course reserves it for an important service outside our control, such as a payment provider, and considers it unnecessary for DynamoDB here. Keep lesson 5's decision to leave it out. The cache has a short timeout and fallback from lesson 6. Revisit if 06 depends on a third-party API or logs show a failing cache slowing many requests.
- **A separate retry loop:** the SDK's standard mode already provides backoff and jitter. Wrapping it with the course's `retry_with_exponential_backoff` or decorator could multiply three application attempts by three SDK attempts into nine calls.
- **Choosing a jitter style (full, decorrelated or equal):** leave this to the SDK.
- **Reserved concurrency as a bulkhead:** handlers already use separate Lambdas. Reserving concurrency needs spare account capacity and evidence that one handler is using capacity others need.
- **The course's checkout degradation (payment, shipping, inventory and email):** 06 has no orders. Its optional cache already falls back to DynamoDB.
- **Handling `Retry-After`:** leave AWS retry behavior to the SDK. Revisit this header when adding a third-party HTTP API.

### Lesson 8 — Adding asynchronous processing

Build on lesson 6's photo trigger and lesson 7's error handling:

- **Module 1 — Queues and topics:** learn SQS and SNS, then add a queue for photo processing.
- **Module 2 — Event-driven architecture:** publish product changes and add an SNS email notification.

Course reference: [Adding Asynchronous Processing](../../aws-skill-builder/training/aws_developer/08-adding_asynchronous_processing/).

#### Module 1 — Queues and topics

**Scope agreed 2026-10-04; steps 1–2 agreed 2026-11-10; steps 3–4 agreed 2026-11-11; steps 5–6 agreed 2026-11-13.**

The two messaging services have different jobs:

- **SQS queue:** hold work until a worker processes it successfully.
- **SNS topic:** send a copy of a message to multiple subscribers.

Follow the course's advice: stay synchronous when the caller needs an immediate answer. Use asynchronous processing for background work or several independent reactions. When unsure, start synchronous.

**Build a queue for the photo trigger:** change the flow to `S3 → SQS → process_image`.

- Store upload notifications in the queue; the photos stay in S3.
- Retry failed messages after their visibility timeout.
- Move messages that still fail after five receives to a **dead-letter queue (DLQ)** for inspection.

The original direct trigger from lesson 6 had no DLQ: after Lambda's two retries of a function error, the failed event could be discarded. This module closes that gap with the checked S3 → SQS → Lambda flow and SQS DLQ.

**Keep SNS for module 2** (decision agreed 2026-10-04). Publishing from the API handler risks saving the product but losing the notification if the send fails. Module 2 proposes publishing from DynamoDB's change records, with an SNS email notification.

##### Part A — Terraform

- [x] **1. The queue and dead-letter queue.**

  - Create `aws-hands-on-06-dev-image-uploads-dlq` first.
  - Set its message retention to 14 days, the SQS maximum.
  - Create the main queue, `aws-hands-on-06-dev-image-uploads`.
  - Set its **visibility timeout** to 60 seconds, following the course demo.
  - Add a **redrive policy** pointing to the DLQ, with `maxReceiveCount = 5`.

  The visibility timeout hides a received message while it is being processed. If processing fails, the message becomes available again after that timeout.

  Sixty seconds is six times Lambda's ten-second timeout. AWS recommends this minimum and at least five receives before moving a message to the DLQ, allowing several retry attempts. See [AWS's SQS configuration guidance](https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-configure.html).

  **Check:** `terraform plan` shows the two queues and the redrive policy. *New:* SQS.

  **Written, 2026-11-10:** I authorized step 1 with "doit" after the explanation. `terraform/sqs.tf` defines both standard queues using `local.name`, a 14-day DLQ retention period, a 60-second main-queue visibility timeout and an inline redrive policy with `maxReceiveCount = 5`. The DLQ ARN reference makes Terraform create it before the main queue. S3 notifications and Lambda wiring stay as they are until their own steps. The user supplied the GitHub Actions plan on 2026-11-10: both queues are planned with the expected names, 60-second main visibility timeout and 14-day DLQ retention. The redrive policy is computed until the referenced DLQ ARN exists; source sets `maxReceiveCount = 5`. The plan check passes and step 1 is checked; deployment is still unconfirmed. The total is 3 additions, 1 change and 1 destruction because the API Gateway deployment snapshot is also replaced and the stage updated. Its redeployment hash changed; the reason that hash changed is not established by the excerpt. No API, Lambda, VPC or subnet replacement is shown. I am keeping the existing stack for continuation.

- [x] **2. Send S3 notifications to the queue.**

  - Change lesson 6's bucket notification to target the main queue, keeping the `products/` prefix and `.jpg` suffix.
  - Add a **queue policy** allowing S3 to call `sqs:SendMessage`, restricted to this bucket's ARN.
  - Have Terraform create the queue policy before updating the bucket notification.
  - Remove the old permission for S3 to invoke `process_image` directly.

  *Recap from lesson 6:* a resource policy says who may use a resource. The queue policy allows S3 to send messages, as `aws_lambda_permission` previously allowed S3 to invoke the Lambda.

  **Check:** `terraform plan` shows the notification changing, the queue policy added and the old Lambda permission removed. *New:* queue policies.

  **Written, 2026-11-10:** I authorized step 2 with "do it" after the explanation. `terraform/sqs.tf` now attaches a policy allowing the S3 service to send to the main queue, restricted to the product-images bucket ARN and my account ID. `terraform/s3.tf` changes the existing notification to a queue destination with the same object-created events and `products/` / `.jpg` filters. It waits for the queue policy; the direct S3-to-Lambda permission is removed. Terraform formatting and whitespace checks pass. The intermediate change was intended for planning only until steps 3–4 were ready. On 2026-11-11 I supplied a workflow screenshot showing the test and plan jobs green and the apply and seed steps successful, so step 2 is now checked and deployed. The overall apply job is red because the subsequent photo e2e test failed. `TestProductAPI` passed (6.29s); `TestProductPhotoFlow` failed (19.91s), with no `image_key` after 15 tries. The source now routes S3 notifications to SQS, but the Lambda still accepts direct S3 events and has no queue event source mapping. This explains the incomplete photo flow. Queue contents have not been independently inspected. Next: explain and agree step 3, then add the mapping/permissions in step 4 and deploy together; do not hide the failure by changing or skipping the test.

##### Part B — The Lambda reads the queue

- [x] **3. Process a batch of queue messages.**

  **Implementation agreed, 2026-11-11:** keep this to three Go files: add `api/image_queue_handler.go`, its tagged unit test, and switch `cmd/process_image/main.go` to the new `ProcessImageQueue` method. The queue handler reuses the existing `ProcessImage` method to save each decoded S3 event, preserving its deadline, key handling and metadata logic. The two new ideas are decoding the message body and returning a partial batch response. No new dependencies or Terraform connection in this step. Update log field documentation alongside the queue error log.

  - Change `process_image` to receive an SQS event with up to ten messages.
  - Decode each message's body as an S3 event, then process its records using lesson 6's `SetImage`.
  - Skip S3's `s3:TestEvent` notification as a successful message.
  - Keep processing other messages when one fails.
  - Return a **partial batch response** listing only the failed SQS message IDs, so only those messages are retried.

  A standard queue can deliver a message more than once. Reprocessing the same photo event writes the same key and metadata again, so duplicate delivery is safe.

  **Check:** unit tests cover a successful batch, a batch reporting only its one failed message, and an S3 test message skipped without error. *New:* SQS events and partial batch responses.

  **Built and checked, 2026-11-11:** `ProcessImageQueue` loops over the SQS batch, decodes each body, skips `s3:TestEvent` and calls the existing `ProcessImage` method for its S3 records. A failed decode, empty notification or save adds that SQS message ID to `BatchItemFailures`; later messages still run. The handler returns the response with a nil error so one failure does not fail the whole batch. `cmd/process_image/main.go` now registers this queue handler. Six tagged unit tests cover multiple messages/records, mixed successes and failures, S3 test messages, invalid payloads, repository errors and the same earlier deadline/request ID across messages. `go build ./...` and `go test -tags unit ./...` passed with `GOCACHE=/tmp/aws06-awsconfig-go-cache`. Formatting and whitespace checks pass. The new `message_id` error field and the existing all-errors query are documented in `logs-insights.md`; no query was run. No new dependencies, Terraform changes, AWS calls or deployed e2e checks in this step. The source is not confirmed deployed; step 4 must still connect polling, permissions and `ReportBatchItemFailures` before the photo flow can recover.

- [x] **4. Connect the queue to Lambda.**

  - Add an **event source mapping** from the queue to `process_image`.
  - Set the batch size to ten and the batch window to zero seconds, as agreed on 2026-11-11. Ten is a maximum; the poller can invoke Lambda with fewer messages.
  - Enable `ReportBatchItemFailures` so Lambda uses the failed-message IDs returned in step 3.
  - Grant the Lambda role `sqs:ReceiveMessage`, `sqs:DeleteMessage` and `sqs:GetQueueAttributes` on this queue only.

  Lambda manages polling and calls the handler with each batch. Without `ReportBatchItemFailures`, a normally returned failure list is ignored and Lambda can delete the whole batch as successful, as shown in the course demo.

  **Check:** `terraform plan` shows the mapping with `ReportBatchItemFailures` and the permissions scoped to this queue. *New:* SQS event source mappings.

  **Written, 2026-11-11:** after discussing batch size and the zero-second window, I authorized step 4 with "okay proceed to 4". `terraform/iam.tf` adds `image_uploads_consume` with the three queue actions, restricted to the main queue ARN, and attaches it only to the process-image role as `process_image_queue`. `terraform/lambda.tf` adds the `image_uploads` event source mapping, with `batch_size = 10`, `maximum_batching_window_in_seconds = 0` and `function_response_types = ["ReportBatchItemFailures"]`. The mapping references the Lambda resource so it waits for its code update and explicitly waits for the queue-policy attachment to the role. Terraform formatting and whitespace checks pass. No Go or dependency changes, and no unit rerun was needed. I subsequently supplied console screenshots on 2026-11-11 showing the deployed S3 queue policy and enabled SQS-to-Lambda mapping, with batch size 10, batch window None (zero seconds) and Report batch item failures Yes. I explicitly confirmed the latest apply workflow's e2e tests, including the photo flow, passed. Step 4 is checked and the earlier photo-flow failure is resolved. HEAD is `3440742`. These are user-supplied console and test confirmations; the assistant did not query AWS or inspect the latest CI logs. The deliberate failing-message/DLQ check remains in step 5.

##### Part C — Deploy and check

- [x] **5. Check a good photo and a failing message.**

  - Run the **apply** workflow.
  - Upload a photo for an existing product and check that `image_key` appears on it.
  - Upload `products/not-a-product/main.jpg`, for a product that does not exist.
  - Watch that notification fail repeatedly and move to the DLQ after five receives, allowing about five minutes with the 60-second visibility timeout.
  - Inspect the DLQ message in the SQS console or with `aws sqs receive-message --queue-url <dlq-url>`.

  A message that repeatedly fails is a **poison message**. Here, the missing product makes the photo update fail each time.

  **Check:** the valid photo's metadata is saved, the failing notification reaches the DLQ after about five minutes, and the main queue is empty. *New:* checking retries and DLQ delivery.

  **Check passed, 2026-11-13:** I previously confirmed the apply workflow's e2e tests passed, including `TestProductPhotoFlow`, on 2026-11-11. I then uploaded `products/not-a-product/main.jpg` directly to S3. My logs show five failed attempts for message `04c5dd53-8c9b-4803-92ee-0d3e916ee276`, from 09:24:57 to 09:28:57 UTC, roughly 60 seconds apart, each reporting `product not found`. My console screenshots show that same message in `aws-hands-on-06-dev-image-uploads-dlq` and the main queue with zero available messages and zero in flight. This completes both parts of step 5; no repeat apply or good-photo check is needed. The evidence comes from my logs and screenshots, not independent AWS/CI inspection by the assistant. No new Logs Insights query was run. Cleanup remains deferred.

  *Proposed follow-up from course 12, to agree before implementation:* automate this case as an end-to-end test that checks the message actually reaches the DLQ. Allow roughly five minutes for the test, or agree on a shorter visibility timeout for dev.

- [x] **6. Notes and clean-up (cleanup deferred).**

  - Run lesson 6's `TestProductPhotoFlow` to check the full photo flow through the queue. **Passed by my confirmation on 2026-11-11; no repeat run needed for these docs.**
  - Add lesson 8, module 1 to the README: what I built and what tripped me up.
  - Write `docs/notes/08-1-async.md` in first person, explaining how each point applies to 06 in Go.
  - Remove the completed "DLQ for the S3 trigger" row from "After the course" once its check passes.
  - Run the **destroy** workflow unless the explicit continuation exception applies. **Cleanup remains deferred under my 2026-11-10 decision to reuse the stack.**

  **Check:** the README and lesson notes are written, the completed DLQ follow-up is removed, the existing photo end-to-end test passes through the queue, and cleanup is confirmed or explicitly deferred.

  **Check passed, 2026-11-13:** the README describes the deployed flow and what tripped me up. My [lesson notes](./notes/08-1-async.md) cover queues and topics, synchronous and asynchronous work, polling, time limits, partial batch responses, permissions, duplicates, monitoring, SNS filtering and delivery, the course's compensation workflow, and the live failure check, with each idea applied to 06. The completed DLQ row is removed from "After the course". The docs were checked against the saved module 1 samples, Go/Terraform source, my live evidence and official AWS documentation. The photo e2e pass was already confirmed on 2026-11-11, and the failing-message/DLQ check passed on 2026-11-13. No Go tests, builds, Terraform or AWS commands were rerun for these docs. Step 6 and module 1 are complete with cleanup explicitly deferred; the stack is not confirmed destroyed.

Not built, and why (decided 2026-10-04):

- **An SNS topic in this module:** planned for module 2's product-change email notification.
- **A FIFO queue:** use a standard queue and make processing safe for duplicate messages; this module does not add strict ordering.
- **The course's queue-depth scaling script:** Lambda's event source mapping manages consumer scaling.
- **The order workflow, rollback and customer email/SMS messages:** 06 has no orders or customers.
- **Custom message attributes and long-polling settings:** no custom attributes are needed, and the event source mapping handles long polling.

#### Module 2 — Event-driven architecture

**Scope agreed 2026-10-04. I agreed steps 1–2 and step 3's split on 2026-11-13, then steps 4a–4b and 5a–5d on 2026-11-17 and 2026-11-18. Step 6's live checks and step 7's cleanup both passed on 2026-11-19.**

An **event** announces that something happened. Use EventBridge rules to match its contents and send it to the relevant targets.

- Configure retries and dead-letter queues for delivery failures.
- Expect **eventual consistency**: the API can answer before reactions such as email delivery have finished.

**Build a "Product Changed" event and an email notification.** An EventBridge rule sends matching events to SNS, which emails me. This is the SNS work planned in module 1, following the course's rule-to-topic example.

```text
Product update in the Products table
    ↓
DynamoDB stream
    ↓
EventBridge Pipe
    ↓
Catalog event bus
    ├─ Catch-all rule → CloudWatch Logs          (deployed and checked)
    │
    └─ Product-change rule → SNS topic → my email (deployed and checked)
```

Both rules can receive the same event; the email branch extends the existing flow.

The [product-change events diagram](./diagrams/33-product-change-events.md) shows both branches in Mermaid, with the deployed and planned parts labelled.

**Publish from database changes** (decision agreed 2026-10-04):

- Record product creates, edits and photo metadata changes with **DynamoDB Streams**.
- Forward those records to the bus with an **EventBridge Pipe**, an AWS-managed connector configured in Terraform.
- Configure retries and a DLQ for failed delivery.

The course publishes from its API handlers after saving. A save can succeed while that separate publish fails. Reading the database's change records avoids relying on the handler to perform both operations. Streams and Pipes extend the course's samples without adding Go code to publish events.

##### Part A — Terraform: from the save to the bus

- [x] **1. A stream on the Products table.**

  - Set `stream_enabled = true` on the Products table.
  - Set `stream_view_type = "NEW_AND_OLD_IMAGES"` to include product values before and after updates.
  - Expect `INSERT` records for new products and `MODIFY` records for edits and photo updates.

  Seed writes also produce change records, so seeding after an apply can generate events.

  **Check:** `terraform plan` updates the existing table in place without replacing it. *New:* DynamoDB Streams.

  **Plan check passed, 2026-11-13:** `terraform/dynamodb.tf` enables the stream with `NEW_AND_OLD_IMAGES`. My supplied plan shows the existing Products table updated in place, `stream_enabled` changing from false to true and the stream ARN computed after apply. The total is 0 to add, 9 to change and 0 to destroy: one table update and eight Lambda package-hash updates. This step changed no Go source; the reason for those hash differences is not established by the plan. Formatting and whitespace checks pass. Step 1 is checked, but no apply or deployed stream is confirmed. The assistant ran no Go tests, builds, Terraform init/validation/plan or AWS commands.

- [x] **2. The event bus and its log.**

  - Create the custom bus `aws-hands-on-06-dev-catalog`.
  - Add a catch-all rule for events on this bus.
  - Send those events to a CloudWatch log group.
  - Allow EventBridge to write to that log group.

  Follow the course's one-bus-per-business-area approach: 06 has one catalog area. The log provides evidence of the events published to it.

  **Check:** `terraform plan` shows the bus, rule, log group and log-write permission. *New:* EventBridge.

  **Plan check passed, 2026-11-13:** my supplied plan shows all five new resources: the named catalog bus, catch-all rule using `source` exists, `/aws/events/aws-hands-on-06-dev-catalog` with seven-day retention, log-write resource policy and target connecting the rule to the group. The target ARN and policy document are computed until the log group exists; local source scopes writes to that group and makes the target wait for its permission, following [AWS's CloudWatch Logs permissions example](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-use-resource-based.html#eb-cloudwatchlogs-permissions). The excerpt also includes step 1's pending in-place stream update and the eight previously seen Lambda package-hash updates; their cause remains unconfirmed. Formatting and whitespace checks pass. Step 2 is checked, but no apply or live log delivery is confirmed. The assistant ran no Go tests, builds, Terraform init/validation/plan or AWS commands. Product changes will reach the bus after the Pipe is connected in step 3.

**Step 3 is split into 3a–3d.** Build, check and commit each part before moving on. Deploy the connection in 3d, once all its pieces are ready.

- [x] **3a. A DLQ for the Pipe.**

  - Add `aws-hands-on-06-dev-catalog-pipe-dlq` in `terraform/sqs.tf`.
  - Use a standard queue with 14-day retention, following module 1's DLQ.
  - Keep it separate from the photo-upload DLQ so I can tell which part failed.

  **Why:** keep stream records that exhaust the Pipe's configured processing attempts for investigation.

  **Check:** my `terraform plan` includes the new DLQ with the expected name and retention. It is not connected to a Pipe yet. *Seen in module 1:* SQS DLQs.

  **Plan check passed, 2026-11-13:** my supplied plan shows `aws_sqs_queue.catalog_pipe_dlq` with the expected name, `fifo_queue = false` and `message_retention_seconds = 1209600` (14 days). The total is 6 to add, 9 to change and 0 to destroy: step 2's five resources plus this queue, the pending table stream update and the eight previously seen Lambda package-hash updates. Formatting and whitespace checks pass. Step 3a is checked; no apply or Pipe connection is confirmed. The assistant ran no Terraform init/validation/plan or AWS commands.

- [x] **3b. The Pipe's IAM role and permissions.**

  - Add a role in `terraform/iam.tf` that EventBridge Pipes can assume.
  - Allow it to read this Products stream.
  - Give `dynamodb:ListStreams` a separate `Resource = "*"` statement because that discovery action does not support a stream ARN. Keep record reads restricted to the Products stream.
  - Allow `events:PutEvents` on the catalog bus only.
  - Allow `sqs:SendMessage` on the new Pipe DLQ only.
  - Follow the existing role, policy and attachment layout.

  **Why:** the Pipe needs permission to read changes, forward them and preserve failed records.

  **Check:** review the source and my `terraform plan` for the Pipes trust policy and permissions scoped to the stream, bus and DLQ. ARNs for resources not yet created may be computed until apply. *Seen earlier:* IAM trust and permission policies; *New:* the Pipe's execution role.

  **Source and plan check passed, 2026-11-13:** I reviewed and clarified the policy comments with the assistant, then supplied a plan showing the `catalog_pipe` role, permissions policy and attachment being created. The trust policy names `pipes.amazonaws.com` and restricts `aws:SourceAccount` to my account. The permissions document is computed until its resource ARNs exist; local source was checked for record reads restricted to the Products stream, publishing restricted to the catalog bus and sends restricted to the Pipe DLQ. Only `ListStreams` uses a wildcard resource, following the [DynamoDB permission reference](https://docs.aws.amazon.com/service-authorization/latest/reference/list_dynamodb.html#amazondynamodb-ListStreams) and [Pipes permissions guidance](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-pipes-permissions.html). The excerpt also includes the previously checked resources and pending stream/Lambda updates. Formatting and whitespace checks pass. Step 3b is checked; no apply or Pipe connection is confirmed. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

- [x] **3c. Connect the stream to the bus.**

  - Add an EventBridge Pipe in `terraform/pipes.tf` using the Products stream, catalog bus and role from the earlier parts.
  - Set emitted events' `source` to `catalog.products` and `detail-type` to `Product Changed`.
  - Start at `TRIM_HORIZON` (the oldest available record), with `batch_size = 1` and a zero-second batching window, so startup changes are included and each batch is easy to inspect.
  - Set `maximum_retry_attempts = 3` for customer invocation errors and `maximum_record_age_in_seconds = 3600` (one hour). The retry count is in addition to the initial attempt; AWS internal errors have separate retry handling.
  - Configure the source's dead-letter settings to use 3a's DLQ when retry or age limits are reached. Records already over the age limit can go straight to the DLQ without a processing attempt. One hour leaves time before DynamoDB's 24-hour stream expiry.
  - Make the Pipe wait for its role's permissions and the catch-all logging target.

  **Why:** this is the managed connector that reads database changes and sends events to our bus.

  **Check:** my `terraform plan` shows the Pipe with the expected source, target, role, event labels, retry settings and DLQ. Deployment waits for 3d. *New:* EventBridge Pipes and stream starting position.

  **Plan check passed, 2026-11-15:** my supplied plan shows `aws_pipes_pipe.catalog` with `RUNNING`, `TRIM_HORIZON`, batch size one, zero batching delay, three retries, a 3600-second record-age limit, a DLQ and the agreed event labels. The role, source, target and DLQ ARNs are computed until apply; their references were checked in local source against the earlier resources. The total is 10 to add, 9 to change and 0 to destroy, including the pending table update and eight previously seen Lambda package-hash updates whose cause remains unconfirmed. The configuration was written on 2026-11-13 following AWS's [starting-position guidance](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-pipes-dynamodb.html) and [retry/DLQ behavior](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-pipes-error-troubleshooting.html). Formatting and whitespace checks pass. Expected event fields are documented in `logs-insights.md`; no query or live delivery check has been run. Step 3c is checked; deployment and the product-change check remain in 3d. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

- [x] **3d. Deploy and check one product change.**

  - Review the combined plan, then run the **apply** workflow to deploy the stream, bus, logging and Pipe together.
  - Update a product with `PUT` and inspect the catch-all log group.
  - Match the event using the product ID; seed writes can also produce events.
  - Check `source = catalog.products`, `detail-type = Product Changed` and the product's before/after values in the change record.

  **Why:** the plan checks the resources; this checks that a real database change reaches the log.

  **Check:** I confirm deployment and a `PUT` produces the expected product-change event in the catch-all log. Email comes in steps 4–6. Cleanup remains explicitly deferred. *New:* checking the stream-to-bus flow.

  **Deployment and live check passed, 2026-11-17:** I confirmed the GitHub Actions apply succeeded. My `PUT /products/prod_001` returned price 189.99, version 2 and `updated_at = 2026-11-17T08:52:00Z`. I then supplied the matching event from `/aws/events/aws-hands-on-06-dev-catalog`, timestamped `2026-11-17T08:52:01Z`: `source = catalog.products`, `detail-type = Product Changed`, `detail.eventName = MODIFY` and `detail.dynamodb.Keys.id.S = prod_001`. Its `OldImage` has price 199.99 and version 1; its `NewImage` has price 189.99 and version 2. This confirms the stream-to-bus-to-log flow. The deployed commit was not separately supplied, and the earlier Lambda package-hash differences remain unexplained. No catalog-event Logs Insights query was run. Cleanup remains explicitly deferred; no destruction is confirmed.

##### Part B — The listener: an email

**Step 4 is split into 4a–4b.** Build, check and commit each part before moving on.

- [x] **4a. The SNS topic and publish permission.**

  - Create the standard topic `aws-hands-on-06-dev-product-changes` in `terraform/sns.tf`.
  - Add a topic policy allowing EventBridge to call `sns:Publish` on this topic.

  *Recap from module 1:* the topic policy is a resource policy, like the queue policy allowing S3 to send messages.

  **Check:** my `terraform plan` shows the named topic and its policy, with `events.amazonaws.com` allowed to publish to this topic only. The rule and target come in step 5. *File:* `terraform/sns.tf`. *New:* SNS topics.

  **Source and plan check passed, 2026-11-17:** my supplied plan shows `aws_sns_topic.product_changes` being created as `aws-hands-on-06-dev-product-changes` in `eu-west-1`, with `fifo_topic = false`, and `aws_sns_topic_policy.product_changes` being created. The policy is computed until the topic ARN exists; local source confirms that it allows `events.amazonaws.com` to call `sns:Publish` on this topic only, following [AWS's SNS permissions example](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-use-resource-based.html#eb-sns-permissions). The excerpt also shows eight Lambda package-hash updates, as seen in earlier plans; their cause remains unconfirmed, and the final plan summary was not supplied. Formatting and whitespace checks pass. Step 4a is checked; no deployment is confirmed for these additions. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

- [x] **4b. The email subscription and address configuration.**

  - Add the required `product_changes_email` variable in `terraform/variables.tf`.
  - Add the topic's email subscription in `terraform/sns.tf`, using that variable for its address.
  - Supply the address through `TF_VAR_product_changes_email` locally and the `PRODUCT_CHANGES_EMAIL` GitHub Actions repository variable in CI; keep it out of the repo.
  - Pass that variable to the workflow's Terraform plan, apply and destroy jobs.

  AWS sends a subscription-confirmation email after deployment. Click its link before expecting event notifications.

  **Check:** my Terraform plan shows an email subscription to 4a's topic with the intended address, and the workflow supplies the variable to each Terraform job. Confirmation and live email checks remain in step 6. *Files:* `terraform/variables.tf`, `terraform/sns.tf`, `.github/workflows/06-online_store_product_catalog_api.yaml`. *New:* SNS email subscriptions; *Seen earlier:* Terraform and GitHub Actions variables.

  **Source and plan check passed, 2026-11-17:** I confirmed adding the `PRODUCT_CHANGES_EMAIL` repository variable. My supplied plan shows `aws_sns_topic_subscription.product_changes_email` with the supplied address, `protocol = email` and `endpoint_auto_confirms = false` in `eu-west-1`. Its topic ARN is computed until 4a's topic is created; local source connects it to that topic. The total is 3 to add, 8 to change and 0 to destroy: the SNS topic, policy and subscription, plus the eight previously seen Lambda package-hash updates whose cause remains unconfirmed. The required Terraform variable rejects an empty address. The workflow's plan, apply and destroy jobs each pass `${{ vars.PRODUCT_CHANGES_EMAIL }}` as `TF_VAR_product_changes_email`, following [GitHub's variable mapping](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-variables) and [Terraform's environment-variable convention](https://developer.hashicorp.com/terraform/language/values/variables#environment-variables). The actual address is not written into source or these notes. Terraform formatting, workflow YAML syntax and whitespace checks pass. Step 4b is checked. The supplied output does not establish whether the plan ran locally or in Actions; no updated workflow run, SNS deployment, subscription confirmation or live email delivery is separately confirmed. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

**Step 5 is split into 5a–5d.** Build, check and commit each part before moving on. Deploy the complete email branch in step 6.

I already have the bus and its logging rule deployed, and the SNS topic and email subscription written and plan-checked. These four parts prepare the connection between the bus and SNS: choose the events, prepare a place for failed deliveries, connect the destination, then format the message. Delivery settings and message formatting each get their own plan check and commit.

- [x] **5a. Match product changes.**

  A rule checks the fields of each event arriving on its bus. Its **event pattern** is the set of conditions the event must match. This part defines which events belong in the email branch; the destination is added in 5c.

  - Add a second rule on the catalog bus in `terraform/eventbridge.tf`.
  - Require `source = catalog.products`: the event comes from our product-change Pipe.
  - Require `detail-type = Product Changed`: it has the label set by that Pipe.
  - Require `detail.eventName` to be either `INSERT` (a product was created) or `MODIFY` (an existing product changed, including photo metadata). Exclude `REMOVE` events from this rule.
  - Keep the catch-all logging rule. Both rules can match the same event, so a change selected for email will still be logged.

  My `prod_001` event from 3d has `catalog.products`, `Product Changed` and `MODIFY`, so it is an example of an event this pattern should select.

  **Why:** select product creations and updates for the email branch.

  **Check:** my `terraform plan` shows the new rule on the catalog bus, with all three conditions in its event pattern. The existing logging rule stays in place. This checks the configuration; deployment and live email delivery remain in step 6. *File:* `terraform/eventbridge.tf`. *New:* event patterns. See [AWS's event-pattern explanation](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html).

  **Plan check passed, 2026-11-17:** my supplied plan shows `aws_cloudwatch_event_rule.product_changes` being created as `aws-hands-on-06-dev-product-changes` on `aws-hands-on-06-dev-catalog` in `eu-west-1`. Its pattern requires source `catalog.products`, detail-type `Product Changed` and a nested `detail.eventName` of `INSERT` or `MODIFY`. The existing logging rule and target are unchanged in source and have no changes listed in my plan. The total is 4 to add, 8 to change and 0 to destroy: this rule plus the pending SNS topic, policy and subscription, and the eight Lambda package-hash updates. I explained that I rebuilt the Lambda packages locally before these plans; this SNS work changes no Go source. Terraform formatting and whitespace checks pass. Step 5a is checked. The SNS target comes in 5c; no deployment is confirmed for this rule or the SNS resources. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

- [x] **5b. Keep failed deliveries to SNS.**

  A **dead-letter queue (DLQ)** stores events EventBridge could not deliver to the SNS topic. I prepare it before connecting the target so the email branch has somewhere to keep failed deliveries from the start.

  - Add the separate standard queue `aws-hands-on-06-dev-product-changes-dlq` in `terraform/sqs.tf`, with 14-day retention following the existing DLQs.
  - Add a resource policy on that queue allowing `events.amazonaws.com` to call `sqs:SendMessage`.
  - Restrict the policy to this queue's ARN and requests from 5a's rule ARN.

  These are two resources: the queue stores failed events, and the policy lets EventBridge put them there. In 5c I tell the SNS target to use this queue when delivery fails.

  **Why:** preserve failures at this particular connection. The Pipe DLQ covers **stream → bus**; this new DLQ covers **bus → SNS**. Keeping them separate helps me identify which connection failed.

  **Check:** my `terraform plan` shows the new standard queue and its policy. Review the source for the EventBridge service principal, send permission, queue ARN and condition matching 5a's rule ARN; some ARNs may be computed until apply. *File:* `terraform/sqs.tf`. *Seen in module 1:* SQS DLQs and resource policies. See [AWS's EventBridge DLQ guidance](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html).

  **Source and plan check passed, 2026-11-17:** my supplied plan shows `aws_sqs_queue.product_changes_dlq` being created as `aws-hands-on-06-dev-product-changes-dlq`, with `fifo_queue = false` and `message_retention_seconds = 1209600` (14 days), plus `aws_sqs_queue_policy.product_changes_dlq`. The policy is computed until the queue and rule ARNs exist; local source confirms `events.amazonaws.com`, `sqs:SendMessage`, this queue's ARN and an `ArnEquals` condition restricting `aws:SourceArn` to `aws_cloudwatch_event_rule.product_changes.arn`, following [AWS's target DLQ permissions example](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html#eb-dlq-perms). The total is 6 to add, 8 to change and 0 to destroy: the queue and policy plus the pending rule and three SNS resources, and the eight Lambda package-hash updates after my local rebuild. The photo and Pipe queue settings are unchanged. A comment beside the Pipe DLQ points to its send permission in `iam.tf`. Formatting was checked when written, and whitespace checks pass. Step 5b is checked. The target connection comes in 5c; no deployment is confirmed for this queue or policy. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

- [x] **5c. Connect the rule to SNS, with retries and a DLQ.**

  A **target** tells a rule where to send its matching events. This part connects the rule, SNS topic and delivery DLQ already prepared in 5a, 4a and 5b. It reuses the target and retry ideas seen earlier.

  - Add a target in `terraform/eventbridge.tf` connecting 5a's rule to the SNS topic from 4a.
  - Set the target's maximum retry count to 3 and maximum event age to 3600 seconds (one hour), following the course's error-handling sample. For retryable failures, EventBridge tries delivering to SNS again until either limit is reached.
  - Connect 5b's DLQ to the target. Events that reach the delivery limits go there; some errors, such as missing permissions, can go there immediately without retries.
  - Make the target wait for the SNS publish policy and DLQ send policy, so both permissions are ready before the connection is created.

  The target initially uses the full event JSON. Step 5d adds the readable message before deployment in step 6.

  **Why:** prepare delivery to SNS, including retries and somewhere to keep events that could not reach the topic.

  **Check:** my `terraform plan` shows a target on 5a's rule with the SNS topic ARN, retry limits and 5b's DLQ ARN. Review the source for the permission dependencies. Message formatting comes in 5d; deployment and actual email checks remain in step 6. *File:* `terraform/eventbridge.tf`. *Seen earlier:* EventBridge targets, delivery retries and DLQs. See [AWS's retry behavior](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-retry-policy.html).

  **Source and plan check passed, 2026-11-18:** my supplied plan shows `aws_cloudwatch_event_target.product_changes` on `aws-hands-on-06-dev-catalog`, using rule `aws-hands-on-06-dev-product-changes` and target ID `product-changes-sns`. It includes `maximum_retry_attempts = 3`, `maximum_event_age_in_seconds = 3600` and a DLQ configuration. The SNS and DLQ ARNs are computed until those resources exist; local source confirms references to `aws_sns_topic.product_changes.arn` and `aws_sqs_queue.product_changes_dlq.arn`, with explicit dependencies on both permission policies. The retry values follow the course's [error-handling sample](../../aws-skill-builder/training/aws_developer/08-adding_asynchronous_processing/sample_code/02-event_driven_architecture/08-error_handling_and_dlq.py). The total is 7 to add, 8 to change and 0 to destroy: the target plus the six pending resources from 5b's plan, and the eight Lambda package-hash updates after my local rebuild. Formatting was checked when written, and whitespace checks pass. Step 5c is checked. The target uses the full event until 5d adds the input transformer; no SNS deployment or live email delivery is confirmed. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

- [x] **5d. Format the email message.**

  An **input transformer** takes selected values from the event JSON and puts them into a message template before EventBridge sends it to the target. This is the new idea for this part; EventBridge does the formatting without a new Go Lambda.

  - Add an input transformer to the target from 5c in `terraform/eventbridge.tf`.
  - Extract the product title from `$.detail.dynamodb.NewImage.title.S` and its ID from `$.detail.dynamodb.Keys.id.S`. These paths refer to fields in the event inspected in 3d; `S` holds a DynamoDB string value.
  - Insert those values into a template such as "Product Wireless Headphones (prod_001) was changed."
  - Keep 5c's destination, retry settings, DLQ and permission dependencies in place.

  After deployment, the flow will be: matching event → readable message → SNS topic → confirmed email subscription. The catch-all log branch will continue storing the full event.

  **Why:** make the email easy to read while keeping the full event available in CloudWatch Logs.

  **Check:** my `terraform plan` shows both extraction paths and the message template on the same target, alongside the delivery settings checked in 5c. I check the resulting email after deploying and confirming the subscription in step 6. *File:* `terraform/eventbridge.tf`. *New:* input transformers. See [AWS's input-transformer explanation](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-transform-target-input.html).

  **Source and plan check passed, 2026-11-18:** my supplied plan shows the SNS target's `input_transformer` mapping `title` to `$.detail.dynamodb.NewImage.title.S` and `id` to `$.detail.dynamodb.Keys.id.S`, with the JSON string template `"Product <title> (<id>) was changed."`. The HCL string escapes the outer quotes so EventBridge receives valid JSON while the placeholders remain literal. The paths were reviewed against my supplied 3d event. The plan preserves the bus, rule, target ID, three retries, 3600-second event-age limit and DLQ configuration from 5c; local source preserves the SNS destination and both permission dependencies. The total remains 7 to add, 8 to change and 0 to destroy because the transformer is configuration on the pending target. The eight Lambda package-hash updates follow my local rebuild. The catch-all target continues using the full event. Terraform formatting and whitespace checks pass. Step 5d and Part B's plan checks are complete. Deployment, subscription confirmation and the actual transformed email remain unconfirmed until step 6. The assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands.

##### Part C — Deploy and check

- [x] **6. Change a product and check the email.**

  - Run the **apply** workflow.
  - Confirm the SNS email subscription using AWS's email link.
  - Create a product with `POST`, then update it with `PUT`.
  - Check for an email and a catch-all log event for each change.
  - Upload a photo and check for another product-change notification.
  - Match the emails and log events using the new product's ID, since seed writes also generate events.

  **Check:** product creation, updates and photo changes produce email notifications, with corresponding events and details in the catch-all log. *New:* checking event-driven notifications.

  **Deployment and subscription confirmed, 2026-11-18:** I confirmed running the GitHub Actions apply workflow with all checks green. I received the SNS confirmation request for `aws-hands-on-06-dev-product-changes` and confirmed completing its subscription link. The workflow run and deployed commit were not separately supplied; the assistant has not inspected Actions. Cleanup remains explicitly deferred; the current stack is not confirmed destroyed.

  **Product-creation check passed, 2026-11-18:** my `POST` returned 201. I supplied the catalog log event at `2026-11-18T14:57:51Z`: `INSERT` for Wireless Mouse, ID `2bbe25ab-4fb9-4adf-8ded-a39699c7aebd`, version 1 and price 29.99, with the expected source and detail-type. I then supplied the email body: `"Product Wireless Mouse (2bbe25ab-4fb9-4adf-8ded-a39699c7aebd) was changed."`, matching the title and ID in the log. This confirms product creation reaches both the log and the email subscription with the intended message.

  **Checks while locating the first email:** I initially reported no email. Read-only AWS checks confirmed the deployed target's SNS ARN, input paths, retry limits and DLQ, one confirmed subscription with none pending, the expected publish policy, and zero visible or in-flight DLQ messages. CloudWatch metrics for 14:50–15:08 UTC show one EventBridge invocation, one SNS publication, one SNS delivery and zero SNS failures in the 14:57 minute; EventBridge failure/DLQ metrics returned no data points. SNS's [delivery metric](https://docs.aws.amazon.com/sns/latest/dg/sns-monitoring-using-cloudwatch.html) reported delivery, and my subsequently supplied email confirmed the message. No source changes or catalog-event Logs Insights queries were needed.

  **Product-update check passed, 2026-11-19:** I supplied the email for `Wireless Mouse Updated` and the matching catalog event at `2026-11-19T09:01:28Z`, both for product `2bbe25ab-4fb9-4adf-8ded-a39699c7aebd`. The event has source `catalog.products`, detail-type `Product Changed` and `detail.eventName = MODIFY`. `OldImage` has title `Wireless Mouse` and version 1. `NewImage` has title `Wireless Mouse Updated` and version 2, with `updated_at = 2026-11-19T09:01:26Z`. Price stays 29.99.

  **Photo-change check passed, 2026-11-19:** I uploaded `main.jpg` for the same product and received another email with the same title and ID. The catalog event at `2026-11-19T13:46:06Z` shows a `MODIFY` for that product. The `image_uploaded_at` value moved from `13:45:59Z` to `13:46:05Z`. The photo key stayed `products/2bbe25ab-4fb9-4adf-8ded-a39699c7aebd/main.jpg`, the size stayed 6155 bytes, and the product version stayed 2. This completes step 6's three live notification checks.

  *Proposed follow-up from course 12, to agree before implementation:* test step 5's pattern with EventBridge's `TestEventPattern` API, using sample events without deploying resources. A product-update event should match; an event with another source or detail-type should not. This checks the pattern itself, which handler unit tests do not exercise.

- [x] **7. Notes and clean-up.**

  - Add lesson 8, module 2 to the README: what I built and what tripped me up.
  - Extend `docs/notes/08-1-async.md` to cover both modules, in first person with examples from 06 in Go.
  - Run the **destroy** workflow.

  **Check:** the README and lesson notes describe what I built and checked. I confirm the destroy workflow succeeded before marking cleanup done.

  **Check passed, 2026-11-19.** The README describes the product-change flow and the lessons from the email checks. The asynchronous processing notes explain both modules and match the Go and Terraform implementation to the course examples. I confirmed the dev stack was destroyed. Lesson 8 is complete.

Not built, and why (decided 2026-10-04):

- **Publishing from the API with the course's `put_events`:** use database change records to avoid the gap between saving and publishing, as explained in Part A.
- **Three buses for orders, inventory and customers:** use one bus for 06's catalog area.
- **The course's order, inventory and customer patterns (tiers, amounts and states):** 06 has no orders or customers.
- **Change history in `AnalyticsEvents`:** the course's `analytics_processor` is a simple event-sourcing example. This listener is deferred under "After the course".
- **Lambda event handlers for email:** the rule sends directly to SNS.
- **The course's CloudWatch dashboard:** dashboards come in phase 6.

### Lesson 9 — Real-time data streaming

Build a product-view log after lesson 8:

- **Module 1 — Streaming concepts and Amazon Data Firehose:** send product views to S3 through Firehose.
- **Module 2 — Transforming and delivering:** filter test traffic, reject broken records and add product information.

Course reference: [Real-time Data Streaming](../../aws-skill-builder/training/aws_developer/09-real_time_data_streaming/).

**Proposed 2026-10-04. I agreed on the Module 1 scope on 2026-11-24 and on Module 2 steps 7 and 8 on 2026-12-01.**

I agreed to split step 9 into 9a and 9b on 2026-12-02 and step 10 into 10a–10c on 2026-12-03.

Use Firehose to collect and deliver events:

- Send each event to a delivery stream.
- Let Firehose collect events in a **buffer** and write batches to S3.
- Add an optional transformation Lambda in module 2.

Follow the course's guidance: use Firehose for collection and delivery; consider Kinesis Data Streams for multiple consumers, replay or custom processing of individual events. Firehose manages delivery without a consumer application to run. Buffering makes this **near real time**, trading delivery delay against cost.

**Build a product-view log:** after a successful `GET /products/{id}`, send a `product_view` event. Store views as GZIP-compressed JSON lines in S3, grouped by hour. Module 2 adds a Lambda that drops test views, rejects broken records and adds the product's title and category.

**Cost:** Direct PUT ingestion is billed by data volume, rounded to 5 KB increments per record; see [Firehose pricing](https://aws.amazon.com/firehose/pricing/). The required VPC interface endpoint has hourly charges per availability zone and data-processing charges; see [PrivateLink pricing](https://aws.amazon.com/privatelink/pricing/). Destroy at the end of each session.

Choices for 06:

- **Keep product reads successful when analytics fails.** Log a WARN and return the product if sending a view fails. Limit the send to 500 ms to bound the extra response time, following lesson 6's optional-cache approach.
- **Use `request_id` for correlation.** The course uses `user_id` and `session_id`; 06 has no users until Cognito in phase 4.
- **Mark test traffic with a header.** End-to-end tests send `X-Traffic-Source: e2e`. Copy that marker onto the event so module 2 can filter it, covering the course's `test_`-user example.

#### Module 1 — Streaming concepts and Amazon Data Firehose

##### Part A — Terraform, and a test record from the terminal

- [x] **1. The activity bucket.**

  - Create `aws-hands-on-06-dev-activity-<account-id>`.
  - Keep activity data separate from lesson 6's photo bucket, so each can have its own rules.
  - Enable all four public-access blocks.
  - Set `force_destroy = true` so destroy can remove delivered files and the bucket.

  **Baseline, 2026-11-24.** I applied the existing dev stack again before starting the activity bucket, so I can review the bucket changes separately.

  **Check:** My `terraform plan` shows the activity bucket and its public access block. With the dev stack already in place, I expect 2 to add, 0 to change and 0 to destroy. Review any additional changes before applying. *Seen in lesson 6.*

  **Plan check passed, 2026-11-24.** My plan adds `aws_s3_bucket.activity` in `eu-west-1` with the expected name and `force_destroy = true`, plus `aws_s3_bucket_public_access_block.activity` with all four settings enabled. The Terraform diff adds only these two resources. The full plan shows 3 to add, 9 to change and 1 to destroy. The eight Lambda package hash changes match the ones seen in Lesson 8. The API Gateway redeployment trigger hash also changed, so Terraform plans to replace the deployment snapshot and repoint the existing stage. The trigger uses API methods and integrations. The cause of this hash change is unconfirmed. The bucket was created before the live delivery check in step 3.

- [x] **2a. Permissions and logging.**

  - Add a delivery role Firehose can assume and attach a policy in `terraform/iam.tf`. Scope S3 access to the activity bucket and its objects.
  - Create a CloudWatch log group for the product-view stream and a `DestinationDelivery` log stream in `terraform/firehose.tf`. Keep logs for seven days.
  - Give the role permission to write to that log stream.

  **Check:** My `terraform plan` shows the role, policy, attachment, log group and log stream. The activity bucket resources can also be pending. *Seen in lessons 6 and 8.*

  **Plan check passed, 2026-11-24.** My plan shows the delivery role, policy and attachment, plus the seven-day CloudWatch log group and its `DestinationDelivery` stream. The trust policy allows `firehose.amazonaws.com` with my AWS account ID as the external ID. The IAM policy body is known after apply. The Terraform source scopes S3 access to the activity bucket and its objects and `logs:PutLogEvents` to the delivery log stream. The full plan shows 8 to add, 1 to change and 1 to destroy. That includes the five 2a resources, the two pending bucket resources, and the same API Gateway deployment replacement and stage update seen in Step 1. This plan shows no Lambda updates. [AWS S3 delivery permissions](https://docs.aws.amazon.com/firehose/latest/dev/controlling-access.html#using-iam-s3) · [AWS Firehose error logs](https://docs.aws.amazon.com/firehose/latest/dev/monitoring-with-cloudwatch-logs.html)

- [x] **2b. The delivery stream.**

  - Add the stream `aws-hands-on-06-dev-product-views` in `terraform/firehose.tf` and use the delivery role from 2a.
  - Use **Direct PUT**, accepting records directly from the app, as in the course.
  - Set an `extended_s3` destination using the activity bucket and prefix `product-views/`. This destination also supports module 2's Lambda.
  - Set the buffer hints to **1 MB or 60 seconds**, whichever comes first, for the small test batches.
  - Enable GZIP compression.
  - Enable delivery-error logging with the CloudWatch log group and log stream from 2a.
  - Encrypt buffered data with an AWS-owned key.

  Firehose adds `YYYY/MM/DD/HH/` after the prefix. The buffer settings aim for delivery after about a minute at low volume; they are hints rather than a strict delivery deadline.

  **Check:** My `terraform plan` shows the stream connected to the activity bucket, delivery role and logs from the earlier steps. After I apply, `aws firehose describe-delivery-stream --delivery-stream-name aws-hands-on-06-dev-product-views` reports `ACTIVE`. *New:* Firehose.

  **Plan check passed, 2026-11-24.** My plan shows `aws_kinesis_firehose_delivery_stream.product_views` in `eu-west-1` with `extended_s3`, the `product-views/` prefix, 1 MB and 60-second buffering hints, GZIP, delivery error logging and an AWS-owned encryption key. The bucket and role ARNs are known after apply. The Terraform source references the activity bucket and Firehose delivery role and waits for the role policy attachment. The full plan shows 9 to add, 9 to change and 1 to destroy. It includes the eight pending Lesson 9 resources, the API Gateway deployment replacement and stage update seen in earlier plans, and the same eight Lambda package hash changes from Step 1.

  **Live check passed, 2026-11-27.** My `aws firehose describe-delivery-stream` command returned `ACTIVE` for `aws-hands-on-06-dev-product-views` in `eu-west-1`.

- [x] **3. Send records from the terminal.**

  - Run `aws firehose put-record` three times, following the course demo.
  - End each record's JSON with a newline, so delivered records appear on separate lines.
  - Add `--cli-binary-format raw-in-base64-out` when passing raw data; AWS CLI v2 otherwise expects base64-encoded record data.
  - After the buffer is delivered, find the file with `aws s3 ls --recursive`.
  - Read it with `aws s3 cp <file> - | gunzip`.

  **Check:** after about a minute, the file under `product-views/<year>/<month>/<day>/<hour>/` contains the three records, one per line. *New:* Firehose CLI record encoding.

  **Delivery check passed, 2026-11-27.** My three `put-record` calls each returned a record ID. I found a GZIP file under `product-views/2026/11/27/13/` in the activity bucket. Reading it with `aws s3 cp` and `gunzip` returned `prod_001`, `prod_002` and `prod_003` as three separate JSON lines.

##### Part B — The API sends views

- [ ] **4a. Define the view.**

  - Create `internal/activity` with a `View` type. Use `event_time`, `event_type`, `product_id`, `request_id` and `test` as its JSON fields. The product-read handler will set `event_type` to `product_view`.
  - Define `Sender` with one method, `Send(ctx, view)`, that returns an error.

  **Check:** I review `golang/internal/activity/activity.go` for the five JSON fields and one sender method. *Seen in lesson 4:* small interfaces.

  **Implementation committed, 2026-11-27.** `acc01bc` adds the [view type and sender interface](../golang/internal/activity/activity.go). My review is still open.

- [x] **4b. Add the Firehose SDK.**

  - Add the Firehose SDK package with `go get` from `golang/`.
  - Record the command in `docs/go-setup.md`.

  **Check:** `go list -m github.com/aws/aws-sdk-go-v2/service/firehose` shows the installed module and version. *Seen earlier:* adding AWS SDK packages.

  **Dependency check passed, 2026-11-27.** `go list -m` reports Firehose `v1.46.0`. This release matches the existing core SDK, `v1.43.0`. Only the Firehose requirement and checksums were added. I recorded the command in [go-setup.md](./go-setup.md).

- [x] **4c. Build the Firehose sender.**

  - Implement the Firehose sender using `PutRecord`, with a newline after the JSON.

  The Go SDK handles base64 encoding, so pass the JSON bytes directly.

  **Check:** from `golang/`, `go build ./...` runs clean. *New:* the Firehose SDK.

  **Build check passed, 2026-11-27.** `go build ./...` succeeded from `golang/`. `FirehoseSender` implements `Sender` and uses `PutRecord` to send one JSON record ending with a newline. `go mod tidy` marked Firehose as a direct dependency.

- [x] **5. Send a view for a successful product read.**

  - Send one view for a successful `GET /products/{id}` returning 200; send none for failed reads.
  - Set `test: true` when the request has `X-Traffic-Source: e2e`.
  - Give the send a **500 ms** deadline.
  - On a send failure, log a WARN and still return the product with 200.
  - Keep sending disabled when `ACTIVITY_STREAM` is empty, as with an empty cache address in lesson 6.
  - Document the WARN fields in `docs/logs-insights.md`.

  *Recap from lesson 4:* inject the sender through its interface, as with the repository. Tests use a plain struct that records views or returns an error.

  **Check:** unit tests cover one view with the correct product ID for a 200, no view for a 404, a 200 despite sender failure, and `test: true` for the header. *New:* optional analytics sends.

  **Unit check passed, 2026-11-28.** `go test -tags unit ./...` passed from `golang/`. The tests also verify that the send deadline respects the earlier request deadline. I documented the warning and a query to try in [logs-insights.md](./logs-insights.md). Step 6a connects the sender in Go, and 6f checks live delivery.

**Step 6 is split into 6a–6f.** Review, check and commit each code change before moving on. Deploy the combined changes in 6f.

- [x] **6a. Create the sender at Go startup.**

  - In `golang/cmd/get_product/main.go`, read `ACTIVITY_STREAM`. When it is set, create one Firehose client and sender at startup and give the sender to the handler. An empty value leaves sending disabled.

  **Check:** `go build ./...` passes from `golang/`. Review that an empty `ACTIVITY_STREAM` leaves the handler's sender unset. *Seen earlier:* creating a client once at Lambda startup.

  **Check passed, 2026-11-30.** `go build ./...` passed. I confirmed that `if activityStream != ""` skips sender setup when `ACTIVITY_STREAM` is empty, leaving `handler.ActivitySender` unset.

- [x] **6b. Give `get_product` the stream name.**

  - In `terraform/lambda.tf`, set `ACTIVITY_STREAM` to the delivery stream name for `get_product` only.

  **Check:** My Terraform plan or the deployed Lambda configuration shows `ACTIVITY_STREAM = "aws-hands-on-06-dev-product-views"` for `get_product` only. *Seen earlier:* Lambda environment variables.

  **Written, 2026-11-30.** `lambda.tf` adds the stream name for `get_product` only. `terraform fmt -check lambda.tf` passed.

  **Plan reviewed, 2026-11-30.** My saved plan shows 125 to add, 0 to change and 0 to destroy. The Firehose stream has the expected name, and the saved configuration limits `ACTIVITY_STREAM` to `get_product`. The planned `environment.variables` maps are unknown for all eight Lambdas.

  **Live configuration check passed, 2026-11-30.** I confirmed applying 6b. A read-only `aws lambda get-function-configuration` check in `eu-west-1` found `ACTIVITY_STREAM = "aws-hands-on-06-dev-product-views"` on `get_product`, with state `Active` and last update `Successful`. The other seven Lambdas had no `ACTIVITY_STREAM` value. End-to-end delivery is checked in 6f.

- [x] **6c. Give `get_product` permission to send views.**

  - In `terraform/iam.tf`, grant `firehose:PutRecord` on that delivery stream only.
  - Review `lambda:SourceFunctionArn` as a way to limit this grant to `get_product`, since `query_products` and `options` share its role. [AWS Lambda policy condition](https://docs.aws.amazon.com/lambda/latest/dg/permissions-source-function-arn.html)

  **Check:** My Terraform plan shows the new policy and its attachment. The policy grants `firehose:PutRecord` for the product-views stream with `get_product` as the caller. *New:* limiting a permission by the calling Lambda.

  **Plan check passed, 2026-12-01.** My plan adds `product_views_write` and an attachment to `aws-hands-on-06-dev-lambda-role`. The policy allows `firehose:PutRecord` on the product-views stream and uses `ArnEquals` with the `get_product` ARN for `lambda:SourceFunctionArn`. `terraform fmt -check iam.tf` passed.

- [x] **6d. Add the private Firehose endpoint.**

  - In `terraform/vpc.tf`, add a Firehose interface endpoint in both private subnets.
  - Reuse the endpoint security group and enable private DNS, following lesson 7's Parameter Store endpoint.

  **Check:** My Terraform plan shows the Firehose endpoint with both private subnets, the existing endpoint security group and private DNS enabled. *Seen in lesson 7:* private AWS service endpoints.

  **Plan check passed, 2026-12-01.** My plan adds `aws_vpc_endpoint.firehose` for `com.amazonaws.eu-west-1.kinesis-firehose` with type `Interface`, two subnet IDs, one security group ID and `private_dns_enabled = true`. In `vpc.tf`, the endpoint uses both private subnets and the same endpoint security group as Parameter Store. `terraform fmt -check vpc.tf` passed.

  **Combined plan for 6c and 6d.** The full plan shows 4 to add, 9 to change and 1 to destroy. This includes the policy, its attachment and the endpoint, plus an API Gateway deployment snapshot replacement, an in-place stage update and eight in-place Lambda ZIP hash updates. The trigger and ZIP hash changes have appeared before. Their cause in this run is unconfirmed. Apply and live delivery are checked in 6f.

- [x] **6e. Mark end-to-end requests.**

  - In `golang/e2e/e2e_test.go`, add `X-Traffic-Source: e2e` to requests sent to the product API, including GETs made by retry and photo polling helpers.

  **Check:** The end-to-end test code compiles and every request to the product API carries the header. Check actual delivery in 6f. *Seen in step 5:* the header marks a view as test traffic.

  **Check passed, 2026-12-01.** `go test -tags e2e -run '^$' ./e2e` compiled the tests with Go 1.26.5 without running them. I checked that all product API calls, including retries and photo polling, go through `sendAPIRequest` and get `X-Traffic-Source: e2e`. The direct S3 transfers use their existing calls.

- [x] **6f. Deploy and verify views in S3.**

  - Review the combined plan and run the **apply** workflow. Check that the workflow's end-to-end tests pass.
  - Use the deployed API URL to call `GET /products/prod_001` three times without the test header.
  - Inspect the delivered records and correlate their `request_id`s with Lambda logs, using [logs-insights.md](./logs-insights.md).

  Firehose can batch manual and end-to-end views into the same files. Use the request IDs to find the three manual views.

  **Check:** I confirm that S3 contains the three manual views with matching request IDs and `test: false`, and that end-to-end views arrive with `test: true`. Allow about a minute for buffering. Module 2 will filter out the test views. *New:* verifying API-generated views in S3.

  **Deployment and API checks passed, 2026-12-01.** I supplied the green end-to-end output from the apply workflow. `TestProductAPI` and `TestProductPhotoFlow` passed against `https://n46ed05m99.execute-api.eu-west-1.amazonaws.com/dev`. The deployed commit was not supplied.

  **Manual delivery check passed, 2026-12-01.** I supplied three `product_view` records for `prod_001`, all with `test: false`, from the GZIP file delivered at `10:03:18Z`. The events are from `10:02:17Z` to `10:02:18Z`. A read-only `aws logs filter-log-events` call matched all three request IDs in `/aws/lambda/aws-hands-on-06-dev-get_product`.

  **Initial test delivery, 2026-12-01.** At the time of the first S3 check, the only file contained the three manual views. CloudWatch showed five `product view send failed` warnings from `09:48:06Z` to `09:48:17Z`, all with `context deadline exceeded` and no Firehose HTTP response. The API still returned the products. The reason for the send timeouts is unconfirmed.

  **Test delivery check passed, 2026-12-01.** I supplied a second GZIP file with three `product_view` events from `11:36:02Z` to `11:36:04Z`, all marked `test: true`. One was for `prod_001`, and two were for the same product created by the test. A read-only `aws logs filter-log-events` call matched all three request IDs in the `get_product` Lambda logs. This completes the live delivery check in 6f.

#### Module 2 — Data transformation and delivery

Add a Lambda that transforms each batch before Firehose delivers it to S3. Return every record with its original `recordId` and one result:

| Result | What Firehose does |
|---|---|
| `Ok` | Deliver the transformed record. |
| `Dropped` | Leave the record out on purpose; count it as successfully processed. |
| `ProcessingFailed` | Send the failed record to the S3 error prefix. |

Keep record IDs unchanged; missing or mismatched IDs cause transformation failures. See the [Firehose response contract](https://docs.aws.amazon.com/firehose/latest/dev/data-transformation-status-model.html).

Returning `ProcessingFailed` rejects that record without retrying it. If the Lambda invocation fails or times out, Firehose retries it **three times by default**. See [transformation failure handling](https://docs.aws.amazon.com/firehose/latest/dev/data-transformation-failure-handling.html).

##### Part C — The transform Lambda, on my machine only

- [x] **7. The transform handler.**

  - Add `cmd/transform_views`.
  - Accept `events.KinesisFirehoseEvent` and return `events.KinesisFirehoseResponse`; `aws-lambda-go` already provides both types.
  - Return every record with its original `recordId`.
  - Return valid JSON as `Ok`, keeping a newline after each record for the S3 JSON-lines files.
  - Return invalid JSON as `ProcessingFailed`, keeping its original bytes so one bad record fails alone.

  In Go, `Data` is a `[]byte`. JSON decoding handles Firehose's base64 input, and JSON encoding handles the response; the course's manual base64 steps are unnecessary here.

  **Check:** unit tests cover a good record returning `Ok` with the same ID, invalid JSON returning `ProcessingFailed` with unchanged bytes, and a mixed batch returning every ID. *New:* Firehose transformation.

  **Check passed, 2026-12-01.** `go test -tags unit -v ./cmd/transform_views` passed all three tests. The handler keeps the Firehose record IDs, compacts valid JSON onto one line with a trailing newline and returns the original bytes for invalid JSON. A bad record leaves the rest of the batch free to succeed.

- [x] **8. Drop test traffic and reject incomplete records.**

  - Return `Dropped` for `test: true`.
  - For other records, return `ProcessingFailed` if `event_type`, `product_id` or the event time is missing.
  - Keep complete, non-test records as `Ok`.

  This is the course's test-traffic filter, using 06's header marker instead of its `test_` users.

  **Check:** unit tests cover test traffic, each missing field and a complete record. *New:* `Dropped`.

  **Check passed, 2026-12-01.** `go test -tags unit ./...` passed. The handler reads each record into the existing `activity.View` type. The tests confirm that a marked test view is dropped before checking for missing fields, that each missing field produces `ProcessingFailed`, and that complete views still return `Ok` with a trailing newline.

- [x] **9a. Look up the product and add its details.**

  - Look up the product through the repository for each view that passes Step 8. Use the in-memory repository in tests.
  - Fill `product_name` from the product's title and add its `category`.
  - If the product no longer exists, keep the view as `Ok` without the extra fields.
  - If the lookup fails, return an error for the whole invocation so Firehose can retry the batch.

  Add these fields here so producers only send the view. Future producers can share the same transformation.

  **Check:** unit tests cover the added fields, a missing product staying `Ok`, and a repository failure returning an invocation error. *New:* enriching a view from the repository.

  **Check passed, 2026-12-02.** `go test -tags unit ./...` passed. The in-memory repository tests show that a found product adds `product_name` and `category` and a missing product leaves the view `Ok`. A failing repository returns an invocation error without a partial batch. At Lambda startup I create the repository using `PRODUCTS_TABLE` for the table name.

- [x] **9b. Reuse lookup results within a batch.**

  - Look up each product ID **once per batch**. Reuse the result for every view of the same product, including when the product was missing.
  - Start with fresh lookup results for each batch.

  **Check:** unit tests show that two views of the same product both get its details with one repository call, and that repeated views of a missing product also make one call. *New:* reusing lookup results within a batch.

  **Check passed, 2026-12-03.** `go test -tags unit ./...` passed. The new test sends two views of an existing product and two of a missing product. Each ID is looked up once, both existing-product views get the details, and both missing-product views stay `Ok` without extra fields. A second batch on the same handler performs fresh lookups.

##### Part D — Terraform, deploy, and check

- [x] **10a. Give the transform Lambda its own role.**

  - Create an execution role that Lambda can assume. Give it permission to write logs and call `dynamodb:GetItem` on the existing products table.

  **Check:** Review my Terraform plan and confirm the role trusts Lambda, can write logs and can read individual items from the products table.

  **Plan check passed, 2026-12-08.** My Terraform plan shows four IAM additions in `eu-west-1`. The role trusts `lambda.amazonaws.com` and gets both the `AWSLambdaBasicExecutionRole` attachment for CloudWatch Logs and the custom policy attachment for `dynamodb:GetItem` on the dev products table. The full plan shows 5 to add, 8 to change and 0 to destroy, including an SNS email subscription and eight existing Lambda package hash updates. Apply is in step 11.

- [x] **10b. Define the transform Lambda.**

  - Package the compiled `transform_views` binary and define its Lambda function. Use the role from 10a and a **60-second timeout**.
  - Set `PRODUCTS_TABLE` to the existing products table name.

  **Check:** Run `./build.sh` from `golang/`, then review my Terraform plan. Confirm the new function uses the transform role, the products table name and the 60-second timeout.

  **Plan check passed, 2026-12-08.** My Terraform plan shows one new Lambda in `eu-west-1` using `transform_views.zip`, the `provided.al2023` runtime, the `bootstrap` handler, `PRODUCTS_TABLE = "aws-hands-on-06-dev-products"` and a 60-second timeout. The source references the role from 10a, whose ARN is known after apply. The full plan shows 6 to add, 8 to change and 0 to destroy.

- [x] **10c. Connect Firehose to the transform Lambda.**

  - Enable Lambda processing on the existing Firehose stream.
  - Use the default transformation buffer hints of **1 MB or 60 seconds**.
  - Give the stream's role permission to invoke this function.
  - Configure failed records to go under `errors/` in the activity bucket.

  The transformation buffer is separate from the S3 delivery buffer in module 1. Its size hint can be at most 3 MB; Lambda's synchronous request and response limits are 6 MB each. Terraform stores overrides for the transformation buffer hints, so I expect the plan to show the Lambda ARN as the only processor parameter. [Firehose transformation buffering](https://docs.aws.amazon.com/firehose/latest/dev/data-transformation.html) [Terraform processor parameters](https://github.com/hashicorp/terraform-provider-aws/blob/v6.66.0/website/docs/r/kinesis_firehose_delivery_stream.html.markdown#parameters-block)

  **Check:** Review my Terraform plan. Confirm the stream updates in place, enables the Lambda processor and sets the error prefix, and the delivery role can invoke the transform function and read its configuration. *New:* Firehose Lambda processing.

  **Plan check passed, 2026-12-08.** My Terraform plan updates the Firehose stream in place, enables its Lambda processor and sets `errors/!{firehose:error-output-type}/` as the error prefix. The delivery policy also updates in place. The Lambda ARN and the policy JSON are known after apply. In the source, the processor and both permissions (`lambda:InvokeFunction` and `lambda:GetFunctionConfiguration`) reference the same `transform_views:$LATEST` ARN. The full plan shows 6 to add, 10 to change and 0 to destroy.

- [x] **11. Deploy and check all three results.**

  - Run the **apply** workflow.
  - Make a manual `GET /products/{id}` and find its delivered view with `product_name` and `category`.
  - Run the end-to-end tests and confirm their views are excluded from normal delivery.
  - Use request IDs from these new requests, because module 1's older test views remain in S3.
  - Send a broken record with the CLI, as in step 3, and find it under `errors/`.
  - Inspect its error code and decode the base64 `rawData` to see the original record.
  - Open the stream's monitoring tab and check delivery success, data freshness and the transform Lambda's invocations.

  Allow for both transformation and delivery buffering; the wait can exceed one minute.

  **Check:** normal views arrive with product information, new test views are dropped, and the broken record appears under `errors/`. Normal delivery has no unexpected failures. *New:* checking Firehose transformation in AWS.

  **Normal view check passed, 2026-12-08.** My S3 download from `product-views/` contains a view for `prod_001` at 14:20:13 UTC with request ID `e7df089a-a49c-4df6-8eda-c3b6731a2509`. It has `test: false`, `product_name: Wireless Headphones` and `category: Electronics`. The download already contains readable JSON and carries a `.gz` suffix, so I can open it in a text editor.

  **Failed-record check passed, 2026-12-08.** I found two entries under `errors/processing-failed/` in S3. They arrived at 15:13:04 and 15:13:42 UTC. Both show `Lambda.ProcessingFailedStatus` after one attempt, name `transform_views:$LATEST` and have `rawData` that decodes to `step-11-broken-record`.

  **End-to-end tests passed, 2026-12-08.** The apply workflow's End-to-end tests step shows `TestProductAPI` and `TestProductPhotoFlow` passing against the deployed dev API. The e2e package took 14.736 seconds.

  **Test-view check passed, 2026-12-08.** The product-read logs from 14:15:50 to 14:16:00 UTC match the end-to-end sequence, including the expected 404 and reads of the two test products identified in EventBridge. Firehose received five records and ran the transform successfully. None of those five request IDs appear in the three version 2 objects under `product-views/`. All eight delivered views had `test: false`. I verified the filtering with read-only AWS checks.

  **Monitoring check passed, 2026-12-08.** The stream is `ACTIVE` on version 2 and uses `transform_views:$LATEST` with 1 MB and 60-second transformation hints. In the 14:00–15:22 UTC window, CloudWatch recorded four successful S3 writes, a highest data freshness value of 125 seconds and five transform invocations with zero invocation errors. The Firehose delivery log and the API's product-view send warnings had no entries in the checked window.

  *From course 12, to consider when agreeing this lesson:* add an end-to-end test that sends a broken record and polls `errors/` until it appears. Allow for buffering in the test's timeout.

- [x] **12. Notes and clean-up.**

  - Add lesson 9 to the README: what I built and what tripped me up.
  - Write `docs/notes/09-1-streaming.md`.
  - Run the **destroy** workflow when finished.

  **Write-up complete, 2026-12-08.** I recorded what I built and what tripped me up in the [README](../README.md) and added my [Lesson 9 streaming notes](./notes/09-1-streaming.md).

  **Cleanup confirmed, 2026-12-10.** I reported that I had already destroyed the Lesson 9 dev stack. This completes step 12. My step 4a code review remains open.

Not built, and why (proposed 2026-10-04):

- **Kinesis Data Streams:** this feature needs one destination, no replay and no second consumer, matching the course's guidance to use Firehose.
- **Managed Service for Apache Flink and Amazon MSK:** the course only compares them.
- **`PutRecordBatch`:** each API invocation sends one view. The course's batch call is for a producer holding many events at once.
- **Cart and purchase events, and CSV for Redshift:** 06 has no carts or orders.
- **Redshift and OpenSearch streams:** there is no analytics consumer for either; keep S3 as the course's delivery destination.
- **SNS fanout to several streams:** this feature uses one stream.
- **A customer-managed KMS key for the buffer and files:** KMS comes in phase 4; use an AWS-owned key for the Firehose buffer for now.
- **Views of product lists:** follow the course's `product_view`, which represents one product.

## Phase 3 — Expand your toolkit

The API in containers (ECS on Fargate) and on EC2 behind a load balancer, resiliency patterns, and integration tests with mocking.

### Lesson 10 — Containerized applications

Build a small Go recommendations service on ECS Fargate after lesson 9.

The course has one module, *Container Deployment*, covering two topics:

- When to choose containers instead of Lambda.
- How to build an image, store it in ECR and run it on ECS with Fargate.

Course reference: [Containerized Applications](../../aws-skill-builder/training/aws_developer/10-containerized_applications/).

**Agreed scope:**

- **2026-10-10:** build the full service, including CI. Use containers to learn the deployment process, even though this small feature would fit Lambda.
- **2026-10-11:** run one recommendations platform at a time, selected by `recommendations_platform`: `none`, `fargate` or `ec2`.
- Give each platform its own Terraform module. Build Fargate in this lesson, destroy it, then build EC2 in lesson 11. Choose the default after trying both.

**I agreed the three choices below on 2026-12-10. Review the proposed steps before starting the build.**

Work one small step at a time, reviewing each change and its check. Each step includes a **why**. Create the separate image registry in Part C; deploy the running service in Part F. Check the earlier service steps locally or with `terraform plan`.

#### The lesson in plain words

**Lambda and containers:**

- Lambda invokes a function for each event. Each invocation can run for up to 15 minutes; AWS manages the execution environment and may reuse it for later requests.
- A container packages a program and what it needs to run. Here, the program keeps running and listens for HTTP requests, like a Go web server on my machine.
- Consider containers for work lasting longer than 15 minutes, more control over the runtime and system libraries, or a service that needs to stay running, such as one holding a large model in memory.
- Keep short, event-driven work on Lambda when it fits. The recommendations service uses Fargate here to practise the container path.

**The pieces:**

| # | Piece | What it does here |
|---|---|---|
| 1 | **Dockerfile** | Gives Docker the instructions to build the image. |
| 2 | **Image** | Packages the Go program and its runtime files for the laptop and AWS. |
| 3 | **ECR** | Stores the image in my AWS account so ECS can download it. |
| 4 | **Task definition** | Defines the image, CPU, memory, port, environment variables, logs and IAM roles. An update registers a new revision (`:1`, `:2`, …). |
| 5 | **Task** | Runs a copy of that definition, with its own private IP address. |
| 6 | **Cluster** | Groups ECS services and tasks. Creating the cluster alone starts no tasks. |
| 7 | **Service** | Maintains the desired task count, here two, and replaces failed tasks. |
| 8 | **Fargate** | Supplies the compute for each task: here 0.25 vCPU and 512 MB. AWS manages the servers. |
| 9 | **Application Load Balancer (ALB)** | Provides a stable DNS name, checks `/health` and routes requests to the tasks. Task IPs can change without changing the client URL. |

**The two IAM roles:**

| Role | Who uses it | Permissions for this service |
|---|---|---|
| **Execution role** | ECS, to run the container. | Pull the image from ECR and send container logs to CloudWatch. |
| **Task role** | The Go program inside the container. | Read products from DynamoDB, like a Lambda execution role. |

Missing execution-role permissions can prevent startup or logging. Missing task-role permissions let the container start but make its DynamoDB calls fail. See AWS's [execution role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html) and [task role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html) explanations.

**The network:**

- Put the ALB in two **public subnets**, accepting requests on port 80.
- Run the tasks across two **private subnets**, without public IP addresses.
- Allow requests to task port 8000 only from the ALB's security group.
- Use a **NAT gateway** for outbound access to ECR and CloudWatch. It allows outgoing connections and their replies, without accepting new connections from the internet.
- Keep DynamoDB traffic on lesson 6's gateway endpoint.

```text
Request: curl → ALB (public, port 80) → task (private, port 8000) → DynamoDB
Deploy:  Go code → docker build → push image to ECR → terraform apply → new tasks → health checks pass → old tasks stop
```

During deployment, the new tasks download their image through the NAT gateway.

#### What 06 builds

**The service:**

- Add `GET /recommendations/{id}` in Go, returning up to three other products from the same category. For the seed data, `prod_001` gets `prod_002`.
- Run two copies on Fargate across two availability zones, behind the ALB.
- Keep the product API on Lambda, following the course's design of moving the recommendation engine to containers.

**The platform switch:**

| `recommendations_platform` | What the stack builds |
|---|---|
| `none` (default) | No recommendations service, ALB or NAT gateway. |
| `fargate` | The Fargate module, plus the shared ALB and NAT gateway. |
| `ec2` | Lesson 11's EC2 module, plus the shared ALB and NAT gateway. |

- Keep each platform in a **Terraform module**: a folder of `.tf` files with inputs and outputs, similar to a Go function.
- Set the Fargate module's `count` to `1` when selected and `0` otherwise.
- Keep the public subnets and internet gateway in the main stack; they have no hourly charge of their own.
- Switch through `none`, or destroy first, before changing platforms. The module being removed and its replacement both use an ALB listener on port 80.

```text
terraform/
  registry/                       kept between sessions: ECR, then lesson 11's binary bucket
  *.tf                            existing Lambdas, API, table, VPC and cache
  recommendations.tf              platform switch, NAT gateway and ALB
  modules/
    recommendations-fargate/      task security group, roles, cluster, task definition, target group, listener and service
    recommendations-ec2/          lesson 11's platform
```

**Cost:** use roughly **$0.10/hour as an initial estimate** for the ALB, one NAT gateway and two small tasks, before public IPv4, traffic and logs. Recheck current `eu-west-1` rates before deploying: [ALB pricing](https://aws.amazon.com/elasticloadbalancing/pricing/), [NAT and public IPv4 pricing](https://aws.amazon.com/vpc/pricing/), and [Fargate pricing](https://aws.amazon.com/fargate/pricing/).

- Destroy the main stack at the end of each session.
- With the switch at `none`, the recommendations tasks, ALB and NAT charges stop; other resources in the stack still have their own costs.
- Keep the registry between sessions. Stored images continue to incur [ECR storage charges](https://aws.amazon.com/ecr/pricing/), based on their total size.

#### Choices before building

1. **Where to keep ECR — agreed 2026-12-10.** Use `terraform/registry/` with separate state.

   - Create the repository and lifecycle policy manually in 9a and 9b. Check that GitHub Actions can apply, destroy and recreate the registry in 9c before I push any images. Keep it between sessions after that check.
   - Let CI push to the existing repository before deploying the service.
   - Keep images available for later sessions and phase 5's shared dev/prod image.
   - Alternative: include ECR in the main stack and add a targeted apply in CI to create it before pushing the image.

2. **How tasks reach ECR and CloudWatch — agreed 2026-12-10.** Use private subnets and one NAT gateway.

   - Give tasks no public IP addresses, following the course's network design.
   - Create the NAT only while a recommendations platform is selected.
   - Keep lessons 7 and 9's Parameter Store and Firehose interface endpoints; the Lambdas must still work with the switch at `none`.
   - Alternative: use public subnets and public task IPs, as in the course's `08-service_definition.json` (`assignPublicIp: ENABLED`). This avoids NAT charges but adds public IPv4 charges; the security group still limits incoming requests to the ALB.

3. **How to identify an image — agreed 2026-12-10.** Use unique, immutable tags.

   - Give each new image a new tag and configure ECR to reject overwriting tags.
   - Keep `local-<date-time>` for local builds. From 22e, give each image published by Actions two tags. Use a number such as `v1` for deployment and `git-<full-commit-sha>` to identify the source.
   - Pass that tag into the task definition so Terraform sees the change and ECS deploys a new revision.
   - Avoid `:latest`: pushing new contents under an unchanged tag alone gives Terraform no task-definition change to deploy, similar to lesson 3's stale Go binary problem.

#### Choices for 06 compared with the course

- **Use Docker.** It is already installed locally and available on GitHub's runners. Use `build`, `run`, `tag`, `push` and `login`, the same command names shown with Finch in the course.
- **Build the Go image in two stages.** Compile in the first stage, then copy the binary into a small `distroless/static` image with CA certificates for HTTPS. Use its non-root variant; it has no shell. Measure the final image size when built rather than treating 15 MB as guaranteed. See the [Distroless project](https://github.com/GoogleContainerTools/distroless).
- **Define the infrastructure in Terraform.** Record the load balancer settings explicitly, following the course's advice to check what the console wizard creates.
- **Set ALB draining to 30 seconds.** Give requests already in progress time to finish when removing a task, with a shorter delay than the default 300 seconds for this small API.
- **Keep `/health` focused on the program.** Return whether the server is running. A temporary DynamoDB problem should not trigger replacement of otherwise healthy tasks. Lesson 11's third choice explains the trade-off with the course's deeper health check.
- **Enable the ECS deployment circuit breaker with rollback.** Stop a deployment that cannot become healthy and roll back when a previous completed deployment exists. The first deployment has nothing to roll back to. See [ECS deployment failure handling](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html).

##### Before starting (I write and apply this myself)

**Step 0 — Extend the CI apply role for lessons 10 and 11.** I edit [`iam-apply.tf`](../../00-setup/github-oidc/terraform/iam-apply.tf), review and commit each change separately, then run one plan and apply after 0c.

- [ ] **0a. Add AWS service permissions for CI.**

  - Add these actions to `ManageTutorialResources`, following its existing service-wide permissions:

    | Actions | Used for |
    |---|---|
    | `ecr:*` | Lesson 10's image repository and image pushes |
    | `ecs:*` | Lesson 10's cluster, task definitions and service |
    | `elasticloadbalancing:*` | The ALB, listeners and target groups shared by lessons 10 and 11 |
    | `autoscaling:*` | Lesson 11's Auto Scaling group |

  - Update the comments for these services and remove the claim that the policy will only change once.

  **Check (mine)** — Review the diff for the four new actions in `ManageTutorialResources`.

  **Ready for my review.** The four actions are grouped below Firehose, with a comment explaining what each service does for the recommendations app.

- [ ] **0b. Add EC2 instance profile permissions.**

  - Add the instance-profile actions to `ManageTutorialIAM`: `iam:CreateInstanceProfile`, `iam:DeleteInstanceProfile`, `iam:GetInstanceProfile`, `iam:AddRoleToInstanceProfile`, `iam:RemoveRoleFromInstanceProfile`, `iam:TagInstanceProfile` and `iam:UntagInstanceProfile`.
  - Add `arn:aws:iam::${data.aws_caller_identity.current.account_id}:instance-profile/aws-hands-on-*` to that statement's resources, alongside the existing role and policy ARN patterns.

  An **instance profile** holds the IAM role passed to an EC2 instance. CI needs these actions to create or delete the profile, add or remove its role, and manage its tags. [Instance profiles](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_switch-role-ec2_instance-profiles.html)

  **Check (mine)** — Review the diff for all seven actions and the `aws-hands-on-*` instance profile ARN pattern in `ManageTutorialIAM`.

  **Ready for my review.** The seven actions are grouped under a comment explaining how an instance profile gives EC2 its role. The profile ARN is scoped to my AWS account and the tutorial name prefix.

- [ ] **0c. Allow creation of service-linked roles.**

  - Rename `CreateElastiCacheServiceRole` to `CreateServiceLinkedRoles`, keeping its `iam:CreateServiceLinkedRole` action.
  - Replace its single resource ARN with four service-linked role ARNs. Use the format `arn:aws:iam::<account-id>:role/aws-service-role/<service>/<role>`, deriving the account ID as the file already does:

    | Service | Role name |
    |---|---|
    | `elasticache.amazonaws.com` | `AWSServiceRoleForElastiCache` (keep the existing entry) |
    | `ecs.amazonaws.com` | `AWSServiceRoleForECS` |
    | `elasticloadbalancing.amazonaws.com` | `AWSServiceRoleForElasticLoadBalancing` |
    | `autoscaling.amazonaws.com` | `AWSServiceRoleForAutoScaling` |

  - Update the comments above the policy and the statement to describe the four service-linked roles.

  A **service-linked role** lets an AWS service manage resources on my behalf. AWS creates it when needed, but the caller needs permission to trigger that creation. These AWS-named roles fall outside the `aws-hands-on-*` pattern, so list their ARNs separately. *Recap from lesson 6:* the policy already does this for ElastiCache. See the service roles for [ECS](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/using-service-linked-roles.html), [load balancing](https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/elb-service-linked-roles.html) and [Auto Scaling](https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-service-linked-role.html).

  **Check (mine)** — Review the diff for `iam:CreateServiceLinkedRole` and the four specific role ARNs, including the existing ElastiCache role.

  **Ready for my review.** `CreateServiceLinkedRoles` lists the four exact role ARNs for ElastiCache, ECS, load balancing, and Auto Scaling.

**Plan and apply after 0c.** Run `export AWS_PROFILE=developer` and `aws login --profile developer`. Run `terraform plan` from `00-setup/github-oidc/terraform/` and confirm only `aws_iam_role_policy.apply_write` changes in place. Review the added actions and ARN patterns, then apply the setup change manually. *Seen in lesson 6.*

##### Part A — The Go service, on my machine

Keep these checks local: use the in-memory repository in unit tests and call `/health` without querying DynamoDB. Run unit tests from `golang/` with `go test -tags unit ./...`.

- [x] **1. The recommendation rule.**

  - Add `internal/recommend` with a plain function accepting a product and the products in its category.
  - Exclude the product itself.
  - Sort the remaining products by ID, then return up to three so the result is predictable.
  - Return an empty list when there are no other products in the category.

  **Why:** keep the recommendation rule separate from HTTP and DynamoDB so it can be tested with plain data.

  **Check:** unit tests cover `prod_001` getting `prod_002`, an empty result, exclusion of the original product, stable ordering and the three-product limit.

  **Check passed, 2026-12-10.** `go test -tags unit ./...` passed. With plain Go data, I checked that `prod_001` gets `prod_002`, a product alone returns an empty slice, and a shuffled list returns the first three other products in ID order.

  *Files:* `internal/recommend/recommend.go`, `internal/recommend/recommend_test.go`.

**Step 2 — The HTTP handler.** A container handles HTTP directly. I first built the routes and request ID handling in `internal/api` with Go's `ServeMux`. Steps 5c and 5d move the HTTP code to `internal/recommendationapi/` and switch the router to Chi.

- [x] **2a. Add the router and health check.**

  - Create a Go `http.ServeMux` and register `GET /health` so the load balancer can check that the server is running.
  - Return 200 with `{"status":"ok"}` without calling the repository.
  - Use `httptest` to send a request through the router and record the response. Label Arrange, Act, and Assert in the test.

  **Check** — A unit test confirms that `GET /health` returns 200 with the expected JSON. *New:* `net/http` routing and `httptest`.

  **Check passed, 2026-12-10.** `go test -tags unit ./...` passed. The test sends `GET /health` through the router and checks the status, JSON content type, and body.

- [x] **2b. Return product recommendations.**

  - Add `RecommendationHandler` in `internal/api` using the existing `ProductStore` interface.
  - Register `GET /recommendations/{id}` and read the ID with `r.PathValue("id")`. The Lambda handlers use `PathParameters` for the same purpose.
  - Look up the product and its category's products, then call step 1's recommendation function.
  - Return 404 in 06's error shape when the product is missing.

  *Recap from lesson 4:* inject the repository through its interface and use the in-memory repository in tests.

  **Check** — Unit tests cover a 200 response recommending `prod_002` for `prod_001` and a 404 for a missing product.

  **Check passed, 2026-12-10.** `go test -tags unit ./...` passed. With the in-memory repository, `GET /recommendations/prod_001` returned a JSON list containing `prod_002`, and `GET /recommendations/prod_999` returned 404 with `error.code = "not_found"`. The health route test also passed.

- [x] **2c. Add request IDs.**

  - Use `X-Amzn-Trace-Id` as the `request_id` behind the ALB. Generate an ID when the header is absent, as with local requests.
  - Use the ID in error responses so the request can be matched to its logs. [ALB trace header](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-request-tracing.html)

  **Check** — Unit tests cover request IDs with and without the trace header.

  **Check passed, 2026-12-10.** `go test -tags unit ./...` passed. A missing-product response includes the load balancer's trace header in `error.request_id` when supplied and a valid UUID when the header is absent.

- [x] **3. The program that listens.**

  - Add `cmd/recommendations/main.go`.
  - Read `PRODUCTS_TABLE` and `PORT`, defaulting the port to 8000.
  - Create the store with `repository.NewStore`, leaving the cache endpoint and configuration path empty.
  - Connect the handler and start an HTTP server on that port.
  - Make `golang/build.sh` skip `cmd/recommendations`, because it builds Lambda binaries.

  **Why:** Lambda calls the handler through its runtime. This program must open a port, accept requests and keep running itself.

  **Check:** from `golang/`, run `PRODUCTS_TABLE=none AWS_REGION=eu-west-1 go run ./cmd/recommendations`. In another terminal, `curl localhost:8000/health` returns `{"status":"ok"}` without accessing a real table.

  **Check passed, 2026-12-11.** I started the server locally with `PRODUCTS_TABLE=none` and no `PORT` override. `GET /health` on port 8000 returned HTTP 200 and `{"status":"ok"}`. The unit suite and `bash -n build.sh` also passed.

  *Files:* `cmd/recommendations/main.go`, `golang/build.sh`. *New:* a long-running HTTP server.

- [x] **4. Stop cleanly.**

  - Handle `SIGINT` from Ctrl+C and `SIGTERM` from ECS.
  - Log `shutting down` and call `http.Server.Shutdown` with a **20-second deadline**.
  - Stop accepting new requests and allow requests already running to finish within that deadline.
  - Wait for shutdown to finish before exiting the program.

  **Why:** ECS stops tasks during deployments and replacements. Its default stop timeout is **30 seconds**, so the program's 20-second shutdown leaves time to exit before a forced stop. See [ECS stop timeouts](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definition_parameters.html#container_definition_timeout).

  **Check:** run the built server and stop it with Ctrl+C; restart it and send `SIGTERM` to its process. Both produce the shutdown log and a clean exit.

  **Check passed, 2026-12-11.** I started the built server twice and confirmed `GET /health` returned 200 each time. Ctrl+C in a terminal and a direct `SIGTERM` both produced `shutting down` and exit code 0. The unit suite also passed.

  *File:* `cmd/recommendations/main.go`. *New:* signals, [`http.Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown).

**Step 5 — Log each request.** First share the request ID, then record the completed request. A function that wraps an HTTP handler is called **middleware**.

- [x] **5a. Share the request ID.**

  - Choose the ID from `X-Amzn-Trace-Id` or generate a UUID, as in 2c. Store it in the request context before routing.
  - Read that same ID when writing a recommendation error. The request logger will read it from the context in 5b.

  **Check** — Both a trace header and a generated UUID reach the router and match the ID in the 404 response.

  **Check passed, 2026-12-11.** `go test -tags unit ./...` passed. The two missing-product cases compare `error.request_id` with the ID available in the request context. One preserves the supplied header and the other verifies a UUID.

  *Files:* `cmd/recommendations/main.go`, `internal/api/recommendation_handler.go`, `internal/api/recommendation_handler_test.go`.

- [x] **5b. Log completed requests.**

  - Reuse `internal/logging` to write JSON to standard output.
  - Put the request logger between the request ID middleware and the router so it can read the shared ID.
  - Include `method`, `path`, `status`, `duration_ms` and `request_id` in that log line.
  - Update the fields table in `docs/logs-insights.md` for the service's planned log group, explaining what these fields mean on its request logs.

  **Why:** the Go server needs its own request logs. Each summary helps me match a response to the request that produced it.

  **Check:** each `curl` produces one request-summary JSON line with all five fields and the returned HTTP status.

  **Check passed, 2026-12-11.** I used `curl` against the local server with a mock DynamoDB response. `GET /health` returned 200 and logged one JSON line with all five fields. Each missing-product request returned 404 and logged the same ID as `error.request_id`, both with a supplied trace header and with a generated UUID. The unit suite passed.

  *Files:* `cmd/recommendations/main.go`, `docs/logs-insights.md`. *New:* middleware.

- [x] **5c. Separate the recommendations HTTP code.**

  - Put route registration, endpoint handlers, and middleware in separate files under `internal/recommendationapi/`. Have `cmd/recommendations/main.go` hand the repository to the router and start the server.
  - Move the HTTP tests with the routes and check that recommendation errors still use the same request ID as the log.

  **Check** — The unit suite passes with the same health and recommendation responses.

  **Check passed, 2026-12-11.** `go test -tags unit ./...` passed after moving the code. The tests exercise the new router and check that the 404 response and request log carry the same ID.

- [x] **5d. Use Chi for recommendations routes.**

  - Register the endpoint handlers and attach the request ID and logging middleware in `routes.go`, following my `chess.log` layout.
  - Read the product ID with `chi.URLParam` and use Chi's response writer wrapper to record the HTTP status.
  - Record the Chi dependency in [go-setup.md](./go-setup.md).

  **Check** — The unit suite passes and local HTTP requests still produce one log per completed request with the returned status and shared request ID.

  **Check passed, 2026-12-11.** `go test -tags unit ./...` passed with Chi v5.3.1. Local `curl` checks returned 200 for GET and HEAD on `/health` and 404 for a missing product using a mock DynamoDB response. Chi logged one line per request, and the 404 log matched the response ID.

##### Part B — The image, on my machine (free)

Run the commands below from `golang/`. These steps build and run the image locally; pushing it to ECR comes in Part C.

- [x] **6. Write the Dockerfile.**

  - Add `cmd/recommendations/Dockerfile` and use `golang/` as the **build context**, the folder Docker can copy files from.
  - Use two stages: one to compile the program, one to run it.
  - In the build stage, use `public.ecr.aws/docker/library/golang` with the same Go version as `go.mod`, currently `1.26.5`.
  - Copy `go.mod` and `go.sum`, then run `go mod download` before copying the source code.
  - Build `./cmd/recommendations` as a static Linux binary with `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`, matching the planned ECS architecture.
  - Copy only the binary into `gcr.io/distroless/static-debian13:nonroot`, a small runtime image with CA certificates and no shell.
  - Start the binary with the JSON form of `ENTRYPOINT`, such as `["/recommendations"]`, so it receives shutdown signals directly.
  - Add `golang/.dockerignore` to exclude `build/`, the Lambda output folder, from the build context.

  **Why:** the final image needs the program and runtime files; the compiler stays in the build stage. Copying dependency files first lets Docker reuse the download layer when only Go source changes. See [multi-stage builds](https://docs.docker.com/build/building/multi-stage/) and [build caching](https://docs.docker.com/build/cache/optimize/).

  Use ECR Public for the Go image, following the course and avoiding Docker Hub's [anonymous pull limits](https://docs.docker.com/docker-hub/usage/pulls/). Use the Distroless project's currently maintained [runtime image](https://github.com/GoogleContainerTools/distroless).

  **Check:** `docker build --platform linux/amd64 -f cmd/recommendations/Dockerfile -t recommendations:dev .` succeeds. Inspect its size with `docker images recommendations`; record the measured size rather than requiring exactly 15 MB.

  **Check passed, 2026-12-12.** I built `recommendations:dev` locally for Linux amd64. `docker images recommendations` showed 31.3 MB of disk usage and 9.33 MB of content size.

  *Files:* `cmd/recommendations/Dockerfile`, `golang/.dockerignore`. *New:* a Dockerfile, a multi-stage build.

- [x] **7. Run the container locally.**

  - Add `golang/docker-compose.yaml` with one `recommendations` service. Use step 6's Dockerfile and Linux amd64 image, set `PRODUCTS_TABLE=none` and `AWS_REGION=eu-west-1`, and map port 8000 on localhost to port 8000 in the container.
  - Run `docker compose up --build -d` from `golang/`. Call `curl -fsS http://127.0.0.1:8000/health`.
  - Run `docker compose stop`. Look for `shutting down` with `docker compose logs recommendations` and `Exited (0)` with `docker compose ps -a`. Then run `docker compose down` to remove the container and its network.
  - Make a temporary change to the Go source and run `docker compose --progress plain build`. Check that `RUN go mod download` is marked `CACHED`. Restore the temporary change and rebuild to leave the image in sync with the source.

  **Why:** this checks that the image starts, serves HTTP and stops cleanly before deployment. `/health` does not query DynamoDB, so the check needs no AWS credentials. HTTPS access to DynamoDB is checked after deployment.

  *Recap from Part A:* the program handles `SIGTERM` with a 20-second shutdown. Docker sends that signal when stopping. Compose's 30-second `stop_grace_period` gives the program time to finish.

  **Check:** `/health` returns `{"status":"ok"}`, stopping produces the shutdown log and a clean exit, and a source-only rebuild reuses the dependency layer.

  **Check passed, 2026-12-12.** I got HTTP 200 with `{"status":"ok"}` on port 8000. Compose logged `shutting down` and showed `Exited (0)`. After a temporary Go edit, Docker compiled the server again and marked `RUN go mod download` as `CACHED`. I restored the source and removed the check container and network.

  *File:* `golang/docker-compose.yaml`. *New:* Compose, port mapping.

- [ ] **8. Build the image in CI.**

  - Add step 6's Docker build command to the workflow's `test` job, which already runs from `golang/`.
  - Build the image on pushes that match 06's path filter, on any branch.
  - Keep this step as a build check. Add the ECR push in step 10c.

  **Why:** a broken Dockerfile should fail the test job before deployment. *Recap from the CI interlude:* the test job runs on matching pushes; deployment is a manual workflow action.

  **Check:** the test job is green and its log shows the image build succeeding.

  **CI image build passed, 2026-12-15.** `1594c87` adds `Build recommendations image` to the `test` job. My GitHub Actions log shows the Linux amd64 compile completed and Docker exported and tagged `recommendations:dev`. I still need to confirm the overall `test` job is green.

  *File:* `.github/workflows/06-online_store_product_catalog_api.yaml`. *Seen in the CI interlude.*

##### Part C — The image shelf (ECR), kept between sessions

Create the repository before pushing an image. Keep this separate Terraform setup between sessions, as proposed in choice 1. Before local Terraform or AWS commands, run `export AWS_PROFILE=developer` and `aws login --profile developer`.

- [ ] **9a. Create the ECR repository.**

  - Add `terraform/registry/` with its own Terraform configuration.
  - Use the existing state bucket with a separate key: `06-online_store_product_catalog_api/registry/terraform.tfstate`.
  - Enable `use_lockfile = true`, use `eu-west-1` and keep `profile` commented out, as in the main stack.
  - Create the private repository `aws-hands-on-06-recommendations`.
  - Enable basic scanning on push to check the image's OS packages for known vulnerabilities.
  - Set tags to **immutable**, so a new image cannot overwrite an existing tag.
  - Output the repository URL for tagging and pushing images.
  - Run `terraform init`, `terraform plan` and `terraform apply` manually from `terraform/registry/`.

  **Why:** the repository must exist before Docker can push an image. Separate state keeps it outside the main stack's destroy workflow, ready for the next session. *Recap from `00-setup/`:* each independent Terraform setup has its own state.

  **Check:** the plan shows one new ECR repository. After applying, `aws ecr describe-repositories --repository-names aws-hands-on-06-recommendations --region eu-west-1` lists it, and the Terraform output shows its URL.

  **ECR and URL checks passed, 2026-12-15.** My `describe-repositories` output lists `aws-hands-on-06-recommendations` in `eu-west-1` with `IMMUTABLE` tags and `scanOnPush: true`. My `terraform output -raw repository_url` value matches the ECR URI. The Terraform files passed `terraform fmt -check`. I still need to confirm that my plan showed one repository to add.

  *Files:* `terraform/registry/providers.tf`, `terraform/registry/ecr.tf`, `terraform/registry/outputs.tf`. *New:* ECR.

- [x] **9b. Add the lifecycle policy.**

  - Add `aws_ecr_lifecycle_policy` for this repository in `terraform/registry/ecr.tf`.
  - Use the course's two cleanup rules:

    | Priority | Images selected | Expiration rule |
    |---|---|---|
    | 1 | Untagged images | Expire images pushed more than one day ago. |
    | 2 | Tagged images matching `*` | Keep the ten newest images by push time; expire older ones. |

  - Set `tagPatternList = ["*"]` on the tagged rule; ECR requires a tag pattern or prefix for tagged-image rules.
  - Plan and apply this change from `terraform/registry/`.
  - Verify both rules in the ECR console and check that the new repository is empty.

  **Why:** stored images accumulate and incur storage charges. Keeping a count of tagged images preserves recent versions even after a long break; an age-only rule could remove the last good image.

  **Check:** the plan adds the lifecycle policy. After applying, both rules appear in ECR and the new repository has no images to expire. A lifecycle preview shows which existing images would expire. Eligible images are removed asynchronously, within 24 hours of meeting the criteria. [ECR lifecycle policies](https://docs.aws.amazon.com/AmazonECR/latest/userguide/LifecyclePolicies.html)

  **Check passed, 2026-12-16.** My Terraform plan showed one lifecycle policy addition with zero changes or destroys. The registry files in `c5eff7e` passed `terraform fmt -check`. After the final `registry-apply`, I confirmed both rules in ECR for `aws-hands-on-06-recommendations` in `eu-west-1`. The Images tab was empty, so there were no images to expire.

  *File:* `terraform/registry/ecr.tf`. *New:* lifecycle policies.

- [x] **9c. Test the registry workflow.**

  I write the workflow change with guidance and ask for a review of my diff.

  - Add three manual choices to the existing tutorial workflow: `registry-test`, `registry-apply` and `registry-destroy`. Run their Terraform commands from `terraform/registry/` so that they use the registry's state.
  - For `registry-test`, use the existing read-only OIDC role to run `terraform fmt -check`, `terraform init`, `terraform validate` and `terraform plan`.
  - For `registry-apply` and `registry-destroy`, use the existing apply role from `main`. I finish the step 0 IAM plan and apply first so that the role has ECR permissions.
  - After apply, check the repository and its lifecycle policy in ECR and print `repository_url`. After destroy, confirm ECR reports that the repository is gone.

  **Why:** give the registry its own manual controls within the tutorial workflow. The usual `apply` and `destroy` choices continue to use the main stack's state.

  **Check (mine):** before pushing any images in step 10, run `registry-test`, `registry-apply`, `registry-destroy`, then `registry-apply` again from GitHub Actions. Check that the runs pass, that destroy removes the empty repository and its policy, and that the final apply recreates both. Leave the recreated repository available for step 10.

  **Workflow check in progress, 2026-12-16.** My `registry-test` run passed. The first `registry-apply` run refreshed the existing repository and planned one lifecycle policy addition. AWS denied `ecr:PutLifecyclePolicy` for the apply role, so Terraform could not create the policy. The step 0 setup already includes `ecr:*` in Git.

  **Workflow check passed, 2026-12-16.** I reported a successful apply before trying `registry-destroy`. The first destroy job stopped during init because its command included the extra argument `can`. Commit `ec9b527` removed it, and I confirmed the destroy retry succeeded. I saw the repository disappear from ECR after destroy and reappear after the final apply. I confirmed the recreated lifecycle policy has both planned rules and left the repository available for step 10.

  *File:* `.github/workflows/06-online_store_product_catalog_api.yaml`. *Seen in the CI interlude:* manual Terraform jobs and OIDC roles.

**Step 10 — Build, tag and push an image.** Push once locally, then do the same thing through GitHub Actions while I’m still working on ECR.

- [x] **10a. Find the registry and log Docker in.**

  - Add `scripts/push-recommendations-image.sh`.
  - Read the account ID with `aws sts get-caller-identity` and use `eu-west-1` to form the registry address.
  - Log Docker in with `aws ecr get-login-password --region eu-west-1 | docker login --username AWS --password-stdin <registry-address>`.
  - Print the repository URL so I can check it against the ECR console.

  **Why:** Docker needs ECR registry credentials. The AWS CLI uses the current IAM identity to obtain a password valid for **12 hours**. Docker uses it with username `AWS`. [ECR authentication](https://docs.aws.amazon.com/AmazonECR/latest/userguide/registry_auth.html)

  **Check (mine)** — Run `./scripts/push-recommendations-image.sh` from the tutorial 06 directory after signing in to AWS. Confirm Docker prints `Login Succeeded` and the URL matches the recommendations repository.

  **Passed, 2026-12-16.** Docker printed `Login Succeeded` and the script printed the expected URL for `aws-hands-on-06-recommendations` in `eu-west-1`.

  *File:* `scripts/push-recommendations-image.sh`. *New:* ECR login.

- [x] **10b. Build, tag and push the first image locally.**

  - Extend the script from 10a with the image build and push.
  - Build the image using Part B's Dockerfile, `golang/` build context and `linux/amd64` platform.
  - Give each build a unique `local-<date-time>` tag and tag the image as `<repository-url>:<tag>`.
  - Push that image with `docker push` and print the tag for the later deployment step.

  **Why:** The repository URL in the image name tells Docker where to push. The unique tag identifies the build I will deploy.

  **Check:** run the script and confirm its printed tag appears in `aws ecr list-images --repository-name aws-hands-on-06-recommendations --region eu-west-1`. Repeat after a source change with a new tag: unchanged layers report `Layer already exists`, while changed layers are uploaded.

  **Passed, 2026-12-16.** I saw both tags in ECR, `local-20261216-180130-001580642` and `local-20261216-181604-598166539`. On the second push, Docker reported `Layer already exists` for unchanged layers and `35df3a16422b: Pushed` for the new layer.

  *File:* `scripts/push-recommendations-image.sh`. *New:* image tagging and pushing.

- [x] **10c. Build, tag and push the image from GitHub Actions.**

  - Add a manual `registry-push` choice in the tutorial workflow. Run the job from `main` using the existing apply role from step 0.
  - Use the same Dockerfile, `golang/` build context and `linux/amd64` target as for the local push. Tag the image with `git-${{ github.sha }}` so it identifies the source commit.
  - Check ECR for the commit tag. Reuse an existing image. For a missing tag, log in with [the ECR login action](https://github.com/aws-actions/amazon-ecr-login) and build and push the image. Report other lookup errors as failures.

  **Why:** I can compare the local login and push with how the workflow does the same job. Reusing an existing commit tag lets me rerun the workflow with immutable tags.

  **Check (mine)** — Run `registry-push` on `main` and confirm ECR contains the commit tag. Run it again for the same commit and confirm it reuses that image.

  **Passed, 2026-12-17.** I saw `git-2b7124730b1a0021f2988ca3ff9d5a910b51dddd` in ECR. On rerun, the lookup found the same tag and GitHub Actions skipped Docker login, build and push.

  *File:* `.github/workflows/06-online_store_product_catalog_api.yaml`. *Seen in step 9c:* manual jobs and OIDC roles.

##### Part D — The switch, and the network: a front door and a way out

*Recap from lesson 6:* the VPC has two private subnets using its **main route table**, no internet route and a DynamoDB gateway endpoint. See [the VPC notes](./notes/06-2-vpc.md).

Run these checks from `terraform/`. Deploy the main stack in Part F; plans here include earlier changes that have not been applied yet, so check what each step adds rather than expecting "No changes".

- [x] **11a.1. Attach the internet gateway and create two subnets.**

  - Attach an internet gateway to the existing VPC.
  - Add the two public subnets:

    | Availability zone | Subnet range |
    |---|---|
    | `eu-west-1a` | `10.0.101.0/24` |
    | `eu-west-1b` | `10.0.102.0/24` |

  - Keep these resources and the routing in 11a.2–11a.3 available for every platform setting. The subnets, route table and internet gateway have no hourly charge of their own.

  **Why:** the future internet-facing load balancer needs a subnet in each of two availability zones. At this stage both new subnets still use the main route table. [Planned network diagram](diagrams/34-public-and-private-networking.md)

  **Check (mine)** — In `terraform plan`, find the gateway attached to my VPC and match both new subnet ranges and zones to the table above.

  **Plan check passed, 2026-12-19.** My saved default plan includes the internet gateway and both public subnets with the ranges and zones above. The saved configuration attaches the gateway to the catalog VPC.

  *File:* `terraform/vpc.tf`. *New:* internet gateway. *Recap:* subnet addressing from Lesson 6.

- [x] **11a.2. Create the public route table and internet route.**

  - Create a separate route table in the VPC.
  - Add a default IPv4 route (`0.0.0.0/0`) pointing to the internet gateway from 11a.1.

  **Why:** the default route tells AWS where to send traffic when no more specific route matches. I’ll connect the new subnets to this table in 11a.3.

  **Check (mine)** — In `terraform plan`, find the new table and its route to the internet gateway. Confirm the main table still has no default route.

  **Plan check passed, 2026-12-19.** My default plan includes the public route table and its `0.0.0.0/0` route. The saved configuration points it to the internet gateway. The main table has no planned default route.

  *File:* `terraform/vpc.tf`. *New:* custom route table and default route.

- [x] **11a.3. Associate the two new subnets with the public route table.**

  - Add one `aws_route_table_association` per new subnet. Point both at the table from 11a.2.
  - Keep the existing private subnets on the main route table.

  **Why:** the new subnets become public when they use the table with the route to the internet gateway.

  **Check (mine)** — In `terraform plan`, confirm both associations use the new table and only the two new subnets. Compare the result with the planned network diagram.

  **Plan check passed, 2026-12-19.** I found both public subnet associations in the plan. The saved configuration links both to the public table and leaves the private subnets on the main table, matching diagram 34.

  *File:* `terraform/vpc.tf`. *New:* explicit route table associations.

- [x] **11b. Add the platform switch.**

  - Add `recommendations_platform`, defaulting to `none`.
  - Add validation allowing only `none`, `fargate` or `ec2`.
  - Add the local value `recommendations_on = var.recommendations_platform != "none"`.

  **Why:** this implements the agreed one-platform-at-a-time design. The default leaves recommendations off, while validation catches typos before they can select the wrong configuration.

  **Check:** `terraform plan -var='recommendations_platform=fargte'` fails with the validation message. A plain `terraform plan` uses `none`; adding the variable and local introduces no managed resources beyond the earlier steps.

  **Checks passed, 2026-12-19.** My saved configuration defaults to `none`. The plan omits the Elastic IP, NAT gateway and private default route. My `fargte` plan failed validation and listed the three allowed values.

  *Files:* `terraform/variables.tf`, `terraform/recommendations.tf`. *New:* variable validation.

**Checks for 11c.1–11c.3** — At each substep, compare `terraform plan` (default `none`) with `terraform plan -var='recommendations_platform=fargate'`. Use `count = local.recommendations_on ? 1 : 0` on each new resource. A count of 1 creates one instance and 0 leaves it out.

- [x] **11c.1. Allocate an Elastic IP when a platform is selected.**

  - Add an Elastic IP for the VPC using the conditional count above.

  **Why:** the public NAT gateway will use this public IPv4 address for outgoing internet connections. I only need it while recommendations are on.

  **Check (mine)** — Confirm the default plan omits the Elastic IP and the Fargate plan includes one.

  **Plan check passed, 2026-12-19.** My Fargate plan adds one `aws_eip.nat[0]` for the VPC. My default plan omits it.

  *File:* `terraform/recommendations.tf`. *New:* Elastic IP and conditional resources with `count`.

- [x] **11c.2. Create the public NAT gateway.**

  - Create one conditional NAT gateway in the public subnet in `eu-west-1a`. Assign the Elastic IP from 11c.1.

  **Why:** the NAT gateway lets private tasks initiate internet connections and receive replies. I’ll use one gateway to limit learning costs. Once both private subnets use it, their internet access depends on its availability zone. [NAT gateway availability](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateway-basics.html)

  **Check (mine)** — Confirm the default plan omits the gateway and address. In the Fargate plan, check that one public NAT gateway uses the planned address and public subnet in `eu-west-1a`.

  **Plan check passed, 2026-12-19.** Only my Fargate plan includes a public NAT gateway. The saved configuration connects it to the Elastic IP and the public subnet in `eu-west-1a`.

  *File:* `terraform/recommendations.tf`. *New:* public NAT gateway.

- [x] **11c.3. Route outbound traffic from the private subnets through NAT.**

  - Add a conditional `aws_route` to the main route table. Point `0.0.0.0/0` at the NAT gateway from 11c.2.
  - Keep the DynamoDB gateway endpoint route and the Parameter Store and Firehose interface endpoints so the Lambdas can reach these services even with `none`.

  **Why:** private tasks need outbound access to download images from ECR and send logs to CloudWatch. Both private subnets share the main table, so their Lambdas also gain outbound internet access while the platform is on. The more specific DynamoDB route still takes priority. [Route priority](https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html)

  **Check (mine)** — Confirm the default plan omits the Elastic IP, NAT gateway and NAT route. Confirm the Fargate plan includes all three alongside the earlier public network resources. Check that the existing endpoint routes and connections are preserved.

  **Plan check passed, 2026-12-19.** My Fargate plan adds exactly three resources compared with the default plan. They are the Elastic IP, NAT gateway and `0.0.0.0/0` route through NAT on the main table. Both plans show the same public networking and DynamoDB, Parameter Store and Firehose endpoints. See [diagram 34](diagrams/34-public-and-private-networking.md).

  *File:* `terraform/recommendations.tf`. *New:* outbound routing through NAT and route priority.

- [x] **12. Add the ALB security group.**

  - Create the group in the main stack with `count = local.recommendations_on ? 1 : 0`.
  - Allow incoming TCP traffic on port **80** from `0.0.0.0/0`.
  - Add the outbound rule to task port **8000** in step 13b, once the task security group exists in the Fargate module.

  **Why:** clients reach the ALB, which forwards requests to the private tasks. Keep the ALB group in the main stack so lesson 11's EC2 platform can use it too. *Recap from lesson 6:* security groups control which connections are allowed.

  **Check:** `terraform plan -var='recommendations_platform=fargate'` adds the ALB security group and its port-80 inbound rule. With the default `none`, both are omitted.

  **Plan check passed, 2026-12-19.** My default plan shows 140 additions and omits both resources. My Fargate plan shows 145 additions, including the three Step 11 NAT resources, the ALB security group and its inbound rule allowing TCP port 80 from `0.0.0.0/0`.

  *File:* `terraform/recommendations.tf`. *Seen in lesson 6.*

##### Part E — ECS on Fargate, in its own module, one piece at a time

Run the checks from `terraform/`:

- **Steps 13a–15:** `terraform plan -var='recommendations_platform=fargate'`.
- **Step 16a onwards:** `terraform plan -var='recommendations_platform=fargate' -var='recommendations_image_tag=test'`.

Use `test` only as a plan placeholder; deployment needs a tag pushed in Part C. Keep the earlier pending changes in the plan and apply the main stack in Part F, after all pieces are connected.

File names below are inside `terraform/modules/recommendations-fargate/` unless a full path is given.

- [x] **13a. Add the empty Fargate module.**

  - Create `terraform/modules/recommendations-fargate/` with `variables.tf` and an empty `outputs.tf`.
  - Declare inputs for the name prefix, VPC ID, private subnet IDs, table name and ARN, and ALB security group ID.
  - Declare `image_tag` and `alb_arn` with empty defaults. Connect them in steps 16a and 17b.1 respectively.
  - In `terraform/recommendations.tf`, add `module "recommendations_fargate"` with `source = "./modules/recommendations-fargate"`.
  - Set its `count` to `var.recommendations_platform == "fargate" ? 1 : 0`.
  - Pass the inputs already defined in the main stack. Pass the ALB ARN after creating the ALB in step 17b.1.

  **Why:** keep Fargate's resources together so the switch can create or remove the whole module. *Recap:* a module has inputs and outputs, similar to a Go function.

  **Check:** run `terraform init` to register the new module, then the plan command above. The empty module adds no managed resources; earlier pending changes remain visible. CI already runs `init` on each run.

  **Passed on 2026-12-22.** My saved Fargate plan included the empty module and matched Step 12 with 145 additions, 0 changes and 0 deletions.

  *Files:* `variables.tf`, `outputs.tf`, `terraform/recommendations.tf`. *New:* modules, `count` on a module.

- [x] **13b. Add the tasks' security group.**

  - Allow incoming TCP traffic on port **8000** only from the ALB's security group, supplied as an input.
  - Allow outbound IPv4 traffic from the tasks.
  - Add the ALB's outbound rule: TCP port **8000** to the tasks' security group.

  **Why:** only the ALB should send requests to the tasks. Referencing security groups keeps the rules valid when task IP addresses change. *Recap from lesson 6:* the cache group similarly allows connections only from the Lambda group.

  **Check:** the plan shows the task group, its inbound and outbound rules, and the ALB's rule to reach it on port 8000.

  **Passed on 2026-12-23.** My saved Fargate plan showed the task security group, both TCP 8000 rules and outbound IPv4 access.

  *File:* `security_groups.tf`. *Seen in lesson 6.*

- [x] **13c.1. Create the CloudWatch log group.**

  - Create `/ecs/aws-hands-on-06-dev-recommendations` with `aws_cloudwatch_log_group`.
  - Set `retention_in_days` explicitly to control how long CloudWatch keeps the logs.

  **Why:** I want one place to find logs from all the recommendations tasks. I’ll connect the container to this group when I configure the `awslogs` driver in the task definition.

  **Check:** run the Fargate plan and confirm it adds one log group with the expected name and retention period. I expect 150 additions, 0 changes and 0 deletions if nothing else changed.

  **Passed on 2026-12-23.** The same plan showed the recommendations log group with seven-day retention.

  *File:* `ecs.tf`.

- [x] **13c.2. Create the ECS execution role and attach its permissions.**

  - Create `aws-hands-on-06-dev-recommendations-execution`.
  - Set its trust policy to allow `ecs-tasks.amazonaws.com` to assume it.
  - Attach AWS’s `AmazonECSTaskExecutionRolePolicy` for ECR image pulls and CloudWatch log writes.

  **Why:** ECS uses the [execution role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html) to pull the container image and send logs to CloudWatch. My Go program will use a separate task role in step 14a to read DynamoDB.

  *Recap:* the trust policy says who can assume the role. The permissions policy says what they can do with it.

  **Check:** run the Fargate plan again. Confirm the role trusts `ecs-tasks.amazonaws.com` and the managed policy attaches to that role. These two resources bring the expected total to 152 additions, 0 changes and 0 deletions if nothing else changed.

  **Passed on 2026-12-23.** The execution role trusts `ecs-tasks.amazonaws.com` and has `AmazonECSTaskExecutionRolePolicy` attached.

  *File:* `iam.tf`. *New:* the execution role.

- [x] **14a. Add the task role.**

  - Create `aws-hands-on-06-dev-recommendations-task`, trusting `ecs-tasks.amazonaws.com`.
  - Allow `dynamodb:GetItem` on the products table ARN.
  - Allow `dynamodb:Query` on `<table-arn>/index/category-index`.

  **Why:** the Go program uses this role to find the requested product and others in its category. The SDK obtains temporary credentials automatically. These are the application's permissions, separate from ECS's image-pull and logging permissions. See the [task role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html).

  **Check:** the plan shows the task role with reads scoped to the table and its category index, without product-write permissions.

  **Passed on 2026-12-23.** My Fargate plan showed 155 additions, 0 changes and 0 deletions, including the task role, policy and attachment. The policy JSON was unknown until apply, so I checked `iam.tf` for `GetItem` on the table and `Query` on the category index only.

  *File:* `iam.tf`. *New:* the task role.

- [x] **14b. Draw Diagram 36 — ECS roles and permissions.**

  - Show how ECS uses the execution role for ECR and CloudWatch Logs and how the Go server uses the task role for DynamoDB.
  - Explain the shared trust policy and separate permissions. Link the diagram from the diagram index and Diagram 01.

  **Check:** I can trace each AWS operation to its role and policy in `iam.tf`.

  **Passed on 2026-12-23.** I reviewed [Diagram 36](./diagrams/36-ecs-roles-and-permissions.md), which connects each role to its permissions and AWS operations.

  *Files:* `docs/diagrams/36-ecs-roles-and-permissions.md`, `docs/diagrams/diagrams.md`, `docs/diagrams/01-architecture.md`.

- [ ] **15. Add the ECS cluster.**

  - Create the cluster `aws-hands-on-06-dev`.
  - Set Container Insights explicitly to disabled.

  **Why:** the cluster groups the service and tasks; creating it alone starts no tasks. ECS on Fargate has [no separate cluster charge](https://aws.amazon.com/ecs/pricing/). Keep the additional Container Insights monitoring for phase 6.

  **Check:** the plan adds the cluster with Container Insights disabled.

  **Awaiting my confirmation.** My saved Fargate plan from 2026-12-23 showed `aws_ecs_cluster.main` with Container Insights disabled, 156 additions, 0 changes and 0 deletions.

  *File:* `ecs.tf`. *New:* ECS cluster.

- [x] **16a. Require an image tag when I select Fargate.**

  - Add the string variable `recommendations_image_tag` in `terraform/variables.tf` with an empty default.
  - Check `recommendations_platform` in the validation rule. Reject an empty or whitespace-only tag when I select `fargate`.
  - Pass the tag to the module’s existing `image_tag` input in `terraform/recommendations.tf`.

  **Why:** I need to choose which image to run before starting a Fargate task. I can still plan the catalog on its own without choosing an image.

  **Check:** run these three plans from `terraform/`.

  - `terraform plan -var='recommendations_platform=fargate'` fails with the missing-tag message.
  - The Fargate command above with `recommendations_image_tag=test` passes validation. I expected 156 additions before adding the task definition. From 16c onwards I expect 157.
  - `terraform plan` defaults to `none`, accepts an empty tag and omits the Fargate module’s resources.

  **All three checks passed on 2026-12-25.** Fargate rejected the empty tag and accepted `test` with 157 additions. The default `none` plan succeeded without a tag, omitted the Fargate module and showed 140 additions. Both successful plans showed 0 changes and 0 deletions.

  *Files:* `terraform/variables.tf`, `terraform/recommendations.tf`. *New:* validation that reads another variable.

- [x] **16b. Look up the ECR repository and build the image URL.**

  - Read `aws-hands-on-06-recommendations` with an `aws_ecr_repository` data source inside the Fargate module.
  - Combine its `repository_url` with `var.image_tag` in a local value using the format `<repository_url>:<tag>`.

  **Why:** the registry has its own Terraform state. I can look up the repository without creating another one or hardcoding my account ID. The lookup checks the repository only. It doesn’t check whether a particular image tag exists.

  **Check:** run the tagged Fargate plan. Confirm Terraform reads the existing repository and plans no new ECR repository. I expected 156 additions before adding the task definition. From 16c onwards I expect 157. Check the URL expression in `ecs.tf`. I’ll see the full image URL in the task definition in 16c.

  **Passed on 2026-12-25.** The plan read the existing ECR repository, created no new repository in the plan and showed the image URL ending in `/aws-hands-on-06-recommendations:test`.

  *File:* `ecs.tf`. *New:* looking up a repository managed by a separate stack.

- [x] **16c. Define the Fargate task and its container.**

  - Create an `aws_ecs_task_definition` and use `jsonencode` for its container definitions.

    | Setting | Value |
    |---|---|
    | Launch type and network | Fargate with `awsvpc` networking |
    | CPU and memory | `256` CPU units (0.25 vCPU), `512` MiB |
    | Operating system and architecture | Linux, `X86_64`, matching Part B's `linux/amd64` image |
    | IAM roles | Step 13c.2's execution role and step 14a's task role |
    | Container | One essential container named `recommendations` |
    | Image | The ECR repository URL plus the supplied tag |
    | Container port | `8000` |
    | Environment | `PRODUCTS_TABLE` set to the table name, `PORT=8000` |

  **Why:** the [task definition](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definition_parameters.html) tells ECS how to start a copy of my Go server. Registering the definition alone starts no tasks.

  **Check:** run the tagged Fargate plan. Confirm it adds one task definition with the settings above and an image URL ending in `/aws-hands-on-06-recommendations:test`. Check the role references in `ecs.tf` if the ARNs are known only after apply. I expect 157 additions if nothing else changed.

  **Passed on 2026-12-25.** The plan showed one task definition matching the settings above, including the tagged image, TCP port 8000 and both environment variables. The ARNs were unknown until apply, so I checked both role references in `ecs.tf`.

  *File:* `ecs.tf`. *New:* task definitions and container definitions.

- [x] **16d. Send container logs to CloudWatch Logs.**

  - Add `logConfiguration` to the recommendations container and set `logDriver` to `awslogs`.
  - Set `awslogs-group` to the name of the log group from 13c.1, `awslogs-region` to `eu-west-1` and `awslogs-stream-prefix` to `ecs`.

  **Why:** the log driver sends the Go server’s standard output and standard error to CloudWatch Logs. Each task gets its own log stream in the shared group.

  **Check:** run the tagged Fargate plan. Check the driver, group, region and stream prefix in the container definition. Logging belongs to the same pending task definition, so I still expect 157 additions if nothing else changed.

  **Passed on 2026-12-25.** The tagged plan showed `awslogs`, group `/ecs/aws-hands-on-06-dev-recommendations`, region `eu-west-1` and prefix `ecs`. The total stayed at 157 additions, 0 changes and 0 deletions.

  *File:* `ecs.tf`. *New:* the `awslogs` driver.

- [ ] **17a. Add the target group.**

  - Create an HTTP target group on port **8000**, with target type **`ip`**.
  - Check `GET /health` and expect status **200**.
  - Set `deregistration_delay` to **30 seconds** to allow requests already running to finish when a task is removed.

  **Why:** the target group lists the task addresses the ALB can send requests to. `awsvpc` gives each task its own IP, so use IP targets. Set `/health` explicitly; the default path `/` is not a health route in this service.

  **Check:** the plan shows an IP target group on port 8000, `/health` checks expecting 200, and the 30-second draining setting.

  **Ready for my plan check.** I added [the target group](../terraform/modules/recommendations-fargate/alb.tf). Formatting passed. The health check uses `traffic-port`, so it reaches the same port 8000 as requests to the Go server. I can verify it in the same Fargate plan as 17b.1.

  *File:* `alb.tf`. *New:* target groups, health checks.

- [ ] **17b.1. Create the public Application Load Balancer (ALB).**

  - In `terraform/recommendations.tf`, create an internet-facing ALB in the two public subnets, using step 12's security group.
  - Use `count = local.recommendations_on ? 1 : 0` so either platform can use it.
  - Pass its ARN into the module's `alb_arn` input.

  **Why:** I keep the ALB in the main stack so Fargate and EC2 can share the same entry point. The ARN identifies the ALB that the Fargate module will attach its listener to.

  **Check:** the tagged Fargate plan adds one internet-facing ALB. Check the two public subnet references, security group and `alb_arn` connection in `terraform/recommendations.tf` if their values are unknown until apply. The default `none` plan omits the ALB.

  **Ready for my plan checks.** I added the ALB and passed its ARN to the Fargate module. Formatting passed. Use the same two plans as 17b.2.

  *File:* `terraform/recommendations.tf`. *New:* Application Load Balancer.

- [ ] **17b.2. Add the HTTP listener and public URL.**

  - In the Fargate module's `alb.tf`, use `var.alb_arn` to attach an HTTP listener on port **80** to the ALB.
  - Set the listener's default action to forward requests to the IP target group from step 17a on port **8000**.
  - In `terraform/outputs.tf`, add `recommendations_url` using `http://` plus the ALB's DNS name, or an empty string when the platform is `none`.

  **Why:** clients use the ALB's DNS name even when task IP addresses change. The listener accepts HTTP requests and forwards them to the target group. HTTPS needs a domain and certificate, covered under "After the course".

  Switch platforms through `none`, or destroy first, before selecting the other platform. Both modules use port 80, so replacing them directly can cause a listener conflict. Removing and recreating the ALB can change its DNS name; read the new URL after deployment.

  **Check:** the tagged Fargate plan adds a port-80 HTTP listener with a `forward` action and shows the `recommendations_url` output. Check the target group reference and URL expression in the source if the ARN and DNS name are unknown until apply. The default `none` plan omits the ALB and listener and returns an empty URL.

  **Ready for my plan checks.** I added `aws_lb_listener.http` and the conditional URL output. Formatting passed. The target group, ALB and listener bring the expected Fargate count from 157 to 160. With the ECS service in 18a I expect 161, and still 140 with `none` if nothing else changed.

  *Files:* `alb.tf`, `terraform/outputs.tf`. *New:* HTTP listeners.

- [ ] **17c. Add the request routing diagram to [Diagram 35](./diagrams/35-load-balancer-and-fargate-security-groups.md).**

  - Keep the existing security group diagram. Add one Mermaid diagram above it showing how the ALB routes a request to a Go server. Match the page heading to the index.
  - Compare the ALB listener accepting HTTP on port 80 with the Go server listening on port 8000 inside the container. Explain how ECS uses `containerPort = 8000` and how Go uses `PORT=8000` to choose where to listen.
  - Trace a browser request to `aws_lb.recommendations`. Draw the HTTP listener on port **80** inside the ALB and label it with its Terraform resource name. Show its default action forwarding to `aws_lb_target_group.recommendations`.
  - Show two planned Fargate tasks in private subnets with example addresses `10.0.1.25:8000` and `10.0.2.36:8000`. Explain that the ALB selects one task per request and checks each target with `GET /health`, expecting HTTP **200**.

  **Check:** I can match the ALB, listener and target group to Terraform, follow one request to a task and explain why the browser uses port 80 while the Go server listens on port 8000.

  **Ready for my review.** Diagram 35 shows the ALB listener and both Go servers in one request flow above the original security group diagram. I can follow the Terraform references and compare the ECS port mapping with the Go server address.

  *File:* `docs/diagrams/35-load-balancer-and-fargate-security-groups.md`.

- [ ] **18a. Add the ECS service.**

  - Create the service on step 15's cluster using the task definition from 16c with logging from 16d.
  - Select Fargate and set `desired_count = 2`.
  - Supply both private subnet IDs and step 13b's task security group.
  - Disable public IP assignment.

  **Why:** the service maintains the desired number of tasks and replaces failed ones. ECS manages their placement across the available zones.

  **Check:** the plan shows a Fargate service requesting two tasks in the private subnets, with the task group and public IP assignment disabled.

  **Ready for my plan check.** I configured `aws_ecs_service.recommendations` to maintain two private tasks using the existing cluster and task definition.

  *File:* `ecs.tf`. *New:* ECS services.

- [ ] **18b. Connect the service to the ALB.**

  - Add the service's `load_balancer` block with the target group ARN, container name `recommendations` and port **8000**.
  - Set a short `health_check_grace_period_seconds` so failed checks do not count against a task immediately after startup.
  - Add a service `depends_on` for the listener, so the target group is attached to the ALB before ECS uses it.
  - At the main stack's module call, add a dependency on the NAT route so the outbound network is ready before tasks start.

  **Why:** this lets ECS register new task IPs with the target group and remove them when tasks stop. The grace period allows startup time; the dependencies put the listener and outbound route in place before the service starts.

  **Check:** the plan shows the service's target group, matching container name and port, and startup grace period. Review the explicit listener and NAT-route dependencies in the configuration.

  **Ready for my plan check.** I matched the `recommendations` container and port 8000 to the task definition and set a 30-second grace period. The service waits for `aws_lb_listener.http` and the module waits for `aws_route.private_internet`.

  *Files:* `ecs.tf`, `terraform/recommendations.tf`.

- [ ] **18c. Enable deployment failure detection and rollback.**

  - Enable the deployment circuit breaker on the service's rolling deployments.
  - Enable its rollback option.

  **Why:** ECS marks a deployment as failed when its new tasks repeatedly fail to start or become healthy. It can then roll back to a previous completed deployment. The first deployment has no previous version to restore. See [ECS deployment failure handling](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html).

  **Check:** the plan shows both circuit-breaker and rollback settings enabled.

  **Ready for my plan check.** I set both `enable` and `rollback` to `true` in the recommendations service’s `deployment_circuit_breaker` block.

  *File:* `ecs.tf`. *New:* the deployment circuit breaker.

- [ ] **18d. Draw Diagram 37 — ECS cluster, service, task definition and tasks.**

  - Use six small diagrams for Terraform references, image selection, task configuration and startup, container logging, task replacement and request processing. Distinguish Terraform references from calls made while the application runs.
  - Show how the service uses the task definition to run two Fargate tasks in the cluster.
  - Include a close-up titled “What’s inside the task definition?” Draw an outer task definition box for Fargate, Linux, `X86_64`, `awsvpc`, 256 CPU units and 512 MiB of memory. Show the execution role pointing to ECR and CloudWatch Logs and the task role pointing to DynamoDB.
  - Inside that box, draw the essential `recommendations` container with `local.image_url`, TCP port `8000`, `PRODUCTS_TABLE = var.table_name` and `PORT=8000`. Explain that `PORT` tells Go where to listen and the port mapping tells ECS which container port the service uses.
  - Include “How does ECS know which Docker image to run?” Trace the Git commit SHA that GitHub Actions uses to tag the image it pushes to ECR. Follow `-var='recommendations_image_tag=...'` from the Terraform CLI through the module’s `image_tag` input to the task definition’s `<repository_url>:<tag>`.
  - Explain why `test` works as a plan placeholder and why deployment needs a tag that exists in ECR.
  - Include “How do container logs reach CloudWatch?” Trace standard output and standard error through the `awslogs` driver to two task streams in the shared log group. Show the execution role granting `logs:CreateLogStream` and `logs:PutLogEvents`. Explain how the prefix, container name and task ID form each stream name.
  - Explain how the service replaces a failed task and how Container Insights differs from application logs.
  - Link the diagram from the diagram index and Diagram 01.

  **Check:** I can match the outer and inner boxes to the task and container settings in `ecs.tf`, follow the definition to a running container and explain what happens if one of the two tasks stops.

  **Ready for my review.** [Diagram 37](./diagrams/37-ecs-cluster-service-and-tasks.md) now includes separate image and logging flows and shows task replacement in three stages. I still need to trace the replacement of task A with task C.

  *Files:* `docs/diagrams/37-ecs-cluster-service-and-tasks.md`, `docs/diagrams/diagrams.md`, `docs/diagrams/01-architecture.md`.

##### Part F — For real, by hand first

Run these deployment checks manually. Before starting, run `export AWS_PROFILE=developer` and `aws login --profile developer`.

- [x] **19a. Push the recommendations image to ECR.**

  - From the tutorial root, run `./scripts/push-recommendations-image.sh`.
  - Copy the full `local-...` tag from the final `Image tag` line. The earlier `test` tag was only a placeholder for planning.

  **Check (mine)** — I can find that tag in the `aws-hands-on-06-recommendations` ECR repository in `eu-west-1`.

  **Passed, 2026-12-29.** I confirmed `local-20261229-142405-234676994` in the ECR console. The image index digest matched the Docker push (`sha256:e44bb8c3541f4eb36353db940c027c79dd8420e1437a483e212e62754b77db2a`). I’ll use this tag in 19c.

- [x] **19b. Build the Go Lambda functions.**

  - From `golang/`, run `./build.sh`. Terraform packages the binaries, so I rebuild them before each manual apply. The recommendations server already has its own Docker image.

  **Check (mine)** — The build finishes without errors and prints a `build/<name>/bootstrap` path and hash for each Lambda.

  **Passed, 2026-12-29.** I built all nine Lambda binaries, including `transform_views`. The SHA-256 prefixes of all nine files matched the build output.

- [x] **19c. Review the plan and deploy Fargate.**

  - From `terraform/`, replace `<printed-tag>` with the full tag from 19a. Keep the same shell for both commands.

    ```bash
    IMAGE_TAG='<printed-tag>'
    terraform plan -var='recommendations_platform=fargate' -var="recommendations_image_tag=$IMAGE_TAG"
    ```

  - Review the changes before deploying. I expect the public ALB, NAT gateway and ECS service with two private tasks. These resources incur charges while running.
  - Once I am satisfied with the plan, run `terraform apply -var='recommendations_platform=fargate' -var="recommendations_image_tag=$IMAGE_TAG"` and review the proposed changes before confirming.

  **Check (mine)** — Terraform reports a successful apply and outputs a non-empty `recommendations_url`. I check task health separately in 19f.

  **Passed, 2026-12-29.** My Fargate apply added 161 resources, changed 0 and destroyed 0. Terraform returned a public ALB URL in `recommendations_url`.

- [x] **19d. Seed the DynamoDB products table.**

  - From `terraform/`, run `../scripts/seed-products.sh` to populate the new table.

  **Check (mine)** — The script prints `seeded 3 products into aws-hands-on-06-dev-products`.

  **Passed, 2026-12-29.** I ran `../scripts/seed-products.sh` and saw `seeded 3 products into aws-hands-on-06-dev-products`.

- [x] **19e. Test the health and recommendations endpoints.**

  - From `terraform/`, get the load balancer URL and call both routes once the service is ready.

    ```bash
    RECOMMENDATIONS_URL=$(terraform output -raw recommendations_url)
    curl -fsS "$RECOMMENDATIONS_URL/health"
    curl -fsS "$RECOMMENDATIONS_URL/recommendations/prod_001"
    ```

  **Check (mine)** — `/health` returns `{"status":"ok"}` and the recommendations for `prod_001` include `prod_002`.

  **Passed, 2026-12-29.** Through the ALB, I got `{"status":"ok"}` from `/health` and `prod_002` (USB-C Cable) from `/recommendations/prod_001`. The root path has no route, and `prod1` is not a seeded product ID. Both returned 404.

- [x] **19f. Match the deployed resources to Terraform in the AWS Console.**

  - In `eu-west-1`, open the ECS cluster, service and running tasks. Compare the active task definition with [ecs.tf](../terraform/modules/recommendations-fargate/ecs.tf). Match its image tag to 19a and identify the execution role and task role.
  - Follow [Diagram 35](./diagrams/35-load-balancer-and-fargate-security-groups.md) from the public ALB listener on port 80 to the target group. Compare the public and private subnets and security groups. Match the registered IPs on port 8000 to the tasks’ private IPs.

  **Check (mine)** — I see two running tasks, one in each Availability Zone, and both matching targets are healthy.

  **Passed, 2026-12-29.** I matched the two running tasks to the healthy targets in the ALB resource map. The HTTP listener on port 80 forwarded to the group with `10.0.1.230:8000` and `10.0.2.17:8000`. Their private subnet ranges in `vpc.tf` place them in `eu-west-1a` and `eu-west-1b`, respectively.

- [x] **19g. Inspect the application logs in CloudWatch.**

  - Open `/ecs/aws-hands-on-06-dev-recommendations` in CloudWatch Logs. Use the task IDs from 19f to identify their streams, then find the request to `/recommendations/prod_001` from 19e.

  **Check (mine)** — I can identify which task handled my request and find `method`, `path`, `status`, `duration_ms` and `request_id` in its JSON log entry.

  **Passed, 2026-12-29.** I found both `GET /recommendations/prod_001` requests in task B’s stream (`796e7258…`). Both returned HTTP 200, took 56 ms and 3 ms respectively, and had different `request_id` values. Task A (`5a8c31e5…`) logged HTTP 404 for the incorrect ID `prod1`.

**Cleanup, 2026-12-29.** I destroyed the dev stack after checking the logs. Before testing task replacement, I need to redeploy with the ECR tag from 19a, seed the new table and get the new load balancer URL.

- [x] **20a. Match the running tasks to healthy targets.**

  - Wait for the Fargate deployment and product seed to finish. Copy the new `recommendations_url` from the apply output.
  - In ECS, open the recommendations service and record both running task IDs and private IPs. Label them A and B as in [Diagram 37, Section 5](./diagrams/37-ecs-cluster-service-and-tasks.md#5-what-happens-when-task-a-stops).
  - In the ALB resource map, match each task IP to its target on port 8000.

  **Check (mine)** — I recorded both task IDs and IPs. Both tasks are running and both targets are healthy.

  **Passed, 2026-12-30.** I matched both running tasks on task definition revision 2 to healthy targets in the ALB resource map.

  | Task | ECS task ID | Healthy target |
  |---|---|---|
  | A | `3964d57d12cd4382a0a0b996006bba49` | `10.0.1.78:8000` |
  | B | `0e81162b2dc844b493142dfda2d34ed3` | `10.0.2.131:8000` |

- [x] **20b. Start sending requests before stopping a task.**

  - In the first terminal, set `RECOMMENDATIONS_URL` to the new load balancer URL without a trailing slash. Start the loop and leave it running through recovery.

    ```bash
    while true; do
      curl -fsS --max-time 5 -w '\nHTTP %{http_code}\n' "$RECOMMENDATIONS_URL/recommendations/prod_001"
      sleep 1
    done
    ```

  **Check (mine)** — I see repeated HTTP 200 responses for `prod_001` with up to three other Electronics products.

  **Passed, 2026-12-30.** I saw repeated HTTP 200 responses with three Electronics products created by the end-to-end tests. I originally expected `prod_002`, but `recommend.ForProduct` sorts by ID and returns only the first three matches. All three test IDs sort before `prod_002`.

- [x] **20c. Stop task A and watch ECS start a replacement.**

  - With the loop still running, copy task A’s ARN from ECS. In a second terminal, replace `<task-arn>` with that ARN and stop only task A.

    ```bash
    aws ecs stop-task --cluster aws-hands-on-06-dev --task '<task-arn>' --region eu-west-1 --profile developer
    ```

  - Watch the service events and task list. ECS starts task C to restore `desired_count = 2`. Allow time for the image download and startup. See [ECS service replacement](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs_services.html).

  **Check (mine)** — I saw task A stop, task B stay running and a replacement appear with a new task ID.

  **Passed, 2026-12-30.** I stopped task A and saw it enter Deactivating. Task B stayed running while ECS started task C (`5dc6d9b0…`) at `10.0.1.187`.

- [x] **20d. Verify recovery and review the requests.**

  - Record task C’s ID and private IP. Match tasks B and C to the ALB targets and wait for both targets to pass their health checks.
  - Stop the loop with Ctrl+C. Review the output from before task A stopped through recovery for curl errors, timeouts or responses other than HTTP 200.

  **Check (mine)** — I confirmed two running tasks, two healthy targets and no failed requests during the experiment.

  **Passed, 2026-12-30.** ECS showed B and C running. The ALB resource map showed both `10.0.2.131:8000` (B) and `10.0.1.187:8000` (C) as healthy. I saw no errors in the request loop during replacement.

- [x] **21a. Record the running version before the rollout.**

  - Wait for the GitHub Actions `apply` run with `fargate` to finish. Keep `RECOMMENDATIONS_IMAGE_TAG` unchanged for now.
  - In ECS, record both running task IDs, their task definition revision and the image tag. Match their private IPs to the two healthy ALB targets.
  - Set `RECOMMENDATIONS_URL` to the current load balancer URL from the apply output. Run `curl -fsS "$RECOMMENDATIONS_URL/recommendations/prod_001" | jq` and save an example response.

  **Check (mine)** — I recorded the original revision, image tag and task IDs. Both targets are healthy and the response is a JSON array.

  **Passed, 2026-12-31.** I confirmed the apply completed. ECS showed a successful deployment with task definition revision 3, two running tasks and none pending. I matched task A (`1073d6c2…`) to `10.0.1.18:8000` and task B (`faab8997…`) to `10.0.2.78:8000`. Both targets were healthy. I confirmed that revision 3 uses the ECR image tag `local-20261229-142405-234676994`. My request to `GET /recommendations/prod_001` returned a top-level JSON array of three Electronics products with no `count` field.

  I kept only the titles below to show the original array structure.

  ```json
  [
    {"title": "Updated E2E Test Product"},
    {"title": "E2E Product Without Photo"},
    {"title": "E2E Photo Product"}
  ]
  ```

- [x] **21b. Make the new version easy to recognise.**

  - Update the successful response in [handler.go](../golang/internal/recommendationapi/handler.go). For example, return a JSON object with a `count` field and the existing array under `recommendations`.
  - Keep the product selection and error responses unchanged. A client expecting the original array will need to handle the new response shape.

  **Check** — Compare the new response with the example from 21a. The two versions are easy to tell apart for the same request.

  **Passed, 2026-12-31.** A local check with the in-memory repository returned HTTP 200 for `prod_001`. The response was an object with `count: 1` and `prod_002` in the `recommendations` array. The deployed revision 3 still returns a top-level array.

- [x] **21c. Test the response change.**

  - Update the affected unit tests to check the returned products and verify that the count matches the number of recommendations, including an empty result.
  - From `golang/`, run `go test -tags unit ./...`.

  **Check** — All unit tests pass, including the updated response checks.

  **Passed, 2026-12-31.** I ran `go test -tags unit ./...` from `golang/` and all unit tests passed. With the in-memory repository, `prod_001` returned one recommendation (`prod_002`) and `prod_003` returned an empty array with a count of zero.

- [x] **21d. Publish the new image and keep the original.**

  - Run `registry-push` on `main` in GitHub Actions. Copy the image tag, which starts with `git-` followed by the full commit SHA.
  - In ECR, find both tags in `aws-hands-on-06-recommendations` in `eu-west-1`. Keep the original tag from 21a for rollback.

  **Check (mine)** — I can identify the old and new images in ECR. The service still runs the original version.

  **Passed, 2026-12-31.** I used GitHub Actions to publish `git-f3b43b947774c9fda23d51a6383ddd9f17073844`. The tag matches my commit. The registry job leaves ECS on revision 3 with `local-20261229-142405-234676994` for rollback.

- [x] **21e. Monitor requests while deploying the new image.**

  - Set the GitHub Actions repository variable `RECOMMENDATIONS_IMAGE_TAG` to the tag from 21d. Changing the variable alone leaves the running tasks untouched.
  - Before the workflow applies automatically, preview the change locally. Run `./build.sh` from `golang/`, then run the following from `terraform/` with the same tag.

    ```bash
    terraform plan -var='recommendations_platform=fargate' -var='recommendations_image_tag=<new-tag>'
    ```

  - Confirm the task definition uses the new image and the ECS service will use the new revision. Review any unrelated changes before proceeding.
  - Start the request loop from 20b with the URL from 21a. Once requests succeed, run the GitHub Actions workflow on `main` with `apply` and `fargate`. The workflow rebuilds the Lambda binaries and runs its own plan and apply.
  - Watch ECS start new tasks and the ALB check their health as old targets drain. During a [rolling deployment](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-type-ecs.html), either version can answer a request.

  **Check (mine)** — I started the loop before applying and saw ECS begin replacing the original tasks. I kept the loop running.

  **Passed, 2026-12-31.** My local plan showed two replacements (the ECS task definition and API Gateway deployment) and two in-place updates (the ECS service and API Gateway stage). I started the request loop before deployment. It first showed only `OLD VERSION`, then a mix of `OLD VERSION` and `NEW VERSION` from the same load balancer URL. The loop labelled any non-array JSON as new, so I checked the response fields and final ECS deployment separately in 21f.

- [x] **21f. Verify the new version and check for interruptions.**

  - Wait for the deployment to finish. Compare both running tasks with the IDs and revision from 21a. Check their image tags and match both private IPs to healthy ALB targets.
  - Confirm the new response field appears. Stop the loop with Ctrl+C and review the full rollout for curl errors, timeouts and responses other than HTTP 200.

  **Check (mine)** — Both tasks use the new image and the same new revision. Both targets are healthy, the new field is visible and the loop recorded no failed requests.

  **Passed, 2026-12-31.** I saw both revision 3 tasks stop and two revision 4 tasks (`3a5bc1f1…` and `7573e802…`) running with none pending. The ALB showed two healthy targets at `10.0.1.174:8000` and `10.0.2.112:8000`. After the loop settled on the new version, I stopped it and confirmed that `prod_001` returned `count: 3` and three products in `recommendations`. I verified that revision 4 uses the image tag `git-f3b43b947774c9fda23d51a6383ddd9f17073844`. I saw no curl errors or timeouts during the rollout.

##### Part G — Publish a numbered image and deploy it separately

**Decision, 2027-01-01.** I want to choose when to publish a new recommendations image. After 22f, I’ll use `registry-push` to publish a release and `apply` to deploy the highest numbered release in ECR. If I change Go code, I need to publish it before I can deploy it. A documentation commit can leave me on the same release. The test job still builds a temporary image without publishing it.

Use `.github/workflows/06-online_store_product_catalog_api.yaml`. Complete step 0's permission update and Part C's registry setup before checking these changes. Keep the existing OIDC roles and manual **apply** and **destroy** actions on `main`.

- [ ] **22a. Finish platform selection and verify the push default.**

  **In progress, 2026-12-31.** I used the dropdown for a manual Fargate apply. The plan job already uses `inputs.platform || 'fargate'`. A push has no dropdown input, so it falls back to Fargate.

  **2027-01-01.** I added the dropdown description in `035beae` and confirmed that the test and plan jobs passed. The push plan showed 161 additions, no changes and no deletions. The ECS service had `launch_type = "FARGATE"` and `desired_count = 2`, confirming the push default. The workflow still restricts apply and destroy to manual runs on `main`.

  I confirmed the dropdown description and the `none` default in Actions. During the manual Fargate apply in 22f, I’ll compare my selection with `TF_VAR_recommendations_platform` in the plan job log.

  - Add a dropdown description explaining that I switch through `none` before changing platforms and that `ec2` becomes available after Lesson 11.
  - Keep `none` as the manual default. Trace how plan and apply receive the selection through `TF_VAR_recommendations_platform`.
  - Keep destroy independent of the platform and image tag. It uses the main stack's state and leaves the separate registry alone.

  **Check (mine)** — On a matching push, verify that tests pass and the plan shows Fargate resources. Check the dropdown description and default in Actions. Compare the manual selection with the plan job's environment from a manual apply run. Confirm apply and destroy remain manual on `main`.

  *File:* the workflow. *New:* how a push and a manual run choose the platform.

- [x] **22b. Use the commit SHA as the image tag.**

  **Passed, 2027-01-01.** I confirmed that the Fargate plan passed and the job log showed `TF_VAR_recommendations_image_tag` set to `git-2e5b462bd4da88198b74311612271bae57d73b32`, matching the full commit SHA. Plan, apply and `registry-push` all use `git-${{ github.sha }}`.

  - Replace `vars.RECOMMENDATIONS_IMAGE_TAG` with `git-${{ github.sha }}` in both plan and apply. This matches the tag the existing `registry-push` job builds.
  - Until 22f switches deployment to numbered tags, run `registry-push` for the same commit before a Fargate apply. A plan can refer to a tag before it exists because it does not start any tasks.

  **Check (mine)** — Compare the plan job's `TF_VAR_recommendations_image_tag` with the run's full commit SHA. Verify that the plan passes and that apply and `registry-push` use the same tag expression.

  *File:* the workflow. *Seen in Step 10c:* commit-based image tags.

- [x] **22c. Find the current and next image versions in Go.**

  - Reuse the ECR image list in `.github/actions/check-ecr-image/main.go`. Keep the existing commit lookup working. Put the version calculation in a separate function so I can test it with plain data.
  - Read tags of the form `v1`, `v2`, … and compare the numbers. Ignore `git-...`, `local-...` and malformed tags. With no numbered tags, return an empty current version and `v1` as the next version. An AWS error must still fail the lookup.

  **Check** — Run unit tests with the `unit` build tag. Cover an empty list, old tags only, malformed tags and an unordered list containing `v9`, `v2` and `v10`. Expect current `v10` and next `v11` even with gaps.

  **Passed, 2027-01-01.** I ran `go test -tags unit main.go main_test.go` in `.github/actions/check-ecr-image/`. All six cases passed. The lookup found `v10` and `v11` even when the commit tag appeared before `v10`. With no numbered tags, the first release was `v1`. A local AWS CLI stub also confirmed the command still prints `true` or `false` and fails on access errors or invalid JSON.

  *Files:* `main.go` and `main_test.go` in the action. *New:* comparing version numbers. *Seen in 10c:* listing ECR images.

- [x] **22d. Return the versions from the GitHub Action.**

  - Pass the Go result through `action.yml` as `current-version` and `next-version`. Keep the existing `exists` output for the commit tag.
  - Explain the outputs in the action README. Show how a publisher uses the next version and how a deployment uses the current one.

  **Check** — Run the action with sample ECR responses. Verify the three outputs for a known commit, a missing commit and a repository without numbered images. Check that a failed lookup stops the action.

  **Passed, 2027-01-01.** I ran the Bash step from `action.yml` locally with a stub AWS CLI. A known commit returned `true`, `v10` and `v11`. A missing or omitted tag returned `false` with the same versions. Without numbered releases, the current version was empty and the next was `v1`. Access errors and invalid JSON stopped the step without writing outputs.

  *Files:* `main.go`, `action.yml` and `README.md` in `.github/actions/check-ecr-image/`. *New:* returning multiple action outputs.

- [x] **22e. Publish a numbered release with registry-push.**

  **Passed, 2027-01-01.** I added the [tag-ecr-image action](../../.github/actions/tag-ecr-image/README.md) at the end of `registry-push`. All ten local scenarios passed using simulated Docker and AWS commands, including a first release, a repeated run, an interrupted push and a version conflict followed by a retry.

  My `registry-push` log showed that `git-3fde4fa787ff3e9cd762e68d552b03f0cf8d7c24` and `v1` share the ECR digest `sha256:38e1a205b219a47cfb73e05c7c74c937e2abe0d6333b850dc9f765d16d2b16d3`. I ran `registry-push` again for the same commit and confirmed it reused `v1` without creating `v2`.

  - Keep `registry-push` as a separate manual action on `main`. Build a missing commit image once. Publish its immutable `git-<full-commit-sha>` tag, then attach the next numbered tag to that same image.
  - Match tags by image digest, the identifier ECR gives the image. If the commit already has a numbered tag, reuse it. If only the commit tag exists, finish tagging that image without rebuilding it.
  - Keep the existing workflow concurrency setting so two runs on `main` cannot choose a number at the same time. If another publisher takes the number, fail without overwriting it and repeat the lookup on retry.

  **Check (mine)** — Run `registry-push` on `main`. Check that the first numbered release is `v1` if no numbers existed and that both tags share one ECR digest. Repeat for the same commit and confirm there is no rebuild or extra version.

  *Files:* the workflow, `action.yml` and `tag-image.sh` in `.github/actions/tag-ecr-image/`. *New:* two tags for one image and safe retries.

<a id="current-step"></a>

- [ ] **22f. Deploy the latest numbered release with Terraform.**

  **In progress, 2027-01-01.** I updated the workflow so the Fargate plan reads `current-version` from ECR once and shares it with apply as the `recommendations-image-tag` job output. `actionlint` passed. Seven local simulations covered the push default, manual Fargate selection, empty and unnumbered repositories, an access error and skipping ECR for `none` and `ec2`. I still need to verify the push plan and manual runs in Actions.

  - In the Fargate plan job, read `current-version` once after configuring AWS credentials. Use it for `TF_VAR_recommendations_image_tag` and pass the same value to apply through a plan job output. This keeps both jobs on the same release even if ECR changes.
  - If no numbered release exists, stop the Fargate plan with a message to run `registry-push` first. Skip the lookup for `none` and keep destroy independent of ECR.
  - Keep tests and plan on matching pushes. Keep manual apply on `main` dependent on tests and plan. Build the Go binaries before Terraform and seed products afterwards. Neither plan nor apply publishes an image.

  **Check (mine)** — After pushing the workflow change, confirm the Fargate plan selects the version published in 22e despite the new commit. Run a manual Fargate apply and compare the dropdown choice with `TF_VAR_recommendations_platform` in the plan log for 22a. Confirm plan, apply and the ECS task definition use the same numbered tag and `registry-push` did not run. Verify that applying with `none` skips the lookup and removes Fargate resources if present.

  *File:* the workflow. *New:* passing a job output from plan to apply. *Seen in 22a:* selecting the platform.

- [ ] **22g. Draw Diagram 38 — Docker image versioning and deployment with ECR.**

  - Draw four small diagrams based on the working workflow. Use left-to-right arrows for publishing, deployment and the timeline. Explain what each arrow and colour means. Put examples and YAML in short tables beside the diagrams so the boxes stay readable.
  - **Which action do I run?** Start with a table comparing a matching push with the manual `registry-push`, `apply` and `destroy` actions on `main`. Show that a push runs tests, builds a temporary `recommendations:dev` image and plans for Fargate. Only `registry-push` publishes an image. Explain how `inputs.platform || 'fargate'` works on a push and why the manual dropdown defaults to `none`. Trace my selection to `TF_VAR_recommendations_platform`. Include switching through `none` before changing platforms.
  - **Publishing.** Follow a manual `registry-push` for commit `aaa111`. Mark the SHA as shortened. Show how `git-${{ github.sha }}` identifies the repository commit used for the build.
    1. Follow the repository name and optional commit tag into `check-ecr-image`. Show how Go checks for the exact tag and compares release numbers in the same list. With no numbered tags, the current version is empty and the next is `v1`. With `v9`, `v2` and `v10`, the answers are `v10` and `v11`. Ignore `git-...`, `local-...` and malformed tags. Show why a failed AWS lookup stops the job.
    2. Trace the three lines Go prints through `echo "$results" >> "$GITHUB_OUTPUT"`, the action's `steps.lookup.outputs` and the workflow's `steps.check-image.outputs`. Explain which decision uses each value. The publisher checks `exists` and passes `next-version` to `tag-ecr-image`. The plan job reads `current-version`.
    3. Show that a missing commit tag triggers Docker login, build and push. If the commit tag exists, skip those steps. Both paths reach `tag-ecr-image`.
    4. Use a small table to show three cases. I publish for the first time, I repeat a run that stopped after Docker pushed the commit tag, or I run again when both tags exist. Show why repeating the same release keeps `v1`. Explain how workflow concurrency and immutable ECR tags protect against competing publishers.
  - **Inside ECR.** Draw a box around the repository. Point `v1` and `git-aaa111` at the same image digest. Show a second release with its own pair of tags and a different digest. Explain that the Git tag identifies the source commit and the digest identifies the image.
    - Follow `describe-images` to the tags on that digest. If the image has no release number, show how `batch-get-image` reads its manifest and `put-image` attaches a number without another build or upload of the image layers. If the image already has a number, keep it even when a newer release exists.
  - **Deployment.** Trace `v1` through one manual Fargate run. Draw separate boxes for the `plan` and `apply` jobs. Keep the arrows short and put the full YAML expressions in a key below the diagram.
    1. Inside `plan`, show `check-ecr-image` receiving only the repository name. Its Go program finds the highest numbered tag in ECR and returns `current-version = v1`. Show that `none` skips the lookup and that Fargate stops before Terraform if there is no numbered release.
    2. Draw one arrow from `steps.check-image.outputs.current-version` to the Terraform plan step. Label the value `TF_VAR_recommendations_image_tag = v1`.
    3. Draw a second arrow from the same step output to the `plan` job output, `recommendations-image-tag`. Explain how `outputs` makes the step’s value available to another job.
    4. Show how `needs: [test, plan]` lets `apply` read `needs.plan.outputs.recommendations-image-tag`. Follow `v1` through the same Terraform variable to the ECS task definition and the image ECS pulls from ECR. Explain why apply keeps `v1` even if `v2` appears after planning.
  - **Timeline.** Start with `git-aaa111` and `v1`. Show how a documentation commit changes the repository SHA while ECR still holds `v1`. Explain why using the new SHA directly for deployment could point to a missing image. Destroy the main stack, keep the separate ECR repository and redeploy `v1`. Then show a Go change, publishing `v2` and the separate apply that moves ECS to `v2`.
  - Link Diagram 38 from the diagram index.

  **Check (mine)** — Open all four diagrams and match them to the workflow and ECR. Explain what a push, `registry-push` and `apply` each do. Trace `v1` from the step output to the job output and into apply. Explain why two tags can point to one image, why repeating the publish keeps `v1` and why a documentation commit followed by a redeployment still runs the same release.

  *Files:* `docs/diagrams/38-docker-image-versioning-and-deployment-with-ecr.md` and `docs/diagrams/diagrams.md`. *Seen in 22a–22f:* platform selection, publishing and deploying numbered releases.

- [ ] **23. Add end-to-end tests for recommendations.**

  - Add `golang/e2e/recommendations_test.go` with the `//go:build e2e` tag.
  - Check that both `/health` and `/recommendations/prod_001` return HTTP 200. Verify that `count` matches the length of `recommendations` and that the seeded catalog returns one to three Electronics products excluding `prod_001`. Other end-to-end tests can create products that sort ahead of `prod_002`.
  - Reuse the existing HTTP test helpers.
  - Set `wait_for_steady_state = true` on the Fargate ECS service, so apply waits for the deployment to settle before the tests run.
  - Read `recommendations_url` from Terraform after apply and pass it as `RECOMMENDATIONS_URL`, alongside the existing `API_URL`.
  - Require a non-empty recommendations URL when `fargate` is selected, so a missing output fails the job.
  - When the URL is empty at `none`, skip only the recommendations tests with `t.Skip`; keep the product API tests running.
  - Run the group from `golang/` with `go test -tags e2e ./... -v`, after the existing seed step.

  **Why:** check the deployed service on every apply. Waiting for ECS avoids starting these checks while its tasks are still launching; see [the provider's service-wait setting](https://github.com/hashicorp/terraform-provider-aws/blob/main/website/docs/r/ecs_service.html.markdown). The tests use the ALB's HTTP address, so lesson 11 can reuse them for EC2.

  **Check:** the apply workflow is green with `fargate`, and its log shows the recommendations tests running. With `none`, those tests are marked skipped while the API tests still run.

  *Files:* `golang/e2e/recommendations_test.go`, `terraform/modules/recommendations-fargate/ecs.tf`, the workflow. *Seen in lesson 5.*

- [ ] **24. Write notes and clean up.**

  - Add lesson 10 to the README. Explain when I use `registry-push` and `apply`, how I trace a numbered release to its commit and what tripped me up.
  - Write `docs/notes/10-1-containers.md`.
  - Run the **destroy** workflow at the end of the session.
  - Keep the ECR repository and retained images between sessions, as proposed in choice 1.

  **Check (mine):** the destroy workflow completes, and the separately managed ECR repository remains available.

Not built, and why (proposed 2026-10-10):

- **Amazon EKS (Kubernetes):** the course mentions it for teams already using Kubernetes. Keep this lesson focused on ECS Fargate.
- **ECS with EC2 capacity:** use Fargate here so AWS manages the servers. Lesson 11 runs the same Go program directly on EC2.
- **Service auto scaling:** keep a fixed desired count of two while learning the service. Scaling that count from a metric is listed under "After the course".
- **HTTPS on the ALB:** the domain name and ACM certificate are listed under "After the course".
- **Container Insights:** leave the additional monitoring and its charges for phase 6.
- **Fargate Spot:** use standard Fargate for these two small tasks. Spot capacity can be interrupted with [two minutes' warning](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-capacity-providers.html).
- **Calling the service through API Gateway:** follow the course by calling the ALB directly. API Gateway integration is listed under "After the course"; a [private integration uses a VPC link](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-develop-integrations-private.html).
- **Caching recommendations:** read the small product dataset directly from DynamoDB; caching was covered in lesson 6.
- **The course's Flask app:** implement the service in Go.

### Revision break after Lesson 10

- [ ] **Finish Lesson 10, then prepare a separate revision plan in `docs/revision/lesson-10.md` before starting Lesson 11.**

  I felt comfortable through Phase 1. Phase 2 was harder, and Lesson 10 was my first experience with container orchestration. I already use Docker and Docker Compose, so I want to build on that experience. I can learn ECS and Fargate without learning Kubernetes first.

  - Give Phase 1 a light refresher. Identify and revisit the parts of Phase 2 I still find difficult. Spend most of the practice time on Lesson 10.
  - Draw the architecture from memory and trace a browser request to DynamoDB. Compare a familiar Compose service with ECS, including images, environment variables, ports, replicas, restarts, networking and logs. Explain where the comparison breaks down.
  - Review Terraform one resource at a time. Explain why I need it, what it depends on, what would break without it and how to find its configuration in the documentation. Practise resources, data sources, variables, locals, outputs and modules.
  - Cover Docker and ECR, VPCs and subnets, security groups, load balancing, IAM roles and policies, ECS and Fargate, CloudWatch Logs, GitHub Actions and deployment.
  - For selected resources, check costs first. Create an isolated example in the AWS Console, match its settings to Terraform attributes and delete the manual example. Write and deploy the Terraform myself, inspect the result in the Console and clean up. Keep practice resources separate from the existing infrastructure.
  - Practise diagnosing failed image pulls, unhealthy targets, denied DynamoDB reads and missing logs. Finish by rebuilding a small Hello World service on Fargate independently.

  Each session should have one small goal, links to relevant files and diagrams, a practical exercise, questions and a completion checkbox. I make the design decisions and write the Terraform using documentation. The assistant gives hints and reviews my work.

- [ ] **Complete the revision before moving on.** I can explain the design in my own words, build the small service using documentation and show how its Console settings match my Terraform.

### Lesson 11 — Building APIs on Amazon EC2

Run lesson 10's Go recommendations service on EC2, using the existing VPC, ALB configuration and platform switch.

The course has one module with four lessons:

- Choose EC2 or Lambda, understand instance types, and connect with SSH or Session Manager.
- Set up an instance with user data, an IAM role and environment variables.
- Run the API under a process manager, using Gunicorn and systemd in the course.
- Add a load balancer and Auto Scaling.

Course reference: [Building APIs on Amazon EC2](../../aws-skill-builder/training/aws_developer/11-building_apis_on_amazon_ec2/).

**Agreed scope, 2026-10-11:**

- Build the full EC2 version, including CI, to learn the platform and compare it with Fargate.
- Reuse the recommendations program; keep the product API on Lambda.
- Put EC2 resources in `terraform/modules/recommendations-ec2/`, selected by `recommendations_platform=ec2`.
- Run one platform at a time. Switch through `none`, or destroy first, before changing between Fargate and EC2.
- Choose the default platform after trying both.

**The steps and remaining choices are proposed, not agreed yet. Agree them before starting this lesson's build.** Work in small steps, each with a **why**, as in lesson 10.

#### The lesson in plain words

**What EC2 gives me:**

- Lambda runs a function; Fargate runs a container while AWS manages its host.
- EC2 gives me a virtual machine where I choose the operating system and manage the program, configuration and updates.
- Long-running work, runtime requirements and services that stay running can fit containers or EC2. Choose EC2 when the workload also needs control of the host operating system or machine setup.

**The pieces:**

| # | Piece | What it does here |
|---|---|---|
| 1 | **AMI** | The starting image for each instance, using Amazon Linux 2023. |
| 2 | **Instance type** | The machine's capacity: `t3.micro` has 2 vCPUs and 1 GiB of memory. CPU credits allow bursts above its baseline performance. |
| 3 | **User data** | The setup script, running as root on the first boot by default. It downloads the binary and configures the service. |
| 4 | **systemd** | Starts the Go server at boot and restarts it after a crash. |
| 5 | **Instance profile** | Holds the instance's IAM role. The Go SDK uses its temporary credentials automatically. |
| 6 | **Session Manager** | Provides an IAM-controlled shell through the instance agent, without an SSH key or inbound SSH rule. |
| 7 | **Launch template** | Defines the AMI, instance type, instance profile, security group and user data; similar to a task definition in lesson 10. |
| 8 | **Auto Scaling group** | Maintains the desired instance count and replaces unhealthy instances. Later, a CPU scaling policy adjusts the count between two and four. |
| 9 | **ALB** | Uses port 80 to forward requests to the selected platform's target group, using the shared ALB configuration from lesson 10. |

**Two ways to recover:**

- **Restart the program:** after a crash, systemd waits three seconds before attempting a restart on the same instance.
- **Replace the instance:** configure the Auto Scaling group to use ALB health checks as well as EC2 checks. If an instance stays unhealthy, the group replaces it using the launch template. See [Auto Scaling health checks](https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-health-checks.html).

**What Go changes:**

- The course installs Python, `pip`, a virtual environment and Gunicorn with four workers.
- Build a static Go binary with its runtime included, then download it from S3 and start it with systemd.
- Use Go's `net/http` server for concurrent requests; no Gunicorn worker setup is needed.

```text
Request: curl → ALB :80 → Go server on private EC2 instance :8000 → DynamoDB
Startup: instance boots → user data downloads binary → systemd starts server
Deploy:  build → upload to a new S3 path → new launch template version → rolling instance refresh
```

The refresh replaces existing instances in batches while keeping part of the service healthy. Updating a launch template alone only changes future instances; configure the refresh to update the running ones too.

#### What 06 builds

**The service:**

- Serve `GET /recommendations/{id}` with the same Go code and responses as lesson 10.
- Start with one instance to inspect its setup, then run two `t3.micro` instances across the private subnets behind the ALB.
- Use an Auto Scaling group with a minimum of two and maximum of four once scaling is added.
- Start the server with systemd and provide AWS credentials through an instance profile.
- Store the binaries in an artifacts bucket managed by `terraform/registry/`, kept between sessions.
- Reuse lesson 10's end-to-end tests against the ALB URL. Read the current URL after recreating the ALB.

**Cost:** use roughly **$0.10/hour as an initial estimate** for the ALB, one NAT gateway and two small instances, before EBS disks, public IPv4 and traffic charges. Recheck current `eu-west-1` rates before deploying: [EC2 pricing](https://aws.amazon.com/ec2/pricing/on-demand/), [NAT and public IPv4 pricing](https://aws.amazon.com/vpc/pricing/), and [ALB pricing](https://aws.amazon.com/elasticloadbalancing/pricing/). Scaling to more instances increases the cost.

- Destroy the main stack at the end of each session.
- Keep the separate registry setup; its ECR images and S3 binaries continue to incur storage charges between sessions.

#### Choices

Choice 1 is agreed. Choices 2–4 and the build steps remain proposed.

1. **What runs on EC2 — agreed 2026-10-11: lesson 10's recommendations program.**

   - Select it through `recommendations_platform=ec2` and keep the product API on Lambda.
   - Run one recommendations platform at a time.
   - Alternatives considered: move the product API to EC2, or run both platforms together on separate listener ports. The agreed scope reuses one service on one platform at a time.

2. **How to install the program. Recommended: download the Go binary from S3 and start it with systemd.**

   - Upload each release to a new S3 path before deploying.
   - Let user data download the selected binary and configure its systemd unit.
   - Alternative: install Docker on each instance and run lesson 10's image. Use the binary approach here to practise the course's process-manager setup.

3. **What `/health` checks. Recommended: keep the server-response check from lesson 10.**

   - Check that the HTTP server responds, without querying DynamoDB.
   - Exercise the real database path through the recommendations end-to-end tests.
   - Keep health checks lightweight, without side effects, and choose suitable thresholds.

   The course adds a database query because one instance exhausted its connection pool while its shallow health check stayed green. A deeper check can reveal that local failure. If a shared database fails, however, database-dependent health checks can mark every instance unhealthy and trigger replacements that do not resolve the database problem.

   Go's SDK also reuses [HTTP connections](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-http.html). Keeping `/health` shallow is a choice about when to replace an instance; database access still needs its own checks. Alternative: follow the course's database-query health check and accept that replacement behaviour.

4. **How to connect. Recommended: Session Manager only.**

   - Use IAM-controlled sessions with no SSH key pair and no inbound port-22 rule.
   - Let the agent reach Systems Manager through lesson 10's NAT gateway from the private subnets.
   - Alternative: SSH with a key pair, a port-22 rule and a network path to the instance, such as a public address or bastion.

   See [Session Manager](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager.html).

#### Choices for 06 compared with the course

- **Build from a current Amazon Linux 2023 AMI.** Download the prebuilt binary and systemd unit, avoiding compiler and Python setup on the instance. Keep boot setup predictable by leaving out `dnf update`; maintain the AMI choice and refresh instances when updating it.
- **Use a dedicated service user without sudo.** Give the program the OS permissions it needs, limiting its access compared with `ec2-user`.
- **Set CPU credits explicitly to `standard`.** When credits run low, performance returns towards the baseline. Unlimited mode can incur surplus-credit charges. See [standard mode](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-performance-instances-standard-mode.html).
- **Deploy through CI.** Publish a new binary and refresh instances, following the course's advice to avoid updating servers with `git pull` or `rsync`.

##### Before starting (I write and apply this myself)

- [ ] **0. Confirm the CI permissions from lesson 10.**

  - Confirm that lesson 10's step 0 has been applied manually before using the EC2 deployment workflow.
  - Check that its policy update covers `autoscaling:*`, instance-profile actions scoped to `instance-profile/aws-hands-on-*`, and creation of `AWSServiceRoleForAutoScaling`.
  - Complete any pending permission changes under lesson 10's step 0; that update covers both lessons.

  **Why:** CI needs these permissions to manage the Auto Scaling group and instance profile, and let AWS create Auto Scaling's service-linked role when needed. The existing `ec2:*` permissions cover launch templates.

  **Check (mine):** lesson 10's permission update is confirmed applied. Tick this prerequisite after confirming it; the same policy update serves both lessons.

  *File:* [00-setup/github-oidc/terraform/iam-apply.tf](../../00-setup/github-oidc/terraform/iam-apply.tf). *Seen in lessons 6 and 10.*

##### Part A — The program as a plain Linux service, on my machine (free)

Keep these checks local. Build and run the binary, check the service unit, and parse the setup script. Test the actual instance setup after deploying in Part D.

- [ ] **1. Build the program as a plain binary.**

  - Update `golang/build.sh` to build `cmd/recommendations` into `build/server/recommendations`.
  - Use `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`, matching the planned EC2 instances.
  - Keep the existing Go-version selection and reproducible-build flags.
  - Keep this program out of the Lambda build loop; the Lambda outputs remain `build/<function>/bootstrap`.

  **Why:** the EC2 instance will run the Go executable directly. A static binary includes the Go runtime and needs no Go installation on the instance.

  **Check:** from `golang/`, run `./build.sh`, then `file build/server/recommendations` and confirm it reports a statically linked x86-64 executable. Run `PRODUCTS_TABLE=none AWS_REGION=eu-west-1 ./build/server/recommendations`; in another terminal, `curl localhost:8000/health` returns `{"status":"ok"}`. Stop it with Ctrl+C.

  *File:* `golang/build.sh`. *Seen in lesson 10:* the existing Go server.

- [ ] **2. Write the systemd service unit.**

  - Add `terraform/modules/recommendations-ec2/templates/recommendations.service`.
  - Run `/opt/recommendations/recommendations` as the dedicated user `recommendations`.
  - Set `PRODUCTS_TABLE`, `PORT=8000` and `AWS_REGION=eu-west-1`; fill the table name from Terraform when rendering the unit.
  - Set `Restart=always` and `RestartSec=3`.
  - Use `Wants=network-online.target` and `After=network-online.target` to order startup after the network.
  - Add `WantedBy=multi-user.target` so the unit can be enabled for boot.

  **Why:** systemd starts the server at boot and waits three seconds before attempting a restart after it exits. On stop, it sends `SIGTERM`, which the server already handles from lesson 10. Set the region explicitly because the [Go SDK has no default region](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-gosdk.html).

  **Check:** prepare a temporary local copy with a sample table name and `ExecStart` pointing to the absolute path of step 1's built binary, then run `systemd-analyze verify` on that copy. It checks executable paths as well as unit settings; the production `/opt/...` path will be created on EC2. Keep the repository's unit configured for that production path. See [unit verification](https://www.freedesktop.org/software/systemd/man/latest/systemd-analyze.html).

  *File:* `terraform/modules/recommendations-ec2/templates/recommendations.service`. *New:* systemd.

- [ ] **3. Write the user data script.**

  - Add `terraform/modules/recommendations-ec2/templates/user-data.sh.tftpl`.
  - Create the `recommendations` system user without sudo access and create `/opt/recommendations`.
  - Download the selected binary from `s3://<bucket>/recommendations/<version>/recommendations` with the AWS CLI, using `eu-west-1`.
  - Save it as `/opt/recommendations/recommendations` and make it executable.
  - Install step 2's rendered unit as `/etc/systemd/system/recommendations.service`.
  - Run `systemctl daemon-reload`, then `systemctl enable --now recommendations` to start it now and on later boots.
  - Use Terraform's `templatefile` to fill the bucket, binary version and unit settings, including the product table name.

  **Why:** each new instance performs the same setup, including replacements and extra instances added by scaling. By default, user data runs as root on the first boot. Its output goes to `/var/log/cloud-init-output.log`; systemd handles subsequent server starts. See [EC2 user data](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/user-data.html).

  **Check:** render the templates with sample values and save the script as `/tmp/recommendations-user-data.sh`. Run `bash -n /tmp/recommendations-user-data.sh` to check its shell syntax without executing the setup. Confirm the rendered unit has the intended table, region and binary path. The live startup check comes in Part D.

  *File:* `terraform/modules/recommendations-ec2/templates/user-data.sh.tftpl`. *New:* user data.

##### Part B — A shelf for the binary

Use the existing `terraform/registry/` setup from lesson 10. Before local commands, run `export AWS_PROFILE=developer` and `aws login --profile developer`.

- [ ] **4. Add the artifacts bucket.**

  - Add `terraform/registry/s3.tf` alongside the ECR configuration, using the registry's existing state.
  - Create `aws-hands-on-06-artifacts-<account-id>`, deriving the account ID in Terraform.
  - Enable all four S3 Block Public Access settings.
  - Output the bucket name in `terraform/registry/outputs.tf`.
  - Keep release binaries between sessions, without an age-based lifecycle rule that could delete a release still in use.
  - Run `terraform plan` from `terraform/registry/`, review it, then apply the change manually.

  **Why:** the bucket must exist before uploading a binary. Separate registry state keeps it available after the main stack is destroyed, as with ECR in lesson 10. A replacement instance downloads its binary when it boots, so the selected release must remain available even after a long break.

  Stored binaries continue to incur [S3 storage charges](https://aws.amazon.com/s3/pricing/), based on their size and how many releases are retained.

  **Check (mine):** the plan adds the bucket and public-access block, keeping the existing ECR resources. After applying, the bucket-name output is present and all four public-access blocks are enabled.

  *Files:* `terraform/registry/s3.tf`, `terraform/registry/outputs.tf`. *Seen in lesson 6:* an S3 bucket.

- [ ] **5. Build and upload a binary manually.**

  - Add `scripts/push-recommendations-binary.sh`.
  - Derive the account ID with `aws sts get-caller-identity` and use it to form step 4's bucket name.
  - Run `golang/build.sh` and use its `golang/build/server/recommendations` output.
  - Choose a unique release version, `local-<date-time>`.
  - Upload the binary with `aws s3 cp` to `s3://<bucket>/recommendations/<version>/recommendations`, using `eu-west-1`.
  - Print the version and full S3 path after the upload succeeds. Use that version for `recommendations_binary_version` in the later deployment steps.

  **Why:** the binary must be uploaded before an instance can start it. A separate object key for each release lets the launch template select the same version for the first instance and later replacements.

  **Check:** from the tutorial root, run `./scripts/push-recommendations-binary.sh`. Use `aws s3 ls` on the printed S3 path and confirm the uploaded `recommendations` object is listed. A second run uses a new version path and keeps the previous release available.

  *File:* `scripts/push-recommendations-binary.sh`. *Seen in lesson 10:* a manual release-upload script.

##### Part C — The module, the instance's identity and firewall

Run the checks from `terraform/`:

- **This part:** `terraform plan -var='recommendations_platform=ec2'`.
- **Step 8a onwards:** `terraform plan -var='recommendations_platform=ec2' -var='recommendations_binary_version=test'`.

Use `test` only as a plan placeholder; deployment needs a version uploaded in Part B. Plans include earlier pending changes. Before deploying EC2, switch the running platform through `none` or destroy the previous stack, as agreed in lesson 10.

File names below are inside `terraform/modules/recommendations-ec2/` unless a full path is given.

- [ ] **6a. Add the empty EC2 module.**

  - Use the module folder whose `templates/` directory was added in Part A.
  - Add `variables.tf` and an empty `outputs.tf`.
  - Declare inputs for the name prefix, VPC ID, private subnet IDs, table name and ARN, artifacts bucket name and ARN, and ALB ARN and security group ID.
  - Declare `binary_version` with an empty default; connect the main stack's version variable in step 8a.
  - In `terraform/recommendations.tf`, add `module "recommendations_ec2"` with `source = "./modules/recommendations-ec2"` and `count = var.recommendations_platform == "ec2" ? 1 : 0`.
  - In that same main-stack file, look up the existing artifacts bucket with an S3 bucket data source only when EC2 is selected. Derive its name as in Part B and pass its name and ARN to the module.
  - Pass the other inputs from the existing main-stack resources.
  - Make the module depend on the NAT route, so new instances have their outbound route ready before running user data.

  **Why:** the switch selects the EC2 module as one group of resources. The bucket lookup reads information from AWS while the separate registry setup keeps ownership of the bucket. *Recap from lesson 10:* modules take inputs, and `count` selects which platform is built.

  **Check:** run `terraform init`, then this part's plan command. The plan includes the shared NAT and ALB; the EC2 module adds no managed resources yet, and the Fargate module is unselected.

  *Files:* `variables.tf`, `outputs.tf`, `terraform/recommendations.tf`. *Seen in lesson 10.*

- [ ] **6b. Add the instance role and profile.**

  - Create the role `aws-hands-on-06-dev-recommendations-ec2`, trusting `ec2.amazonaws.com`.
  - Attach AWS's `AmazonSSMManagedInstanceCore` policy for the Systems Manager agent.
  - Add the application's and startup script's permissions:

    | Action | Resource | Used for |
    |---|---|---|
    | `s3:GetObject` | `<artifacts-bucket-arn>/recommendations/*` | Download the selected binary at boot. |
    | `dynamodb:GetItem` | Products table ARN | Read the requested product. |
    | `dynamodb:Query` | `<table-arn>/index/category-index` | Find products in the same category. |

  - Create an instance profile containing this role, using the `aws-hands-on-` name prefix.

  **Why:** EC2 receives its IAM role through an **instance profile**. The startup script, agent and Go SDK use temporary role credentials instead of stored AWS keys. See [instance profiles](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_switch-role-ec2_instance-profiles.html) and [the Systems Manager policy](https://docs.aws.amazon.com/aws-managed-policy/latest/reference/AmazonSSMManagedInstanceCore.html).

  **Check:** the plan shows the role, its policies and the instance profile. Confirm the EC2 trust policy, the S3 prefix restriction, and DynamoDB reads scoped to the table and category index.

  *File:* `iam.tf`. *New:* instance profiles.

- [ ] **7. Add the instances' security group.**

  - Allow incoming TCP traffic on port **8000** only from the ALB's security group.
  - Allow outbound IPv4 traffic from the instances.
  - Keep inbound port **22** closed; use Session Manager for administration.
  - Add the ALB's outbound rule: TCP port **8000** to the instances' security group.

  **Why:** requests reach the program through the ALB. The Systems Manager agent makes outbound HTTPS connections through the NAT gateway, so it needs no inbound administration port. *Recap from lesson 10:* reference security groups because instance addresses can change. See [ALB security-group rules](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-update-security-groups.html).

  **Check:** the plan shows the instance group and its rules, plus the ALB's outbound port-8000 rule. Confirm that the only inbound rule allows port 8000 from the ALB group.

  *File:* `security_groups.tf`. *Seen in lesson 10.*

##### Part D — One instance first, to look inside

Use Part C's plan command with `recommendations_binary_version=test` for steps 8a–9. Deploy in step 10 with a version uploaded in Part B. Inspect the server through Session Manager and `localhost`; connecting it to the ALB comes in Part E.

File names below are inside `terraform/modules/recommendations-ec2/` unless a full path is given.

- [ ] **8a. Add the launch template.**

  - Add the main stack's `recommendations_binary_version` variable, defaulting to empty.
  - Validate that it contains a non-empty version whenever `recommendations_platform` is `ec2`.
  - Pass it into the module's `binary_version` input, declared in step 6a.
  - Read the standard Amazon Linux 2023 x86-64 AMI ID from `/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64` with an SSM parameter data source.
  - Define the launch template with these settings:

    | Setting | Value |
    |---|---|
    | AMI | The ID read from AWS's public parameter |
    | Instance type | `t3.micro` |
    | Instance profile | Step 6b's profile |
    | Network access | Step 7's security group, with public IP assignment disabled |
    | User data | Part A's rendered unit and setup script, with the selected bucket, binary version and table |
    | SSH key pair | None |

  - Base64-encode the rendered user data for the launch template.

  **Why:** the launch template is the recipe for each new instance. Registering changes creates a new template version, similar to a task definition revision in lesson 10. Requiring a binary version catches a missing release choice before deployment. See [AL2023's AMI parameters](https://docs.aws.amazon.com/linux/al2023/ug/ec2.html).

  **Check:** an EC2 plan without a binary version fails validation. With `recommendations_binary_version=test`, the plan shows the launch template with the expected AMI, profile, security group and user data. The default `none` requires no binary version.

  *Files:* `ec2.tf`, `terraform/variables.tf`, `terraform/recommendations.tf`. *New:* launch templates, AMIs.

- [ ] **8b. Set standard CPU credits.**

  - Set `credit_specification` to `standard` in the launch template.

  **Why:** a T3 instance spends CPU credits to burst above its baseline. In standard mode, performance gradually returns towards the baseline as credits run low. Unlimited mode can incur surplus-credit charges. See [standard mode](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-performance-instances-standard-mode.html).

  **Check:** the plan shows `cpu_credits = "standard"` in the launch template.

  *File:* `ec2.tf`. *New:* CPU credits.

- [ ] **9. Add an Auto Scaling group of one.**

  - Create the group with minimum, maximum and desired capacity all set to **1**.
  - Use step 8a's launch template ID and current version number. Supply both private subnet IDs; the group chooses where to launch the single instance.
  - Use EC2 health checks at this stage, leaving the group unattached to an ALB target group until Part E.
  - Make the group wait for the instance role's policy attachments before launching.
  - Output the instance security group ID from the module.
  - In `terraform/recommendations.tf`, add an inbound HTTPS rule on lesson 7's SSM endpoint security group, allowing port **443** from the instance group. Create this rule only when `ec2` is selected.

  **Why:** start with one instance to inspect the setup while already using the group that will manage later replacements. Lesson 7's private DNS sends SSM API calls to its interface endpoint, so that endpoint must allow the new EC2 group as well as the Lambdas. See [Systems Manager endpoint access](https://docs.aws.amazon.com/systems-manager/latest/userguide/setup-create-vpc.html).

  **Check:** the plan shows a group requesting exactly one private instance, using EC2 health checks, plus the endpoint rule allowing HTTPS from the instance group. Review the policy-attachment dependencies before applying.

  *Files:* `ec2.tf`, `outputs.tf`, `terraform/recommendations.tf`. *New:* Auto Scaling groups. *Recap:* lesson 7's endpoint access rules.

- [ ] **10. Deploy and inspect the instance.**

  - Use `export AWS_PROFILE=developer` and `aws login --profile developer` locally.
  - Choose a binary version uploaded by Part B's script. From `golang/`, run `./build.sh` before applying the main stack.
  - From `terraform/`, run `terraform plan -var='recommendations_platform=ec2' -var='recommendations_binary_version=<uploaded-version>'`, replacing the placeholder with the selected version.
  - Review the plan, then run `terraform apply` with the same two variable values.
  - Run `../scripts/seed-products.sh` from `terraform/` to populate the new products table.
  - Find the group's instance in the console and wait until it is available in Session Manager.
  - Connect through the browser first. Then install the local [Session Manager plugin](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html) if needed and connect with `aws ssm start-session --target '<instance-id>' --region eu-west-1 --profile developer`.
  - Inside the instance's session, run:

    ```bash
    sudo systemctl status recommendations --no-pager
    curl -fsS localhost:8000/health
    curl -fsS localhost:8000/recommendations/prod_001
    sudo journalctl -u recommendations --no-pager -n 50
    sudo tail -n 50 /var/log/cloud-init-output.log
    ```

  **Why:** inspect what user data installed and what systemd is running on the private instance. The health request checks the server; the recommendations request also checks the table, region and instance-role permissions.

  **Check (mine):** one instance is running without a public IP, both browser and CLI sessions work, the service is active, `/health` returns `{"status":"ok"}`, and `prod_001` gets `prod_002`. The journal shows request logs and the cloud-init log shows successful setup.

  *New:* Session Manager.

- [ ] **11. Compare a crash with a deliberate stop.**

  - Run these checks inside the instance's Session Manager shell.
  - Record the running process ID with `systemctl show recommendations -p MainPID --value`.
  - Kill the service's process with `sudo systemctl kill --signal=SIGKILL recommendations`.
  - Follow `sudo journalctl -fu recommendations` and confirm systemd attempts a restart after its three-second delay. Leave the log view with Ctrl+C, then check that the process ID changes and `/health` works again.
  - Run `sudo systemctl stop recommendations` and confirm the service stays inactive instead of restarting.
  - Finish with `sudo systemctl start recommendations` and confirm `/health` returns 200 again.

  **Why:** systemd restarts a crashed process, while an explicit stop leaves the service stopped even with `Restart=always`. These checks use the same instance; Part E tests replacement of an unhealthy instance.

  **Check (mine):** a crash produces a new process ID on the same instance, a deliberate stop stays stopped, and starting the service again restores a healthy response.

##### Part E — Behind the load balancer, and healing by replacement

Use Part C's EC2 plan command with a binary version. File names below are inside `terraform/modules/recommendations-ec2/`. Deploy and run the recovery check in step 15.

- [ ] **12. Add the instance target group.**

  - Create an HTTP target group on port **8000** with target type **`instance`**.
  - Use the course's health-check settings and the shorter draining period from lesson 10:

    | Setting | Value |
    |---|---|
    | Health-check path and expected status | `/health`, **200** |
    | Check interval | **30 seconds** |
    | Healthy threshold | **2** consecutive successes when recovering an unhealthy target |
    | Unhealthy threshold | **3** consecutive failures |
    | Deregistration delay | **30 seconds** |

  **Why:** register EC2 instance IDs as targets; lesson 10 registered Fargate task IPs. The thresholds let the ALB detect repeated failures and recovery. Newly registered targets can become healthy after their first successful check. See [ALB health checks](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html).

  **Check:** the plan shows an instance target group on port 8000 with the listed health-check and draining settings.

  *File:* `alb.tf`. *Seen in lesson 10.*

- [ ] **13. Add the EC2 module's listener.**

  - Add an HTTP listener on port **80** using the shared ALB ARN passed into the module.
  - Forward requests to step 12's target group.
  - Reuse the main stack's `recommendations_url` output and lesson 10's end-to-end tests.

  **Why:** each platform module supplies its own listener and target group behind the shared ALB configuration. Clients continue using the same output name and route paths.

  *Recap from lesson 10:* when changing platforms, switch through `none` or destroy first. Recreating the ALB can change its DNS name, so read the current URL after deploying.

  **Check:** the plan shows a port-80 listener forwarding to the EC2 target group, with the Fargate module unselected.

  *File:* `alb.tf`. *Seen in lesson 10.*

- [ ] **14. Run two instances and enable application health checks.**

  - Set the group's minimum and desired capacity to **2**, and maximum to **4**.
  - Keep both private subnets so the group can spread instances across the two zones.
  - Attach step 12's target group through `target_group_arns`.
  - Set `health_check_type = "ELB"` so the group also acts on ALB health-check failures.
  - Set `health_check_grace_period` long enough for user data and server startup, using the startup logs inspected in step 10.
  - Keep the existing policy-attachment dependencies and add the listener to the group's `depends_on` list.

  **Why:** the group can now replace an instance whose HTTP server stays unhealthy, in addition to replacing instances that fail EC2 checks. The grace period gives a new instance time to finish setup before failed application checks trigger replacement. See [the health-check grace period](https://docs.aws.amazon.com/autoscaling/ec2/userguide/health-check-grace-period.html).

  **Check:** the plan shows minimum 2, desired 2 and maximum 4, the target-group attachment, ELB health checks and the startup grace period. Review the listener dependency in the configuration.

  *File:* `ec2.tf`. *New:* ELB health checks for an Auto Scaling group.

- [ ] **15. Observe replacement of an unhealthy instance.**

  - From `golang/`, run `./build.sh` before applying.
  - From `terraform/`, plan and apply with `recommendations_platform=ec2` and the uploaded binary version used in Part D.
  - Run `../scripts/seed-products.sh`, then set `RECOMMENDATIONS_URL=$(terraform output -raw recommendations_url)`.
  - Check `/health` and `/recommendations/prod_001` through that URL; confirm `prod_001` gets `prod_002`.
  - Wait until both targets are healthy, one instance is running in each zone, and their startup grace periods have elapsed.
  - In the same local terminal, repeat requests and display their status:

    ```bash
    while true; do
      curl -sS --max-time 5 -o /dev/null -w 'HTTP %{http_code}\n' "$RECOMMENDATIONS_URL/recommendations/prod_001"
      sleep 1
    done
    ```

  - Connect to one instance with Session Manager and run `sudo systemctl stop recommendations` inside its session.
  - Watch that target become unhealthy and the Auto Scaling group's activity history show its replacement.
  - Confirm the new instance runs its setup, starts the server and becomes a healthy target.
  - Record any failed requests during detection and confirm responses return to 200 as the ALB uses the healthy target. Stop the loop with Ctrl+C after recovery.

  **Why:** a deliberate service stop stays stopped, as checked in Part D. The ALB detects the failed server, and the Auto Scaling group replaces its instance. Requests can fail while the stopped target is still considered healthy; detection and replacement take time.

  **Check (mine):** the activity history shows replacement of the stopped instance, a new instance ID becomes healthy, and the group returns to two running instances and two healthy targets. The request loop returns to steady 200 responses, with any failures during detection recorded.

##### Part F — Scaling and new versions

Use Part C's EC2 plan command while configuring these steps. Manual applies need an uploaded binary version and rebuilt binaries, as in Part D. Terraform file names below are inside `terraform/modules/recommendations-ec2/`.

- [ ] **16. Add CPU target tracking.**

  - Add a target-tracking scaling policy using `ASGAverageCPUUtilization` with a target of **70%**, following the course's example.
  - Allow scale-out and scale-in within the group's minimum of **2** and maximum of **4**.
  - Set `default_instance_warmup` using the startup time observed in Part D, so new instances have time to settle before contributing to the scaling metric.
  - Add `lifecycle { ignore_changes = [desired_capacity] }` to the group, keeping `desired_capacity = 2` as its initial setting.
  - Let Auto Scaling create and manage the policy's CloudWatch alarms.

  **Why:** target tracking adjusts the desired count to move average CPU towards the target. Terraform sets the initial count, then leaves later count changes to the scaling policy. This prevents a later apply from resetting an autoscaled group to two. See [target tracking](https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html) and [Terraform's `ignore_changes`](https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle#ignore_changes).

  **Check:** the plan adds the 70% target-tracking policy and the group's warmup setting. Review `ignore_changes` in the configuration. After applying, the policy's scale-out and scale-in alarms are visible in CloudWatch.

  *Optional:* run a short, bounded load test and inspect CPU, `CPUCreditBalance` and the group's scaling activity. Standard-mode T3 instances need credits to sustain a burst, so a short test may not sustain the 70% target long enough to trigger scaling. See [CPU credits](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html).

  *File:* `ec2.tf`. *New:* target tracking, sharing control of `desired_capacity`.

- [ ] **17. Deploy a new binary with an instance refresh.**

  - Add an `instance_refresh` block to the group with strategy **`Rolling`**.
  - Set `min_healthy_percentage = 50` and `max_healthy_percentage = 100`; at a desired count of two, this allows one instance to be replaced at a time.
  - Use the group's startup warmup from step 16.
  - Keep the group referencing the launch template's current numeric version, as in step 9, so a version change triggers the refresh.
  - Make one small visible response change in the recommendations handler and update its unit tests.
  - Run `go test -tags unit ./...` from `golang/`.
  - Run step 5's upload script, which rebuilds the binaries and uploads the server under a new version path. Keep the printed version.
  - From `terraform/`, plan with `recommendations_platform=ec2` and that new `recommendations_binary_version`; confirm the launch template and the group's version reference change.
  - In another local terminal, read `recommendations_url` from Terraform and start Part E's request loop.
  - Apply with the reviewed platform and binary version, then watch the group's **Instance refresh** tab as old instances are replaced.
  - Wait for the refresh to report **Successful** and the targets to be healthy, then confirm the response change and stop the loop with Ctrl+C.

  **Why:** a new launch template version changes how future instances start. The refresh also replaces the existing instances so they run the selected binary. This is the EC2 version of lesson 10's rolling deployment. See [instance refresh](https://docs.aws.amazon.com/autoscaling/ec2/userguide/instance-refresh-overview.html).

  Terraform starts the refresh but [does not wait for it to finish](https://github.com/hashicorp/terraform-provider-aws/blob/main/website/docs/r/autoscaling_group.html.markdown). Keep watching the refresh after apply completes.

  **Check (mine):** the refresh succeeds, all running group instances use the new launch template version, the response change appears, and the request loop records no failed requests during the rollout. The group is healthy at its current desired count.

  *Files:* `ec2.tf`, `golang/internal/api/recommendation_handler.go`, `golang/internal/api/recommendation_handler_test.go`. *New:* instance refresh.

##### Part G — The apply button does it all

Extend `.github/workflows/06-online_store_product_catalog_api.yaml` from lesson 10. Keep the existing test job, OIDC roles and manual apply/destroy actions on `main`.

- [ ] **18a. Pass the binary version through the workflow.**

  - Pass `github.sha` as `recommendations_binary_version` for EC2. Keep the numbered ECR image lookup from 22f for Fargate plans and applies.
  - On a matching push, run separate plans for `fargate` and `ec2`, with clear step names so both configurations are checked.
  - On a manual apply, plan and apply only the selected platform.
  - Make the destroy job pass `-var='recommendations_platform=none'` explicitly, without requiring a release version.

  **Why:** EC2 uses the workflow commit and Fargate uses the latest published image. They can come from different commits. Explicitly selecting `none` for destroy keeps it independent of the default chosen in step 21. Destroy still removes the main stack's managed resources from state; the registry has its own state.

  **Check:** a matching push produces green Fargate and EC2 plans. A manual run plans the selected platform, and the destroy command explicitly selects `none`.

  *File:* the workflow. *Seen in lesson 10.*

- [ ] **18b. Upload the EC2 binary in the apply job.**

  - Keep `./build.sh` before apply; it now builds the server binary as well as the Lambdas.
  - After assuming the existing apply role, run the binary-upload steps only when `inputs.recommendations_platform == 'ec2'`.
  - Use the artifacts bucket from Part B and the key `recommendations/<github.sha>/recommendations`.
  - Check that key with `aws s3api head-object`. Reuse the release if it exists; upload only when it is missing, and fail on other lookup errors.
  - From the tutorial root, upload `golang/build/server/recommendations` with `aws s3 cp`, using `eu-west-1`.
  - Apply with `recommendations_platform=ec2` and the same commit SHA as `recommendations_binary_version`.
  - Keep the existing seed step after apply.

  **Why:** an instance must be able to download its selected binary when it boots. Keeping an existing commit's object also lets the same release be deployed again without changing what later replacements download. See [S3 object lookup](https://docs.aws.amazon.com/cli/latest/reference/s3api/head-object.html).

  **Check:** an EC2 apply uploads or reuses the expected S3 object and uses that version in Terraform. Repeating the same commit reuses the object. Fargate and `none` skip the EC2 upload steps.

  *File:* the workflow. *Seen in lesson 10:* preparing the release before apply.

- [ ] **19. Wait for the EC2 rollout, then reuse the end-to-end tests.**

  - Output the Auto Scaling group name, expected launch template version and target group ARN from the EC2 module, then expose them through the main stack for the workflow.
  - For an EC2 deployment, wait for its instance refresh to succeed when a refresh was started. On a first deployment or unchanged release, check the running instances directly.
  - Confirm the group's instances at its current desired capacity are in service, use the expected launch template version, and are healthy targets in the ALB.
  - Give this workflow wait a **15-minute timeout** and fail the job if the deployment fails or does not become ready.
  - Pass `RECOMMENDATIONS_URL` from Terraform alongside `API_URL`, requiring a non-empty recommendations URL for either `ec2` or `fargate`.
  - After the deployment is ready and the products are seeded, run the existing tests from `golang/` with `go test -tags e2e ./... -v`.
  - Reuse lesson 10's `/health` and recommendations tests unchanged. At `none`, skip only the recommendations tests, as before.

  **Why:** apply can finish while an EC2 refresh is still running. Waiting for the expected version and healthy targets makes the tests check the deployed release. The same HTTP tests work for both platforms. Use the AWS CLI's [refresh status](https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-instance-refreshes.html), [group instances](https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html) and [target health](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html) reads.

  **Check:** a fresh EC2 apply and an updated release both wait for readiness, then run the recommendations tests successfully. Their log shows tests running rather than skipped. An unchanged release can be applied again, and `none` still runs the product API tests while skipping recommendations.

  *Files:* `terraform/modules/recommendations-ec2/outputs.tf`, `terraform/outputs.tf`, the workflow. *Seen in lesson 5:* end-to-end tests. *Recap from Part F:* refresh completion.

- [ ] **20. Write notes and clean up.**

  - Add lesson 11 to the README: what I built and what tripped me up.
  - Write `docs/notes/11-1-ec2.md`, comparing Lambda, Fargate and EC2: what AWS managed and what I configured for each.
  - Run the **destroy** workflow at the end of the session.
  - Keep the artifacts bucket, release binaries and ECR repository in the separate registry setup.

  **Check (mine):** the destroy workflow completes and the registry's bucket, binaries and images remain available.

- [ ] **21. Choose the default platform.**

  - After trying both platforms, choose `fargate` or `ec2`, or keep `none` and select a platform for each deployment.
  - Set the same default in `terraform/variables.tf` and the workflow's platform input.
  - Record my choice and reason in the README.
  - Keep both modules available through the switch, with release versions still required for the selected platform.
  - Keep the destroy job's explicit `none` from step 18a.

  **Why:** choose a convenient starting point after comparing both platforms, while keeping the other available for later learning.

  **Check (mine):** both defaults match the chosen value, the README explains the choice, and destroy still explicitly selects `none`.

  *Files:* `terraform/variables.tf`, the workflow, `README.md`.

Not built, and why (proposed 2026-10-10):

- **Both platforms running together on ports 80 and 8080:** use the agreed one-platform-at-a-time switch (2026-10-11). Compare them across separate sessions and in the notes.
- **SSH, key pairs and a bastion host:** use Session Manager, following choice 4.
- **EC2 Instance Connect and the serial console:** the course lists them; this build uses Session Manager.
- **VS Code Remote-SSH and server-side `git pull` or `rsync` deployments:** publish releases and deploy through CI, following the course's production guidance.
- **Python, Gunicorn, virtual environments and build tools on instances:** download the prebuilt Go binary.
- **A custom AMI containing the program:** use the Amazon Linux 2023 AMI and download the selected binary at boot. The course mentions prebuilt application AMIs as a production option.
- **Step and scheduled scaling:** practise target tracking with the course's 70% CPU example.
- **Savings Plans and Reserved Instances:** leave longer-term compute commitments outside this session-based learning stack.
- **Instance logs in CloudWatch:** read the journal through Session Manager here. Forwarding logs with the CloudWatch agent is listed under "After the course".
- **Session Manager session logging:** leave this audit configuration under "After the course".
- **HTTPS on the ALB:** already listed under "After the course" from lesson 10.

### Lesson 12 — Integration and advanced testing

Build on 06's existing tests, add checks to CI, then use a load test to investigate performance.

The course has one module with two lessons:

- **Integration Testing:** mocks and local services (`unittest.mock`, moto, LocalStack and SAM Local), external API calls, time, environment variables, event-driven flows and end-to-end workflows.
- **Advanced Testing:** deployment checks, AI-assisted tests and performance testing.

Course reference: [Integration and Advanced Testing](../../aws-skill-builder/training/aws_developer/12-integration_and_advanced_testing/).

**Scope and steps proposed, 2026-10-11; not agreed yet.**

Work one small step at a time. Reuse the testing already built and agree the three tool and workflow choices below before starting.

#### Why this lesson is small

Lessons 5 and 6 already cover much of the course:

| Course idea | Already in 06 |
|---|---|
| Test against local services | DynamoDB Local and a Valkey container in CI. DynamoDB Local matches the course's first approach. |
| Configure test endpoints separately | Integration tests read `DYNAMODB_ENDPOINT` and `VALKEY_ENDPOINT`. |
| Use placeholder AWS credentials for local tests | The DynamoDB integration tests explicitly supply local credentials. |
| Check the side effect as well as the response | Integration tests read the saved item back from the table. |
| Poll for asynchronous results | The end-to-end tests use `waitForImageKey`. |
| Check the deployed workflow | The apply job runs end-to-end tests after deployment and seeding. |
| Test errors that local services may not reproduce | `TestFailReturns503WhenUnavailable` checks the 503 response. |
| Replace a slow table scan with an index query | Category searches use `category-index`. |

#### What this lesson adds

- **Part A — Terraform checks:** add a linter and security scanner to the plan job, mapping the course's cfn-lint and cfn-nag to Terraform tools.
- **Part B — A coverage floor:** measure current unit-test coverage, choose a minimum, and fail CI when coverage falls below it. This matches the course's `--cov-fail-under` idea.
- **Part C — A load test:** measure a baseline, increase the load within chosen limits, and investigate the slowest part.
- **Tracing for Part C:** enable X-Ray on API Gateway and Lambda, then read the same test run through metrics, logs and traces, as in the course's performance discussion.

Start with AWS-managed API Gateway and Lambda trace information, without changing the Go code. Tracing individual DynamoDB and cache calls inside the program stays with phase 6's OpenTelemetry work. See [Lambda tracing](https://docs.aws.amazon.com/lambda/latest/dg/services-xray.html) and [API Gateway tracing](https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-xray.html).

**Where to configure and read each tool:**

| Tool | Configuration for 06 | Where to read the results |
|---|---|---|
| **Load-test tool (k6 proposed)** | A local script, added in Part C | Terminal summary: request latency and failures, grouped by route |
| **CloudWatch metrics** | Use the standard Lambda and API Gateway metrics | Console graphs and percentiles |
| **Logs Insights** | Use application logs; Part A also brings Lambda log groups and retention under Terraform | Console queries, recorded in [logs-insights.md](./logs-insights.md) |
| **X-Ray** | Try one Lambda in the console in step 7, then configure tracing in Terraform in steps 8a–8b | The trace map and individual request timelines in CloudWatch |

**Event-driven checks stay with lessons 8 and 9:** a broken message reaching the DLQ, an EventBridge pattern test, and a broken Firehose record reaching `errors/`. Review and agree these follow-ups with the steps that build their queues and streams.

**Cost:** CI checks use the repository's [GitHub Actions allowance](https://docs.github.com/en/billing/concepts/product-billing/github-actions). Applying infrastructure fixes and running Part C uses AWS resources; stack runtime, requests, logs and traces can incur charges. Set the test duration and load limits before running it. AWS currently includes the first **100,000 recorded X-Ray traces per month** free; see [CloudWatch and X-Ray pricing](https://aws.amazon.com/cloudwatch/pricing/).

For the catalog API load test, select `recommendations_platform=none`. Enable a recommendations platform only for the optional comparison later in Part C. Destroy the main stack at the end of each session.

#### Three choices to agree

1. **The load-test tool. Recommended: k6.**

   - Use its JavaScript script to model the request mix and its thresholds to make a run pass or fail.
   - Choose and pin the version before installing it locally.
   - Alternatives: the course's Python-based Locust, or Vegeta for HTTP load testing in Go.

   See [k6 thresholds](https://grafana.com/docs/k6/latest/using-k6/thresholds/), [Locust](https://docs.locust.io/en/stable/writing-a-locustfile.html) and [Vegeta](https://github.com/tsenart/vegeta).

2. **The security scanner. Recommended: Checkov.**

   - Install its CLI with `pip` at a pinned version and run it in the plan job.
   - Review its findings and record reasons for any skipped checks.
   - Alternative: Trivy's Terraform misconfiguration checks.
   - Use tflint alongside either scanner for Terraform linting.

   See [Checkov](https://www.checkov.io/2.Basics/CLI%20Command%20Reference.html), [Trivy](https://github.com/aquasecurity/trivy) and [tflint](https://github.com/terraform-linters/tflint).

3. **Where to run the load test. Recommended: manually, from my machine.**

   - Watch the measurements during the run and record the baseline and stress results.
   - Alternative: add a `load-test` workflow action once a baseline and useful comparison limits are established.

##### Part A — Checks on the Terraform, in the plan job

Run the tool commands from `terraform/`, covering the main stack, local modules and registry configuration. Start by reporting findings, then enable failing checks after reviewing and fixing them.

- [ ] **1a. Add TFLint in report-only mode.**

  - Add `terraform/.tflint.hcl` with the AWS plugin and the bundled Terraform ruleset's `recommended` preset.
  - Pin the TFLint release and AWS plugin version; the bundled Terraform ruleset comes with the pinned TFLint release.
  - In the plan job, keep Terraform initialization before linting so module references are initialized.
  - Run `tflint --init` to install the configured plugin.
  - Run `tflint --recursive --config="$(pwd)/.tflint.hcl" --force` to report findings across the Terraform directories without failing on findings yet.

  **Why:** `terraform validate` checks configuration validity. TFLint adds checks for issues such as unused declarations, deprecated syntax and invalid AWS instance types. The absolute configuration path lets recursive runs share the same rules. See [TFLint configuration](https://github.com/terraform-linters/tflint/blob/master/docs/user-guide/config.md).

  **Check:** a matching push runs TFLint, and the plan job's log shows the scanned directories and any findings.

  *Files:* `terraform/.tflint.hcl`, the workflow. *New:* TFLint.

- [ ] **1b. Fix lint findings and enable enforcement.**

  - Review the findings and fix them in small steps.
  - Keep one identical edit across many files together; split unrelated fixes before implementing them.
  - Remove `--force` once the findings are resolved, so later lint findings fail the job.

  **Why:** establish a clean baseline before making linting a required check.

  **Check:** a matching push reports no TFLint findings and the plan job is green.

- [ ] **2a. Add Checkov in report-only mode.**

  - Install Checkov with `pip` at a pinned version in the plan job.
  - Run `checkov --directory . --framework terraform --soft-fail` before the platform plans.
  - Confirm the scan covers the main stack, both recommendations modules and the registry.

  **Why:** this maps the course's cfn-nag checks to Terraform. Checkov examines configuration for issues such as broad IAM permissions, public access and missing security settings. Scanning these files needs no AWS credentials. See [Checkov's CLI options](https://www.checkov.io/2.Basics/CLI%20Command%20Reference.html).

  **Check:** a matching push lists Checkov findings while `--soft-fail` keeps those findings from failing the job.

  *File:* the workflow. *New:* Checkov.

- [ ] **2b. Review findings and the known log-group gap.**

  - Review each finding together and decide whether to fix it or document an exception.
  - Implement each agreed fix as its own small follow-up, splitting it first if it exceeds the plan's file or new-idea limits.
  - Use a short resource-level suppression for an exception affecting one resource. Put scan-wide settings and justified wider deferrals in `terraform/.checkov.yaml`, with a one-line reason for each.
  - Pass that configuration explicitly to the scan with `--config-file .checkov.yaml`.
  - Name the lesson for deferred work, such as phase 4's customer-managed KMS keys. Remove temporary tracing exceptions after step 8a. Check features from earlier lessons before treating them as future work.

  **Known gap, found 2026-10-11:** 06's Lambda log groups are not managed by Terraform. Lambda creates the default groups on invocation, with no retention limit by default, and this stack's destroy leaves them behind.

  - Plan the log-group fix in `terraform/logs.tf` and `terraform/lambda.tf`: one `aws_cloudwatch_log_group` per function using `for_each`, with the existing `/aws/lambda/<function-name>` names and an explicit retention period.
  - Make the functions depend on the log groups, keeping the existing VPC-policy dependency, so the groups exist before invocation.
  - List 06's existing Lambda log groups before the first apply. Import existing groups into the new resources; plan creation for names that do not exist yet.
  - Keep any results needed for the notes before applying retention or destroying the managed groups. Address this gap even if the scanner reports no finding for it.

  **Why:** exceptions need a reason and a clear scope. Managing the log groups also gives their retention and deletion a place in Terraform. See [Checkov suppressions](https://www.checkov.io/2.Basics/Suppressing%20and%20Skipping%20Policies.html) and [Lambda log groups](https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs-loggroups.html).

  **Check (mine):** every finding has an agreed outcome and each fix passes its check. Existing log groups are reconciled with state, and the Terraform plan shows the intended group creation or retention changes. Verify logging and retention after deployment in Part C.

  *Files:* `terraform/.checkov.yaml`; the log-group follow-up uses `terraform/logs.tf` and `terraform/lambda.tf`. Other findings get their own small changes.

- [ ] **2c. Make security findings fail CI and test the check.**

  - Remove `--soft-fail`, keeping the reviewed Checkov configuration.
  - On a test branch I create, add a temporary, valid Terraform security-group rule allowing port **22** from `0.0.0.0/0`.
  - Push the branch myself and confirm Checkov fails the plan job for that SSH rule.
  - Remove the temporary rule and push again; confirm the job returns to green.
  - Remove the test branch myself after the check.

  **Why:** prove the security check blocks a known issue. Keep the existing manual, `main`-only deployment rules while testing it.

  **Check (mine):** the log identifies the open-SSH finding in the red run, and the next run is green after the temporary rule is removed.

  *Seen in the CI interlude:* making a check fail on purpose.

##### Part B — A coverage floor

- [ ] **3. Measure current unit-test coverage.**

  - From `golang/`, run `go test -tags unit -race -coverprofile=cover.out -coverpkg=./... ./...`.
  - Run `go tool cover -func=cover.out` for coverage by function and the overall total.
  - Run `go tool cover -html=cover.out -o cover.html`, then open `cover.html` to inspect the untested statements in red.
  - Record today's package percentages and overall total alongside lesson 5's table; keep its original starting figures for comparison.
  - Reuse `cover.out` and `cover.html` from lesson 5. Both are already in `.gitignore`.

  **Why:** measure before choosing a minimum. Go reports statement coverage; the HTML view helps find gaps, but does not prove every branch or condition was tested. `-coverpkg=./...` also counts code exercised across packages. See [Go's coverage guide](https://go.dev/blog/cover).

  **Check (mine):** review the report and record the current figures. Identify uncovered behavior that needs a useful test, or explain why another test tier covers it.

  *File:* `docs/plan.md`, when recording the results. *Seen in lesson 5:* coverage profiles and the HTML report.

- [ ] **4. Add a minimum coverage check to CI.**

  - Choose a minimum just below the measured total and write the value in the workflow.
  - Add `-coverprofile=cover.out -coverpkg=./...` to the existing unit-test command, keeping `-tags unit`, `-race` and `-v`. Use this run's profile for the check.
  - Add a step after the unit tests that reads the `total` percentage from `go tool cover -func=cover.out` and prints it alongside the minimum.
  - Fail the job if coverage is below the minimum, or if the profile or total cannot be read.
  - On a test branch I create and push, temporarily set the minimum above the measured total to prove the job fails. Restore the agreed minimum and push again to confirm it passes.
  - Raise the minimum deliberately as useful tests improve coverage.

  **Why:** this maps the course's CodeBuild coverage gate to GitHub Actions. A fixed floor blocks coverage below the chosen minimum; drops above it can still pass. Keep testing useful behavior rather than adding tests only to increase the percentage.

  **Check (mine):** the normal minimum passes, the temporary higher minimum fails with a clear message, and restoring the normal value returns the test job to green.

  *File:* `.github/workflows/06-online_store_product_catalog_api.yaml`. *New:* enforcing a minimum coverage percentage in CI.

##### Part C — Load testing with metrics, Logs Insights and X-Ray

Use `recommendations_platform=none` for the catalog tests. Deploy through the apply workflow, or run `./build.sh` from `golang/` before applying manually. Destroy the main stack at the end of each session.

- [ ] **5. Record the limits and choose the test size.**

  - Use the `developer` profile and the deployment Region for the AWS commands.
  - Run `aws lambda get-account-settings` to read the account's regional concurrency quota. Check any reserved concurrency on the target functions too.
  - Run `aws apigateway get-account` to read the account's regional rate and burst limits. Check the stage and method settings for lower limits on this API.
  - Check the deployed timeouts for the catalog handlers. Do not assume every function uses ten seconds: lesson 9 proposes sixty seconds for its transform Lambda.
  - Review DynamoDB capacity settings and the cache's limits, since the requests also use these services.
  - Record the limits, starting user count, maximum user count, run duration and conditions for stopping in `docs/notes/12-1-testing.md`. Start small and leave room for other account activity.

  **Why:** find application limits without immediately exhausting shared AWS quotas. Virtual users are concurrent shoppers, not requests per second; measure the actual request rate during each run. See the CLI references for [Lambda account settings](https://docs.aws.amazon.com/cli/latest/reference/lambda/get-account-settings.html) and [API Gateway account settings](https://docs.aws.amazon.com/cli/latest/reference/apigateway/get-account.html).

  **Check (mine):** the notes contain the observed limits and the chosen test size. *New:* planning a bounded load test.

- [ ] **6. Add the k6 shopper script.**

  - Install the agreed, pinned k6 version locally.
  - Add `scripts/load-test.js`, reading the API URL, product ID and category from environment variables.
  - Use six sequential requests per shopper iteration: three to `GET /products/{id}`, two to `GET /products?category=...`, and one to `GET /products`. Include a short pause between iterations.
  - Check for successful responses and expected product data. Send `X-Traffic-Source: e2e`, matching lesson 9's filter exactly.
  - Tag requests by route and expose their separate results in the summary. Include median (p50), p95 and p99; k6 does not show p99 by default.
  - Select **baseline** for a small, steady user count or **stress** for users added in stages. Keep both within step 5's duration and user limits, and support a one-user, one-iteration smoke run.
  - Set the error threshold below 1%. Choose per-route p95 thresholds after measuring the first baseline in step 9, then keep them fixed for comparisons.

  **Why:** model the course's shopper mix in k6 and compare routes separately. GETs leave product records unchanged, but still produce cache activity, logs and analytics events. Lesson 9's transform drops marked views after they enter Firehose. See [k6 tags](https://grafana.com/docs/k6/latest/using-k6/tags-and-groups/), [thresholds](https://grafana.com/docs/k6/latest/using-k6/thresholds/) and [summary statistics](https://grafana.com/docs/k6/latest/using-k6/k6-options/reference/#summary-trend-stats).

  **Check (mine):** in step 9's deployment session, the smoke run exercises all three routes successfully and reports each route separately.

  *File:* `scripts/load-test.js`. *New:* k6 scenarios and route measurements.

- [ ] **7. Try X-Ray on one Lambda in the console.**

  - Deploy and seed as usual. Confirm Part A's managed Lambda log groups receive logs and have the intended retention period.
  - Note `get_product`'s current tracing setting and its execution role's policies.
  - Open the function in Lambda → Configuration → Monitoring and operations tools, then enable active X-Ray tracing for Lambda service traces.
  - Call `GET /products/prod_001` several times, sending `X-Traffic-Source: e2e`, until a sampled trace appears.
  - In CloudWatch's X-Ray traces area, open the trace map and a trace timeline. Look for initialization on a cold start if one was captured; repeated calls may be warm.
  - Restore the tracing setting and remove only policy additions made by the console for this exercise. Preserve policies that were already present; do not delete AWS-managed policies.
  - Save the trace and log-retention results needed for the notes, then destroy the main stack.

  **Why:** see the switch and trace information before managing them in Terraform. The Lambda console can add execution-role permissions when tracing is enabled, so restore those changes before destroying the Terraform-owned role. See [Lambda tracing and permissions](https://docs.aws.amazon.com/lambda/latest/dg/services-xray.html).

  **Check (mine):** inspect a `get_product` trace, confirm log delivery and retention, and restore the function and role before destroy. *New:* X-Ray.

- [ ] **8a. Manage Lambda tracing in Terraform.**

  - Add `tracing_config { mode = "Active" }` to the shared Lambda resource and any separately defined Lambda resources.
  - Attach AWS's `AWSXRayDaemonWriteAccess` policy once per distinct Lambda execution role with `for_each`. Include roles added by earlier lessons; functions sharing a role share its attachment.
  - Ensure the tracing permission is attached before the functions are invoked, preserving existing dependencies.
  - Run the Terraform plan myself and review the tracing settings and policy attachments.

  **Why:** recreate tracing and its permissions on every deployment. This provides Lambda's service trace information; individual DynamoDB and cache spans still wait for Go instrumentation in phase 6.

  **Check (mine):** the plan enables tracing on every function and creates one attachment per distinct execution role. A destroyed stack shows creation; an existing stack should show configuration updates without replacing functions.

  *Files:* `terraform/lambda.tf`, `terraform/iam.tf`. *Seen in lesson 6:* policy attachments with `for_each`.

- [ ] **8b. Manage API Gateway tracing in Terraform.**

  - Add `xray_tracing_enabled = true` to the REST API stage in `terraform/api_gateway.tf`.
  - Check whether `AWSServiceRoleForAPIGateway` already exists. If it does not, include narrowly scoped permission to create it in the deployment role as a separate setup change.
  - Run the Terraform plan myself and review the stage's tracing setting.

  **Why:** include API Gateway and Lambda in the same sampled request trace. API Gateway creates its service-linked role when active tracing is enabled if the role is absent. See [API Gateway tracing](https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-enabling-xray.html).

  **Check (mine):** the plan enables stage tracing. After deployment in step 9, a sampled trace shows API Gateway → Lambda.

  *File:* `terraform/api_gateway.tf`. If needed, the separate deployment-role change belongs in `00-setup/github-oidc/terraform/iam-apply.tf`.

- [ ] **9. Measure the baseline and read the same run in each tool.**

  - Deploy and seed, then use the current `api_url` output. Complete step 6's smoke check before running **baseline**.
  - Record the run's start and end times, user count, request rate and route mix. Use the same time window when viewing AWS results.
  - Read k6's terminal summary: p50, p95, p99 and failures per route. Choose and record useful p95 thresholds from this first run, then repeat the baseline to check them.
  - In CloudWatch → Metrics, read Lambda `Duration` p99, `Errors`, `Throttles` and concurrent executions, plus API Gateway `Latency` p99 and HTTP error counts. Use sums for error and throttle counts. A handled HTTP 503 may leave Lambda's `Errors` at zero, so compare it with k6 and API Gateway results. See [Lambda metric meanings](https://docs.aws.amazon.com/lambda/latest/dg/monitoring-metrics-types.html).
  - In CloudWatch → Logs Insights, select the target Lambda log groups. Use `docs/logs-insights.md`'s REPORT-line queries to read duration percentiles and cold starts; add `pct(@duration, 99)` to the duration query. Move each query to "Queries I've used" only after running it successfully, recording this step and any corrections.
  - In CloudWatch's X-Ray traces area, read the trace map's service timings and open slow sampled traces. The default API Gateway sampling rule records one request per second and 5% of additional requests; it does not capture every request.
  - Save a results table in `docs/notes/12-1-testing.md`, including the p95 thresholds and references to the queries and traces used.

  **Why:** establish normal behavior before increasing load. k6 shows the caller's experience; metrics, logs and sampled traces help explain it. Their measurements cover different parts of the request, so the numbers need not match exactly.

  **Check (mine):** record the baseline, confirm the chosen thresholds on a repeat run, and inspect API Gateway → Lambda in a trace. Account for cold starts and cache hits or misses when comparing runs.

  *Files:* `scripts/load-test.js`, `docs/logs-insights.md`, `docs/notes/12-1-testing.md`. *Seen in lesson 6:* investigating logs and cache behavior.

- [ ] **10. Increase load and investigate the first limit.**

  - Run **stress** with the same routes and thresholds, increasing users only to the ceiling chosen in step 5.
  - Watch errors, throttles, request rate and latency. Stop at the agreed limits or when there is enough evidence to investigate a problem.
  - Compare slow sampled traces with the matching metrics and logs. Distinguish API Gateway time, Lambda initialization and handler time where visible.
  - Use the cache's `result` and `ms` log fields to compare hits and misses. Record any query used in `docs/logs-insights.md`.
  - Name the slowest operation and the evidence for it. If the chosen load reveals no clear limit, record that result without increasing load indefinitely.

  **Optional comparison:** agree a small script extension for `GET /recommendations/{id}` first; changing only the base URL would leave the catalog paths wrong. Test Fargate and EC2 in separate sessions with the same request pattern, switching through `none`. For EC2, observe target tracking as in lesson 11's step 16; scale-out depends on sustained CPU load and is not guaranteed during a short run. Use ALB and platform metrics for this comparison; steps 8a–8b only trace API Gateway and Lambda.

  **Why:** find the operation that slows down first, then use measurements to explain why.

  **Check (mine):** record the tested ceiling and either the observed limit with its evidence, or that no limit was reached within the test. *Files:* the notes and any queries used; plan the optional script change separately.

- [ ] **11. Agree a useful fix and repeat the test.**

  - If step 10 identifies a worthwhile fix, agree it and split it into small implementation steps before changing code or infrastructure.
  - Repeat the same load pattern with the same thresholds, recording any differences in cache warmth or cold starts.
  - Compare before and after results. If no fix is justified, write down that conclusion with the measurements.

  **Why:** confirm an improvement under the load that exposed the problem.

  **Check (mine):** the notes contain comparable before and after results, or a reason for making no change.

- [ ] **12. Write the lesson notes and clean up.**

  - Add a short lesson 12 entry to the README: what I built and what tripped me up.
  - Finish `docs/notes/12-1-testing.md` with the limits, results and when I would use metrics, Logs Insights or X-Ray.
  - Include the course's testing rules: check the side effect as well as the response, ask whether a test would fail if the integration broke, pin tool versions, and review every generated assertion.
  - Save the needed evidence before destroying, because the managed Lambda log groups are now part of the stack.
  - Destroy the main stack using the normal destroy workflow. Keep lesson 10's separate registry resources as agreed there.

  **Why:** retain the learning and results after the session's infrastructure is gone.

  **Check (mine):** the README and notes are complete, used queries are recorded, and the main stack is destroyed.

  *Files:* `README.md`, `docs/notes/12-1-testing.md`.

#### Not built, and why

Proposed, 2026-10-11:

- **moto, LocalStack and SAM Local:** reuse DynamoDB Local and the Valkey container. Moto also supports Go through its [standalone server mode](https://docs.getmoto.org/en/latest/docs/server_mode.html); it is not Python-only. LocalStack's current container requires an [auth token](https://docs.localstack.cloud/aws/getting-started/auth-token/). Neither adds a needed test environment here.
- **A separate exercise for mocking HTTP, time and environment variables:** no external business HTTP API is planned here. Use Go's `httptest` when one is added, explicit time values for clock-dependent behavior as in lesson 7, and `t.Setenv` for environment configuration.
- **Payment, shipping and checkout tests:** 06 has no orders.
- **Event-driven tests:** keep these proposed follow-ups with lessons 8 and 9, where the queues and streams are introduced.
- **Step Functions execution history:** 06 has no Step Functions workflow.
- **Applying the exact saved plan someone reviewed:** the current apply job makes a fresh plan and applies it. Reviewed-plan promotion and approvals belong to phase 5's dev and prod workflow.
- **Canary deployment with CodeDeploy and rollback on alarms:** defer to phase 5's deployment work and phase 6's alarms.
- **Kiro and a CodeBuild gate:** keep GitHub Actions for the checks and add no editor-specific workflow. Apply the course's advice to review every generated assertion regardless of the tool used.
- **Spike tests and 24-hour endurance tests:** start with the bounded baseline and staged stress runs. Longer tests need a separate duration and cost decision.
- **Individual DynamoDB and cache spans inside Go:** defer instrumentation to phase 6's OpenTelemetry work. AWS recommends [OpenTelemetry for new instrumentation](https://docs.aws.amazon.com/xray/latest/devguide/xray-daemon.html); the X-Ray SDK and daemon are in maintenance mode. Steps 8a–8b configure the managed service tracing.
- **Load testing in CI:** keep it manual under choice 3 until there is a useful baseline and agreed limits.

## Phase 4 — Security

Outline only. Add small steps and checks after reviewing the relevant course lessons.

- Add sign-in and API access control with Cognito.
- Review IAM roles and scope their permissions to the resources each component needs.
- Use Secrets Manager for secrets and KMS where customer-managed encryption keys are needed.
- Add audit logging, including the deferred Session Manager logging decision.

## Phase 5 — Infrastructure & deployment

Outline only. Map the course's AWS CDK and CodePipeline examples to Terraform and GitHub Actions. Keep the course code in `aws-skill-builder/` as reference material.

- Build on the pipeline from the interlude after lesson 4.
- Separate dev and prod, then promote tested releases between them.
- Add review and approval of the exact Terraform plan used for a deployment.
- Plan blue-green deployments and their checks in small steps.

## Phase 6 — Operations

Outline only. Extend lesson 12's measurements into ongoing monitoring.

- Add CloudWatch dashboards and alarms for the API and its dependencies.
- Instrument Go code with OpenTelemetry so X-Ray can show individual dependency calls.
- Revisit deferred monitoring, including cache behavior, Firehose delivery and EC2 application logs.
- Review resource usage and costs, then measure the effect of any changes.

---

## After the course — A showcase frontend (an idea, 2026-10-11)

Build a small browser interface to demonstrate the finished backend: products, photos, uploads and recommendations. Keep it focused on those features, without a cart or checkout.

**Timing agreed, 2026-10-11:** build it after the whole course, including phase 4's Cognito login from the start. Agree the detailed steps before implementing it, then work through them one small step at a time.

**Chosen stack:** Vue 3, TypeScript and Vite, with Vitest and Vue Test Utils for tests and `vue-tsc` for type checks. Put the source in `06-online_store_product_catalog_api/frontend/`.

**Features to demonstrate:**

- **Lessons 3–4:** list products, filter by category using the GSI, open one product, create and update. Show validation messages for 400 responses and explain a 409 conflict when two edits use the same version.
- **Lessons 6 and 8:** display a photo through a presigned download URL. Upload directly to S3 with a presigned PUT, then wait for the queued photo handler to save `image_key`.
- **Lesson 9:** let normal product-page requests produce `product_view` events. Keep `X-Traffic-Source: e2e` for automated test traffic.
- **Lessons 10–11:** show recommendations from whichever platform is selected. Handle `recommendations_platform=none` without calling an absent service.

**Infrastructure and delivery choices to agree when planning it:**

- **Hosting:** define a private S3 bucket and CloudFront distribution in Terraform. Use a regular S3 bucket origin with [origin access control](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-restricting-access-to-s3.html). Check current pricing and account allowances before choosing the setup.
- **Browser access:** review the API's existing CORS headers for the frontend origin, methods and authorization header. Add the image bucket's CORS rules for direct browser uploads; the earlier `curl` and Go checks did not need these.
- **HTTPS for recommendations:** consider routing `/recommendations/*` through CloudFront to the selected ALB. Serve HTTPS to the browser, forward the required authorization headers and disable caching for these dynamic responses. Agree the CloudFront-to-ALB protocol too; viewer HTTPS alone does not encrypt an HTTP origin connection. Update the origin when recreating or switching the platform changes its address. See [CloudFront origin behavior](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/RequestAndResponseBehaviorCustomOrigin.html).
- **Build and publish:** after the manual apply supplies the current API URL, build with `VITE_API_URL`, upload the generated files to S3 and invalidate the required CloudFront paths. Keep deployment manual on `main`. Vite exposes these values in the browser bundle, so use them for public configuration only; see [Vite environment variables](https://vite.dev/guide/env-and-mode).
- **CI:** add `npm ci`, type checks, Vitest and a build to the matching push checks. Agree the deployment steps separately from those checks.
- **Login:** use phase 4's Cognito flow and send tokens to protected API routes. Confirm backend authorization for the recommendations route as well as the catalog; browser sign-in alone does not protect either backend.

## After the course — things it mentions but never builds

Keep course ideas here when they are outside the current build. Before implementing one, check whether a later lesson covers it, agree its scope and add small steps with checks. A row records a follow-up, not completed work or an agreed implementation.

| Follow-up | Where it came up | When to revisit it |
|---|---|---|
| **API keys and usage plans** | Phase 1's course description; no implementation lesson | Review after the course for client identification and usage limits. Keep authentication and authorization in Cognito or another authorizer; [API keys do not replace them](https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-api-usage-plans.html). |
| **Upload size limits** | Lesson 6's security discussion | Agree limits and an upload approach. A presigned POST can enforce a size range through its [POST policy](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-HTTPPOSTConstructPolicy.html); lesson 6 currently uses PUT. |
| **Virus scanning of uploads** | Lesson 6 mentions it as a consideration | Agree whether the showcase needs it and plan the processing flow separately. |
| **IAM authentication on the cache** | Lesson 6's production guidance | Revisit with security work. The current security group restricts network access; it does not provide IAM authentication. |
| **Cache hit-rate and memory alarms** | Lesson 6's monitoring discussion | Phase 6. |
| **Product-change history**: EventBridge rule → Lambda → `AnalyticsEvents` | Lesson 8's `analytics_processor` example | Deferred beyond lesson 9, which records product views. Agree the history listener and table separately, or assess EventBridge → Firehose → S3 as an alternative. |
| **View-stream delivery alarm** | Lesson 9's monitoring discussion | Phase 6: detect failed or delayed S3 delivery. The manual delivery check remains a one-off, outside CI, as decided on 2026-10-04. |
| **Athena queries over the view log** | Lesson 9 mentions querying the compressed JSON lines | After the course, unless a later lesson builds it. |
| **ECS service auto scaling** | Lesson 10's optional production guidance | Keep two Fargate tasks for that lesson. Revisit ECS scaling separately from lesson 11's planned EC2 target tracking. |
| **HTTPS on the ALB** | Lesson 10's ACM certificate example | Agree the domain and certificate when planning HTTPS. CloudFront's frontend routing is a separate viewer connection. |
| **Recommendations through API Gateway** | Lesson 10 gives recommendations their own ALB address | Assess a VPC link and integration if one API entry point is needed. Keep this separate from the proposed CloudFront routing. |
| **EC2 application logs in CloudWatch** | Lesson 11 reads logs with `journalctl` | Phase 6: plan CloudWatch agent configuration and log retention. |
| **Session Manager shell logs in CloudWatch** | Lesson 11's audit-logging discussion | Phase 4: agree session preferences, log permissions and retention. See [Session Manager logging](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-logging.html) for what is captured and its limitations. |
