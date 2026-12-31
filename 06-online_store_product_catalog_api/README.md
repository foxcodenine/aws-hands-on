# 06 — Online store's product catalog API

My own build of the online store from the Skill Builder *AWS Developer* learning plan, in Go and Terraform. The course does it in Python with AWS CDK; its lessons and code are in [`aws-skill-builder/`](../aws-skill-builder/). I build it one small step at a time, following [`docs/plan.md`](./docs/plan.md).

## What I have built so far

I have built the product catalog API through lesson 9. It uses Go Lambdas, DynamoDB with a cache, product photos in S3, product-change emails, and a product-view log delivered by Firehose.

```text
API Gateway (REST API, stage: dev)
  ├─ GET     /products                  → query_products   (all, or ?category=Electronics)
  ├─ POST    /products                  → insert_product   (201, 400, 409)
  ├─ OPTIONS /products                  → options          (CORS preflight)
  ├─ GET     /products/{id}             → get_product      (200, or 404)
  ├─ PUT     /products/{id}             → update_product   (200, 400, 404, 409)
  ├─ OPTIONS /products/{id}             → options
  ├─ POST    /products/{id}/upload-url  → upload_url       (a signed link to upload the photo)
  ├─ GET     /products/{id}/image-url   → image_url        (a signed link to download it)
  └─ OPTIONS on both photo paths        → options
                  │  API Lambdas run inside a VPC (two private subnets)
                  ▼
ElastiCache Serverless for Valkey: aws-hands-on-06-dev-cache   ← reads look here first
                  │  on a miss, through a gateway endpoint
                  ▼
DynamoDB: aws-hands-on-06-dev-products (id key, category-index GSI)
  └─ DynamoDB stream → EventBridge Pipe → catalog event bus
                                           ├─ catch-all rule → CloudWatch Logs
                                           └─ product-change rule → SNS → email

S3: aws-hands-on-06-dev-product-images-<account-id> (private, versioned)
  └─ a new products/{id}/main.jpg → SQS: aws-hands-on-06-dev-image-uploads
                                    ├─ Lambda polls → process_image → saves photo metadata on the product
                                    └─ after five unsuccessful receives → aws-hands-on-06-dev-image-uploads-dlq

get_product → Firehose → transform_views → Firehose → activity bucket in S3
```

