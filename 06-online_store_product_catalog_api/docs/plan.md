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

### Later in phase 1

Planned in detail when I reach each lesson. From the course overview:

- DynamoDB table design for the product catalog, replacing the in-memory data. The handlers keep a small interface, so the in-memory catalog can stay as test data.
- Real `POST` and `PUT`: 201 Created, validation, 400 for bad input.
- Basic API security with API keys.

### Resources from the course's setup

Each gets added here, in Terraform, when its lesson arrives.

| Resource | Used by later lessons for |
|---|---|
| `Products` table | the product catalog (later in phase 1) |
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

- A deploy pipeline in GitHub Actions, reusing the repo's OIDC roles (see `05`).
- Dev and prod as separate environments, and promoting from one to the other.
- Blue-green deployments.

## Phase 6 — Operations

CloudWatch dashboards and alarms, X-Ray and OpenTelemetry tracing, and cost optimisation.
