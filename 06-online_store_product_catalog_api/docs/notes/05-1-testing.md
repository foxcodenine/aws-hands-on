# Testing a serverless API

What I learnt from the Skill Builder course *Testing and Error Handling*, module 1 ("Unit Testing Lambda Functions"), and how it applies to 06. The course is in Python; its code is in [`aws-skill-builder/…/05-testing_and_error_handling`](../../../aws-skill-builder/training/aws_developer/05-testing_and_error_handling/). Here I keep the ideas, and the Go way of doing each.

## Why test at all

Without tests, every change means testing a few requests by hand and hoping nothing else broke. That stops working once real customers use the API:

- a bug in validation lets bad products into the catalog
- a bug in stock handling oversells, or shows the wrong stock

Tests check this automatically, so I can change the code and know straight away if something that used to work doesn't any more. They also catch edge cases before a customer does.

## Why Lambda is harder to test

| Challenge | What it means | Python (course) | Go (06) |
|---|---|---|---|
| **Events, not function calls** | A Lambda gets an event from API Gateway, not normal arguments. Tests have to build events that look like the real thing. | a dict shaped like the event | an `events.APIGatewayProxyRequest` value |
| **AWS services** | The code calls DynamoDB. Tests shouldn't need a real table: slow, costs money, can fail for reasons that aren't my code. | `moto` fakes DynamoDB | the `ProductStore` interface: tests pass in the in-memory catalog |
| **Environment variables** | Config like the table name comes from env vars. Tests must control them, so every run behaves the same. | `patch.dict(os.environ, …)` | `t.Setenv(…)`, but 06 hands the table name to `NewProductRepository` instead, so tests don't need it |

## The testing pyramid

```text
                 /\
                /  \           End-to-end     FEW
               / E2E\          slow, needs a deployed API
              /------\
             /        \        Integration    SOME
            /  Integr. \       real (or simulated) AWS services
           /------------\
          /              \     Unit           MANY
         /     Unit       \    fast, cheap, no AWS
        /------------------\
```

Lots of unit tests at the bottom, some integration tests in the middle, a few end-to-end tests at the top. Teams shift the ratios, but the shape stays. The course suggests unit tests should be **70–80%** of the whole suite.

### Unit tests: "is my logic right?"

One function's behaviour on its own, with everything outside it (DynamoDB, HTTP calls) replaced by something fake.

- **What to test:**
  - business rules (price must be positive, stock checks)
  - turning a request into what gets stored
  - error handling (bad input, missing product)
  - the response (status code, JSON shape)
- **Why:**
  - milliseconds per test
  - no AWS, no network
  - easy to debug: a failure points at one function
  - lots of coverage for little setup
- **For 06:** the validation rules, the response helpers (`respond`, `reject`, `fail`), and each handler's paths: 200, 201, 400, 404, 409, 500.

### Integration tests: "does my code talk to AWS correctly?"

The code against real AWS services, or a local copy of them.

- **What to test:**
  - database calls made with the real SDK
  - real API Gateway events
  - services talking to each other
  - config and env vars
- **How:**
  - a local copy of the service (SAM Local, DynamoDB Local), or moto, which fakes the AWS API itself
  - or a separate test account / test resources
- **Why they matter:** they catch what fakes can't, like a wrong condition expression, or a missing IAM permission (that one needs real AWS).
- **For 06:** the repository against DynamoDB: `PutItem` with `attribute_not_exists`, `UpdateItem` with the version check, the `category-index` query. The in-memory catalog can't catch a typo in an expression; only DynamoDB can.

### End-to-end tests: "does the deployed thing work?"

Real requests to the deployed API, through every layer: API Gateway, (auth), validation, Lambda, DynamoDB, and back.

- **What to test:** the journeys that matter most, like browsing products, cart and checkout, logging in, and behaviour under real load.
- **The cost:**
  - slow (seconds to minutes)
  - needs deployed infrastructure
  - harder to debug: the failure could be in any layer
  - more upkeep
- **For 06:** `golang/e2e/`, run by the apply job after every deploy: the list, one product, a real 404, the category filter, then create → read back → update → the same update again for a real 409, and the CORS preflight. No delete, because 06 has no `DELETE` route. It grew out of the interlude's bash smoke test.

### Where each thing goes, for a catalog API (from the video)

| Tier | Covers |
|---|---|
| Unit | validation, response formatting, error paths |
| Integration | the DynamoDB calls (put, get, query) and the condition expressions |
| End-to-end | the happy path of each endpoint: create, read back, update, delete |

**Fast tests are run tests.** If the suite takes 10 minutes, nobody runs it locally. People wait for CI, get blocked, and slowly write fewer tests. Run tests catch bugs.

## Setting up

### Tools

| Python (course) | What for | Go (06) |
|---|---|---|
| `pytest` | runs tests, fixtures, assertions | `go test -tags unit ./...`, built in |
| `pytest-cov` | coverage report | `go test -tags unit -cover ./...`, built in |
| `moto` | fake AWS services | none; an interface + in-memory catalog for unit tests, DynamoDB Local for integration |
| `unittest.mock` | replace a dependency | none; pass a different `ProductStore` in |
| `flake8` | lint | `go vet`, `gofmt` |
| `mypy` | type checks | the compiler |