- **Lesson 3:** the routes, CORS, and the response helpers, on an in-memory catalog.
- **Lesson 4:** the real table. Writes are validated against the course's rules, `POST` can never overwrite a product, `PUT` can never create one, and every product has a `version` so two updates can't silently overwrite each other. The read Lambdas run as a read-only role; only `insert_product` and `update_product` can write.
- **Lesson 5:** testing in three tiers, and errors a client can use. Every error answers `{"error": {"code", "message", "request_id"}}`, validation problems come back as a `details` list, and a DynamoDB that is still throttling after the SDK's retries answers 503 instead of 500. Every log line carries the same request id, so one Logs Insights query finds the call a customer complains about. The API Lambdas have a 10-second timeout.
- **Lesson 6, module 1:** product photos. DynamoDB keeps the product, S3 keeps the photo, and the product stores the photo's key. The photo never passes through Lambda: `upload_url` and `image_url` hand out presigned links that last an hour, and the client talks to S3 directly. An upload link only accepts `image/jpeg`. The original S3 trigger called `process_image` to save the photo's key, size and time; lesson 8 now puts a queue in that path. Old photos move to cheaper storage on their own, and each photo Lambda has its own small role.
- **Lesson 6, module 2:** a cache. `CachedProductRepository` sits in front of the DynamoDB repository with the same methods: reads look in the cache first (a product for an hour, a list for 30 minutes), and writes delete the copies they make out of date. A cache that fails only costs speed: a WARN, and the answer from DynamoDB. The cache is ElastiCache Serverless for Valkey, inside a VPC; the Lambdas moved in next to it, with a free gateway endpoint back to DynamoDB, and security groups that only let the Lambdas reach the cache. `CACHE_ENDPOINT` switches it on. Measured: about 1.4 ms from the cache against 4 ms from DynamoDB for one product.
- **Lesson 7, module 1 — complete:** Parameter Store holds the cache switch and product TTL under `/hands-on/06/<stage>`, reached through a private SSM endpoint. My Go code reuses settings for five minutes and keeps previous values or defaults if a refresh fails. I use Go packages compiled into each binary instead of Lambda layers for shared code. I verified the cache switch without redeploying: cache-read lines stopped while disabled and hits returned after restoring true, with HTTP 200 for both settings and no matching settings-refresh warnings. Terraform preserved the manually edited value with `ignore_changes`. The [configuration notes](./docs/notes/07-1-configuration.md) explain the implementation. I confirmed a destroy on 2026-11-08, then recreated the stack for module 2.
- **Lesson 7, module 2 — deployed checks complete:** shared AWS configuration sets standard retries, three total attempts, waits of at most one second and a two-second HTTP timeout. Product and photo handlers stop dependency work one second before Lambda's deadline. DynamoDB throttling and timeouts return the existing 503 error response. I verified a real 503 with a temporary one-millisecond timeout, then restored two seconds and confirmed HTTP 200 plus green e2e tests on 2026-11-10. My decisions are below and in the [resilience notes](./docs/notes/07-2-resilience.md). Module 2 is complete; I deferred cleanup on 2026-11-10 to reuse the deployed stack for the next lesson.
- **Lesson 8, module 1 — complete:** S3 sends upload notifications to SQS; the photos stay in S3. Lambda polls batches of up to ten messages with a zero-second batch window. My Go queue handler reuses the photo-saving method and returns failed message IDs, with `ReportBatchItemFailures` enabled in Terraform. The main queue has a 60-second visibility timeout and moves repeatedly failing messages to a DLQ with 14-day retention after five receives. The good-photo e2e test passed. For a missing product, I saw five failed attempts roughly a minute apart, then found the same message in the DLQ with the main queue empty. My [asynchronous processing notes](./docs/notes/08-1-async.md) explain the module and its Go implementation.
- **Lesson 8, module 2 — deployed checks complete.** DynamoDB Streams records the old and new product values. An EventBridge Pipe forwards the changes to a catalog bus. One rule logs the full event to CloudWatch. A second rule sends product creations and updates to SNS with a short message. I matched the log events and emails for a product creation, a title update and a photo upload. [Product-change diagram](./docs/diagrams/33-product-change-events.md)
- **Lesson 9 — deployment and cleanup complete.** A successful product read sends a view to Firehose. My Go transform drops test views, looks up each product once per batch, and adds its name and category. Firehose writes GZIP-compressed JSON lines under `product-views/` and sends malformed records under `errors/processing-failed/`. I verified all three outcomes and both API end-to-end tests passed. [Streaming notes](./docs/notes/09-1-streaming.md)

See the [lesson summaries](./docs/refreshers/index.md) for the architecture, implementation and validation covered in each lesson.

For continuing in a new session, the [session handover](./docs/handover.md) records the stopping point, decisions, checks and next step.

## Project structure

