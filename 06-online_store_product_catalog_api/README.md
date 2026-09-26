# 06 — Online store's product catalog API

My own build of the online store from the Skill Builder *AWS Developer* learning plan, in Go and Terraform. The course does it in Python with AWS CDK; its lessons and code are in [`aws-skill-builder/`](../aws-skill-builder/). I build it one small step at a time, following [`docs/plan.md`](./docs/plan.md).

## What I have built so far

Phase 1, lessons 3 and 4 — a product catalog API, one Lambda per route, backed by DynamoDB:

```text
API Gateway (REST API, stage: dev)
  ├─ GET     /products          → query_products   (all, or ?category=Electronics)
  ├─ POST    /products          → insert_product   (201, 400, 409)
  ├─ OPTIONS /products          → options          (CORS preflight)
  ├─ GET     /products/{id}     → get_product      (200, or 404)
  ├─ PUT     /products/{id}     → update_product   (200, 400, 404, 409)
  └─ OPTIONS /products/{id}     → options
                  │
                  ▼
DynamoDB: aws-hands-on-06-dev-products (id key, category-index GSI)
```

- **Lesson 3:** the routes, CORS, and the response helpers, on an in-memory catalog.
- **Lesson 4:** the real table. Writes are validated against the course's rules, `POST` can never overwrite a product, `PUT` can never create one, and every product has a `version` so two updates can't silently overwrite each other. The read Lambdas run as a read-only role; only `insert_product` and `update_product` can write.

## Project structure

- `golang/cmd/` — one small entrypoint per Lambda
- `golang/internal/` — `api` (the handlers and response helpers), `models` (the product, and the input rules), `repository` (DynamoDB, plus an in-memory copy for the tests), `db` (the DynamoDB client) and `logging` (copied from 05)
- `golang/build.sh` — compiles every folder in `cmd/` into `build/<name>/bootstrap`
- `golang/http/products.http` — requests for trying the deployed API by hand
- `terraform/` — the table, the read and write roles, the Lambdas, and the API Gateway wiring
- `scripts/seed-products.sh` — puts the course's three products into the table
- `docs/` — [`plan.md`](./docs/plan.md) and [`go-setup.md`](./docs/go-setup.md)

## Deploy

Build first: Terraform zips the binaries but never compiles them.

```bash
cd golang && ./build.sh
cd ../terraform && terraform apply
../scripts/seed-products.sh      # the table is empty after every apply
terraform output -raw api_url    # paste into @baseUrl in products.http
```

When I stop for the day: `terraform destroy`. Later phases add services that bill by the hour.

## Test the Go code

```bash
cd golang && go test ./...
```

A few tests on purpose, no coverage target: the response helpers, `get_product`, the category filter, and the input rules. The handler tests use the in-memory catalog as their data, so they need no fakes and no AWS.

## What tripped me up

- **Lambda names are capped at 64 characters.** Naming everything after the folder made `...-query_products` too long, so names use a short base: `aws-hands-on-06-dev-<function>`.
- **"Missing Authentication Token" isn't about authentication.** It's API Gateway's answer for a route that doesn't exist, including for a few seconds right after an apply, before the stage switches to the new deployment.
- **One Lambda, two routes.** `options` answers `OPTIONS` on both paths. An invoke permission per route would have created two identical permissions on the same function, so there's one per Lambda, covering every route with `/*/*`.
- **Go maps have no order.** The course keys its products by id in a dict. A Go map would list them in a different order on every call, so the catalog is a list.
- **An empty slice and `nil` aren't the same in JSON.** `nil` becomes `null`; an empty slice becomes `[]`. A category with no products answers `[]`.
- **`archive_file` needs its own provider,** so `terraform init` had to run again when the first Lambda was added.

Lesson 4:

- **DynamoDB writes need conditions to be safe.** `PutItem` silently overwrites an existing item and `UpdateItem` silently creates a missing one. `attribute_not_exists(id)` and `attribute_exists(id)` turn those into errors, which become 409 and 404.
- **A refused condition doesn't say why.** With the version check, a failed update could mean "no such product" or "someone else changed it". One extra lookup tells them apart, so the caller gets 404 or 409.
- **Querying an index needs its own permission.** `?category=` queries `category-index`, and IAM checks that against `.../table/<name>/index/*`, not the table's ARN.
- **DynamoDB matches exactly.** The in-memory catalog ignored case, the table doesn't, so the tests passed on data that behaved differently in AWS. I made the in-memory version exact too.
- **The course isn't always consistent with itself.** Its seed data puts the mug in "Home Goods", which its own category rules reject (so the mug is "Home" here), and its bad-request example shows three errors where its schema gives four.