The course keeps these in a dev requirements file so local runs and the CI pipeline use the same tools. 06 does the same: CI runs `go vet -tags unit ./...`, the `gofmt` check and `go test -tags unit -race -cover ./...`, all of which I can run locally too.

### Version pins

| Style | Example | Meaning |
|---|---|---|
| compatible release | `pytest~=8.3` | 8.3 or any newer 8.x, never 9.0. Gets bug fixes, blocks breaking majors. The course uses this. |
| exact | `pytest==8.3.4` | that one version, forever. Fully repeatable, but ages and misses fixes. |
| none | `pytest` | whatever is newest today, including a future major that may break things. |

If a test behaves differently on my machine, check the installed versions first (`pip list`).

**Go:** `go.mod` records one version per dependency, and `go.sum` their checksums. Go builds with exactly those versions until I change them with `go get`. So it's like an exact pin, updated on purpose. Mine are listed in [`go-setup.md`](../go-setup.md).

### Where test files live

The course keeps tests in a separate `tests/unit/` and `tests/integration/` tree that mirrors the code.

**Go:** a test sits next to the code it tests, in the same folder, named `…_test.go`; `go build` ignores it. In 06, each test file starts with `//go:build unit`, `//go:build integration` or `//go:build e2e`. From `golang/`, I choose which group to run:

```bash
go test -tags unit ./...
go test -tags integration ./...
go test -tags e2e ./...
```

The unit tests need no AWS connection. Integration tests need CI's DynamoDB Local and Valkey containers; end-to-end tests need `API_URL` pointing at a deployed API. A plain `go test ./...` runs no tests.

## Writing a test

Every test has three steps, **Arrange, Act, Assert**:

1. **Arrange:** build the input: the event, the fake data.
2. **Act:** call the handler.
3. **Assert:** check the status code, the body, and what happened to the data.

What to cover:

- **Happy paths:** the product is found (200); a product is created (201) and gets an id.
- **Error paths:**
  - a missing product → 404 with an error message
  - no id in the path → 400
  - invalid input → 400 with the list of problems, **and nothing is written to the database**
- **Realistic data:** products that look like the real catalog, not `"test"`/`1`. Keep a list of valid ones and a list of invalid ones (empty title, negative price, unknown category) and check each.
  - Python runs each in a `subTest`. Go: a table of cases, each run with `t.Run(name, …)`. A failure names the exact case.

### Mock events and an event factory

A real API Gateway event has a lot in it: method, path, path and query parameters, headers, body, `isBase64Encoded`, and a `requestContext` (request id, stage). A test only cares about one or two of those.

An **event factory** is a few helper functions that build a complete event, so each test only says what's different: `getEvent("prod_001")`, `postEvent(body)`, `queryEvent("Electronics")`. There's less copy-paste, and every test uses the same, realistic shape.

### Faking AWS

- **moto** (Python) fakes DynamoDB inside the test: create a table with the *same key schema as the real one*, put some products in, then test the real database code against it, including "missing item → nothing, not a crash".
- **Faking failures:** make the database call fail on purpose ("unable to connect") and check the code handles it.
- **Go (06):**
  - unit tests pass the handler the in-memory catalog
  - for failures, a small store whose methods always return an error: the handler must answer 500 with the generic message, never the real error
  - for real DynamoDB behaviour, DynamoDB Local (see integration)

### Running Lambdas locally: SAM CLI

SAM CLI runs a function on my machine in a copy of the Lambda runtime (Docker):

- `sam local invoke <Function> --event events/get-product-event.json`: one call with a saved event file
- `sam local start-api --port 3000`: a local API Gateway, then `curl http://localhost:3000/products/prod_123`

It needs a SAM `template.yaml` describing the functions and routes.

**Not used in 06:** 06 is Terraform, not SAM. SAM CLI can read Terraform projects (`--hook-name terraform`), but it's a side road. My handler tests call the handlers directly with events, and `products.http` covers trying the real dev API.

## Using AI to write tests

From the demo (Dave, using Kiro; the course also mentions Amazon Quick). AI writes the boilerplate; my time goes into judging whether the tests are any good.

1. **Read the code first.** Know its branches. His handler: validate → make an id → `PutItem` with `attribute_not_exists` → 201, 409 if it already existed, 500 for anything else.
2. **Get a baseline number,** even if it's 0.
3. **Name the cases in the prompt,** e.g. "happy path, missing required fields, the conditional check failure". A vague prompt gives vague tests.
4. **Approve running commands on purpose.** The tool asked before running `pytest`. Writing a file can be undone; running a command can't.
5. **Review with three questions:**
   - **Do the fakes match reality?** His fake table used the same partition key as the real one. A fake that drifts lets tests pass while production breaks.
   - **Do the assertions prove behaviour?** His test read the item back and checked the name and price. A test that only checks "something came back" is just a smoke check.
   - **What's missing that I care about?** The CORS header was only tested on success. A header missing on errors breaks a browser client, so he asked for it on every path (201, 400s, 409).