- [`golang/cmd/`](./golang/cmd/README.md) — the Lambda entrypoints and the recommendations HTTP server
- `golang/internal/` — `api` (the handlers and response helpers), `models` (the product, and the input rules), `repository` (DynamoDB, the cached wrapper in front of it, and an in-memory copy for the tests), `cache` (Valkey, plus an in-memory cache for the tests), `settings` (cache options and Parameter Store refresh), `awsconfig` (shared SDK configuration, retries and HTTP timeout), `storage` (presigned links for the photos), `db` (the DynamoDB client) and `logging` (copied from 05)
- `golang/e2e/` — the end-to-end tests, run against the deployed API
- `golang/build.sh` — compiles the Lambda entrypoints into `build/<name>/bootstrap` and skips the recommendations server
- `http/products.http` — requests for trying the deployed API by hand
- `terraform/` — the table, the photos bucket, the upload queue and DLQ, the queue-to-Lambda mapping, the VPC and the cache, a role per kind of Lambda, the Lambdas, and the API Gateway wiring
- `terraform/registry/` — the recommendations ECR repository and lifecycle policy. I keep this registry between sessions in its own Terraform state. [Registry configuration](./terraform/registry/ecr.tf)
- I publish recommendations images with [my local script](./scripts/push-recommendations-image.sh) or the manual `registry-push` workflow on `main`. Local tags use a timestamp. The workflow uses `git-<commit-sha>` and [checks for an existing image](../.github/actions/check-ecr-image/README.md) before building.
- `scripts/seed-products.sh` — puts the course's three products into the table
- `docs/` — [`plan.md`](./docs/plan.md), [`go-setup.md`](./docs/go-setup.md), [`logs-insights.md`](./docs/logs-insights.md) (the CloudWatch log queries I use), and `notes/` for what I learn along the way ([testing](./docs/notes/05-1-testing.md), [error handling](./docs/notes/05-2-error-handling.md), a [checklist](./docs/notes/05-3-checklist.md) of both for a new project, [S3](./docs/notes/06-1-s3.md), the [VPC](./docs/notes/06-2-vpc.md), [security groups](./docs/notes/06-2-security-groups.md), and [caching](./docs/notes/06-2-caching.md)), each named after its lesson and module

## Pipeline

The [workflow](../.github/workflows/06-online_store_product_catalog_api.yaml) has four main stack jobs plus separate registry jobs.

| Job | Runs on | Does |
|---|---|---|
| `test` | pushes touching 06 or its workflow, manual **apply** | `go vet`, a `gofmt` check, unit tests, integration tests against DynamoDB Local and Valkey, `./build.sh`, and the recommendations image build |
| `plan` | after `test` | build, then `terraform fmt -check`, `init`, `validate`, `plan` with the read-only role |
| `apply` | the Run workflow button on `main`, **apply** | build, `terraform apply`, seed, then the end-to-end tests, with the apply role |
| `destroy` | the Run workflow button on `main`, **destroy** | build, `terraform destroy`, with the apply role |

For recommendations, I run `registry-push` on `main`, set the GitHub repository variable `RECOMMENDATIONS_IMAGE_TAG` to the published tag and select `fargate` for manual **apply**. The default `none` leaves recommendations off. Push plans use Fargate. The main **destroy** action keeps the ECR repository.

I use the load balancer’s `recommendations_url` to call `GET /recommendations/{id}`. The response contains a `count` and a `recommendations` array of up to three other products in the same category.

A push never changes AWS. The two roles and the OIDC setup are in [`00-setup/github-oidc`](../00-setup/github-oidc/).

The integration tests run the real DynamoDB and Valkey code against DynamoDB Local and a Valkey container, service containers GitHub starts next to the `test` job, so they need no AWS account and no Docker on my machines.

The end-to-end tests call the deployed API: the list, one product, a real 404, the category filter, then a `POST`, reading it back, a `PUT`, the same `PUT` again for a real 409, and the CORS preflight. A second test follows a photo all the way: an upload link, a wrong `Content-Type` refused, the upload, the trigger saving it on the product, and a download that gives back the same bytes. "Apply complete" only means AWS accepted the resources; these check the API actually works.

## Deploy by hand

Build first: Terraform zips the binaries but never compiles them. Nothing names the `developer` profile any more (CI has none), so I export it first.

```bash
export AWS_PROFILE=developer
cd golang && ./build.sh
cd ../terraform && terraform apply
../scripts/seed-products.sh      # the table is empty after every apply
terraform output -raw api_url    # paste into @baseUrl in products.http
```

My default when I stop for the day is the **destroy** button, or `terraform destroy`. I kept the stack running between lessons 7 and 8 and confirmed I destroyed it on 2026-11-19 after the email checks. The cache bills while it runs. Lambda network interfaces can outlast the functions during VPC cleanup. My 2026-11-08 destroy was still waiting after 18 minutes before it eventually completed.

## Test the Go code

Three tiers, each running somewhere different:

