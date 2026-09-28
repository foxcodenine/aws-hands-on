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
- **For 06:** the smoke test in the apply job already is one, a small one: `GET /products`, `GET /products/prod_001`, a 404. The course's fuller version is create → read → update → delete.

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
| `pytest` | runs tests, fixtures, assertions | `go test`, built in |
| `pytest-cov` | coverage report | `go test -cover`, built in |
| `moto` | fake AWS services | none; an interface + in-memory catalog for unit tests, DynamoDB Local for integration |
| `unittest.mock` | replace a dependency | none; pass a different `ProductStore` in |
| `flake8` | lint | `go vet`, `gofmt` |
| `mypy` | type checks | the compiler |

The course keeps these in a dev requirements file so local runs and the CI pipeline use the same tools. 06 does the same: CI runs `go vet`, the `gofmt` check and `go test -race -cover`, all of which I can run locally too.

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

**Go:** a test sits next to the code it tests, in the same folder, named `…_test.go`. `go test` compiles them; `go build` ignores them. Integration tests can sit there too, behind a build tag (`//go:build integration`), so they only run with `go test -tags integration`.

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

## Where 06 is

| Tier | Now | Next |
|---|---|---|
| Unit | validation (2 tests), response helpers, `Get` (200, 404, 400), category filter | `Insert`, `Update`, `Query`; CORS on every path; the 500 path; validation as a table; coverage report |
| Integration | none | the repository against DynamoDB Local, in GitHub Actions only (a service container, so no Docker on my machines) |
| End-to-end | the smoke test after every apply | grows into the end-to-end tests: the happy path of each route, plus a real 404 and 409 |

The plan for this is lesson 5 in [`plan.md`](../plan.md).
