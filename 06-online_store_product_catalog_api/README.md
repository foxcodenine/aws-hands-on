# 06 — Online store's product catalog API

My own build of the online store from the Skill Builder *AWS Developer* learning plan, in Go and Terraform. The course does it in Python with AWS CDK; its lessons and code are in [`aws-skill-builder/`](../aws-skill-builder/). I build it one small step at a time, following [`docs/plan.md`](./docs/plan.md).

## What I have built so far

Phase 1, lesson 3 — a product catalog API, one Lambda per route:

```text
API Gateway (REST API, stage: dev)
  ├─ GET     /products          → query_products   (all, or ?category=Electronics)
  ├─ POST    /products          → insert_product   (501 for now)
  ├─ OPTIONS /products          → options          (CORS preflight)
  ├─ GET     /products/{id}     → get_product      (200, or 404)
  ├─ PUT     /products/{id}     → update_product   (501 for now)
  └─ OPTIONS /products/{id}     → options
```

The products live in memory, like the course's. DynamoDB comes in a later lesson, along with a real POST and PUT.

## Project structure

- `golang/cmd/` — one small entrypoint per Lambda
- `golang/internal/` — `api` (the handlers and response helpers), `models`, `repository` (the in-memory catalog), and `logging` (copied from 05)
- `golang/build.sh` — compiles every folder in `cmd/` into `build/<name>/bootstrap`
- `golang/http/products.http` — requests for trying the deployed API by hand
- `terraform/` — the IAM role, the Lambdas, and the API Gateway wiring
- `docs/` — [`plan.md`](./docs/plan.md) and [`go-setup.md`](./docs/go-setup.md)

## Deploy

Build first: Terraform zips the binaries but never compiles them.

```bash
cd golang && ./build.sh
cd ../terraform && terraform apply
terraform output -raw api_url    # paste into @baseUrl in products.http
```

When I stop for the day: `terraform destroy`. Later phases add services that bill by the hour.

## Test the Go code

```bash
cd golang && go test ./...
```

A few tests on purpose, no coverage target. They use the in-memory catalog as their data, so they need no fakes and no AWS.

## What tripped me up

- **Lambda names are capped at 64 characters.** Naming everything after the folder made `...-query_products` too long, so names use a short base: `aws-hands-on-06-dev-<function>`.
- **"Missing Authentication Token" isn't about authentication.** It's API Gateway's answer for a route that doesn't exist, including for a few seconds right after an apply, before the stage switches to the new deployment.
- **One Lambda, two routes.** `options` answers `OPTIONS` on both paths. An invoke permission per route would have created two identical permissions on the same function, so there's one per Lambda, covering every route with `/*/*`.
- **Go maps have no order.** The course keys its products by id in a dict. A Go map would list them in a different order on every call, so the catalog is a list.
- **An empty slice and `nil` aren't the same in JSON.** `nil` becomes `null`; an empty slice becomes `[]`. A category with no products answers `[]`.
- **`archive_file` needs its own provider,** so `terraform init` had to run again when the first Lambda was added.