| Tier | Tests | Runs |
|---|---|---|
| Unit | every handler path, the input rules, the error answers, with the in-memory catalog as data | `go test -tags unit ./...`, locally and on every push |
| Integration | the real `ProductRepository` against DynamoDB Local, `ValkeyCache` and the cached repository against Valkey | `go test -tags integration ./...`, in GitHub Actions only |
| End-to-end | the deployed API, through API Gateway | `go test -tags e2e ./...`, after every apply; by hand with `API_URL` exported |

```bash
cd golang && go test -tags unit ./...
```

Each test file has a `unit`, `integration` or `e2e` tag. I choose one tier at a time; a plain `go test ./...` runs no tests. Locally I run the unit tests. The end-to-end tests can also run by hand against a deployed stack:

```bash
cd golang
API_URL=$(terraform -chdir=../terraform output -raw api_url) go test -tags e2e ./... -v
```

## Resilience decisions

I give each dependency a time limit and decide what the API can still do if it fails. All product and photo handlers share a request deadline one second before Lambda's ten-second timeout. That deadline can stop work before the individual limits below.

| Service or flow | Protection | Why I chose it | Added in |
|---|---|---|---|
| DynamoDB | Standard SDK retries: at most three attempts, waits capped at one second and a two-second HTTP timeout per attempt. Throttling and timeouts become 503. | Product data is required; I return a clear temporary failure when the call cannot finish. | 5, steps 19–21; 7.2, steps 1a–4 |
| Valkey cache | One-second connection limit, 500 ms per command, WARN and DynamoDB fallback. Failed saves or invalidations only log warnings. | The cache speeds up reads. Its failure should allow a successful database result through; failed invalidation can leave old copies until expiry. | 6.2, steps 2c and 5b |
| Parameter Store | One-second limit for the whole load, five-minute reuse, last good settings or defaults on failure. SDK retries fit inside that deadline. | A slow configuration read should not stop product requests from using remembered settings. | 7.1, steps 1–2; 7.2, steps 1a–3b |
| S3 presigning | Creates the link locally with the request context; links expire after an hour. A signing failure returns 500. | No upload or download passes through Lambda. Presigning makes no S3 request to retry; the client transfers the photo separately. | 6.1, step 3; 7.2, step 3b |
| S3 → SQS → photo Lambda | Each message's S3 notification uses the earlier request deadline; DynamoDB calls use the SDK limits. Partial batch responses report failed messages for retry after the 60-second visibility timeout. Five unsuccessful receives lead to the SQS DLQ, with 14-day retention. | I keep failed notifications for inspection and avoid retrying successful messages just because another message in the batch failed. | 6.1 photo trigger; 7.2, steps 1a–3b; 8.1, steps 1–5 |

I kept the SDK's retry logic and left out a circuit breaker. Queue retries are separate from SDK retries of one DynamoDB call. The [SQS mapping](https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html) polls the queue and invokes Lambda synchronously; my [partial batch response](https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html) identifies which messages failed. Duplicate delivery is still possible. The [lesson 7 resilience notes](./docs/notes/07-2-resilience.md) record the earlier direct S3 trigger; the table above reflects the queue flow added in lesson 8.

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

The pipeline:

- **`uses:` steps ignore `defaults.run.working-directory`.** It only applies to `run:` steps, so setup-go needs full paths from the repo root. I changed them to `./go.mod` and the job looked in the wrong folder.
- **A job's `if:` needs three checks.** My first apply job copied the test job's `if:`, which is true on every push, so every push would have deployed. It has to check the event (the button), the branch (`main`) and the chosen action.
- **setup-terraform wraps `terraform` by default,** and the wrapper adds its own lines to the output. That's harmless in a log, but `TABLE=$(terraform output -raw ...)` captures them too. `terraform_wrapper: false` fixes it.
- **curl's exit code 3 means a bad URL.** My smoke test ran `terraform output` from the wrong folder, got an empty URL, and curl was asked to fetch just `/products`.
- **curl only retries some failures.** Right after a deploy API Gateway answers 403 for a few seconds, and curl doesn't retry a 403 unless it's given `--fail --retry-all-errors`.
- **Destroy still needs the build.** Terraform reads the whole config first, and `archive_file` fails without the binaries.