6. **Coverage % is the least useful number.** It stayed at 95% after the CORS tests, because the header comes from one shared helper that was already covered. Those tests bought a *guarantee*, not coverage. The **missing lines** are what matter: they named the catch-all error handler that nothing reached, so that's where to look next.
7. **Write the test for a rule I believe holds, before touching the code.** He tested "negative price → 400" and it failed: 201. The test wasn't wrong; the code was missing a rule. **Fix the code, not the test.** Same error shape as the other validations, because consistent errors are part of the API contract.
8. **Know the limit.** Fakes suit business logic and input handling. AWS's advice: test the same code against the real services too, never an integration with a fake.

AI can also:

- run the tests automatically, on every save or before every commit (agent hooks)
- read a failing test's output and suggest a fix, to the code or the test
- pin today's behaviour with tests before a refactor
- find untested branches and write the missing cases

The rule: **a test suite I don't understand is a liability**, whoever wrote it. Check assertions against the business rules, keep the data realistic, and throw away tests that just repeat the implementation.

## Deciding what to test, package by package

Writing 06's unit tests wasn't "test everything" - each package in `golang/` landed in one of four buckets, and the rule for which was always the same question: does this code hold a decision or a rule (Unit), does it only make sense against a real AWS service (Integration), or is it pure wiring with no branches at all (Skip, proven later by End-to-end)?

| Package | Bucket | Why |
|---|---|---|
| `internal/api` | Unit | Every handler makes real decisions: which status code, which error, what shape the response takes. |
| `internal/models` | Unit | `Validate()` is nothing but rules - the whole point of the package. |
| `internal/repository`, in-memory catalog | Unit (indirectly) | No tests of its own, but `internal/api`'s handler tests use it as their data, so it gets exercised as a side effect. |
| `internal/repository`, DynamoDB code | Integration | The decision here is DynamoDB's, not mine: whether a condition expression or a GSI query is actually right. Only real DynamoDB, or DynamoDB Local, can answer that. |
| `internal/db` | Skip | `NewClient` just builds an SDK client from config. Nothing in it to get wrong that a test would catch. |
| `internal/logging` | Skip | Three lines, no branching: points `slog` at JSON-on-stdout. |
| `cmd/*` | End-to-end | Thin entrypoints - build a handler, call `lambda.Start`. Proven once the whole thing is deployed and hit for real. |

The one surprising case: the in-memory catalog looked almost untested by itself (5%). That's because `go test -tags unit -cover`'s normal number only counts a package's *own* test files. Running with `-coverpkg=./...` showed the real figure - 88.9%-100% - because `internal/api`'s handler tests call straight through it. A low per-package number doesn't always mean untested; it can mean tested from somewhere else.

## A plain-data test double: `brokenStore`

Instead of a mock library, `internal/api`'s tests for the failure paths use one small struct:

```go
type brokenStore struct {
	Err error
}

func (s brokenStore) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	return models.Product{}, false, s.Err
}
// every other method returns s.Err too
```

It implements the same `ProductStore` interface the real handlers use, but every method just hands back whatever `Err` it was given. Two different tests reuse it for two different failures, just by changing that one field:

- `brokenStore{Err: errors.New("dial dynamodb: connection refused")}` - any unexpected failure - checks the handler answers 500 with the generic message, never the real error text.
- `brokenStore{Err: repository.ErrProductExists}` - the one sentinel error the handler specifically knows about - checks it turns into 409, not 500.

No closures, no mock library, no test-double framework - one struct, one field, reused.

## Coverage as a gap-finder, not a score

The percentage on its own told me almost nothing useful. What mattered was opening the actual report and asking, for every untested line: is this fine to leave, or a real gap?

```bash
go test -tags unit -coverprofile=cover.out -coverpkg=./... ./...
go tool cover -func=cover.out                   # per-function %, as text
go tool cover -html=cover.out -o cover.html      # open in a browser: green/red per line
```

Running this on 06 after finishing the handler tests found two real gaps the plan itself had never spotted:

- `Options`, the CORS preflight handler, had zero tests - not a missing branch, the whole function.
- `Insert`'s 409-on-duplicate path had never been exercised, since ids are server-generated UUIDs and a real collision can't be forced by hand without a fake store.

Both got small, targeted tests, not a hunt to raise a number. Everything else that stayed untested (the JSON-marshal-failure branch in `respond`, the "has a real ARN" branch in `callerIdentityARN`) got a written reason instead of a test - which is the actual point of this step: not 100%, an explanation for every gap.

## Where 06 is

| Tier | Now | Next |
|---|---|---|
| Unit | done: every `internal/api` handler path, including `Options` and `Insert`'s 409, the validation table, the 500 and 503 paths via `brokenStore`, one shape for every error, and `isThrottled` | — |
| Integration | done: the real `ProductRepository` against DynamoDB Local, in GitHub Actions only (a service container, so no Docker on my machines) | — |
| End-to-end | done: `golang/e2e`, a Go test package (`//go:build e2e`) run after every apply - the happy path of each route, plus a real 404 and 409 | — |

Built in lesson 5, module 1, in [`plan.md`](../plan.md).