Lesson 6, module 1:

- **The Go SDK drops `Content-Type` from presigned uploads,** so a link would accept any file type. A small extra stage puts it back into the signature.
- **Go writes `&` as `\u0026` in JSON.** A signed link copied from the raw response was broken. `SetEscapeHTML(false)` fixed it.
- **The seed wipes a product's photo.** It replaces the whole item on every apply, so I upload after the apply.
- **A local build changes every Lambda's hash.** `terraform plan` showed seven Lambdas "changing" when only the machine that built them was different.
- **A new interface method reaches every type that has it.** `SetImage` touched the DynamoDB repository, the in-memory one and the test stub, so I split that step.

Lesson 6, module 2:

- **Never stop an apply halfway.** It left Lambdas in AWS that Terraform didn't know about, and a locked state (`terraform force-unlock`).
- **Moving Lambdas into a VPC is slow.** AWS makes their network interfaces first, which took minutes on the apply.
- **Green tests didn't prove the cache was used.** A cache that fails only logs a WARN and falls back to DynamoDB, so I checked the logs too.
- **Security groups only made sense as a picture:** a bouncer on each door, letting only the Lambdas in to the cache.

Lesson 7:

- **Parameter names cannot start with `aws` or `ssm`.** My first apply rejected the `aws-hands-on` prefix, so I changed the settings path to `/hands-on/06/<stage>`.
- **IAM permission alone does not provide a network route.** My private Lambdas also need an SSM interface endpoint to reach Parameter Store without a NAT gateway.
- **Settings changes wait for a refresh.** Each Lambda environment reuses its own settings for five minutes; the next read after that interval picks up changes. `ignore_changes` keeps Terraform from resetting my edited parameter values.
- **AWS SDK configuration and application settings have different jobs.** `awsconfig` controls retries and HTTP timeouts for the AWS clients. `settings` controls the cache switch, product TTL and Parameter Store refresh.
- **The deliberate failure makes normal e2e tests fail too.** With a one-millisecond timeout, I got the expected structured 503. After restoring two seconds and deploying again, I confirmed 200 and green e2e tests.
- **A repeated stage name breaks the route.** `/dev/dev/products/prod_001` returned "Missing Authentication Token"; `/dev/products/prod_001` returned 200.
- **A VPC destroy can outlast the functions.** My earlier destroy waited beyond 18 minutes for Lambda's network interfaces before completing. The early role deletion was a possible cleanup risk, not a proven cause of that delay.

Lesson 8, module 1:

- **A queue needs a consumer.** I deployed S3-to-SQS routing before the queue handler and Lambda mapping were ready. The photo e2e test failed because nothing saved `image_key`; it passed after the consumer was connected.
- **The filename has two checks.** S3's filter accepts `.jpg`, so my `.jpeg` upload never entered the queue flow. `red_fox.jpg` reached Lambda but was skipped with a warning because the handler expects `products/{id}/main.jpg`. Using `products/not-a-product/main.jpg` reached the database and produced the intended missing-product error.
- **Partial batch handling needs code and configuration.** My Go handler returns failed SQS message IDs with a nil function error, and the mapping enables `ReportBatchItemFailures`. The failure list lets successful messages finish while failed messages retry.

Lesson 8, module 2

- **The email can look the same for two different changes.** My title update and photo upload produced identical messages because the template uses only the current title and product ID. I checked the old and new values in CloudWatch to see what changed.
- **SNS delivery metrics helped me find my first notification.** I initially could not find it. CloudWatch showed one message published and delivered in the minute of the test. I found the email and matched its title and ID to the log event.

Lesson 9

- **Firehose buffers twice.** It collects a batch for Lambda, then gathers the accepted views into an S3 file. I search all files around the request time when checking several views.
- **A `.gz` download can already be plain JSON.** Firehose uses `.gz` for the compressed S3 object. My browser download kept that name and opened as text once I used an editor.
