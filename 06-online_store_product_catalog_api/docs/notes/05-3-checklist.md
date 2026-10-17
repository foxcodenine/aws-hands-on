# Checklist: testing and error handling

What I did in lesson 5, as a list to go through on a new project. Each point is the general idea, with how I did it in 06 in brackets. The why is in [testing](./05-1-testing.md) and [error handling](./05-2-error-handling.md).

## Testing

### Before writing tests

- [ ] Decide the tiers, and where and when each one runs (06: unit everywhere, integration in CI only, end-to-end after every deploy).
- [ ] Make the code testable: the handlers depend on an interface, not on the database (06: `ProductStore`, with an in-memory repository for the tests).
- [ ] The database client is passed in from outside, never created inside the repository (06: `NewProductRepository(client, tableName)`).

### Unit tests

- [ ] Their own build tag (`//go:build unit`), run with `go test -tags unit ./...`.
- [ ] Small helpers that build a request, so every test doesn't build it by hand (06: `getEvent`, `postEvent`, `putEvent`, `queryEvent`).
- [ ] Every handler path: the success, each 4xx, and the 500.
- [ ] A failing store as plain data, not a mock library (06: `brokenStore{Err: …}`).
- [ ] Rule checks as one table of named cases, so `go test -tags unit -v` points at the one that failed (06: the validation table).
- [ ] Check status codes and success bodies; only lightly check error message text, since it changes more often.
- [ ] Headers that every response needs are on errors too, not only on success (06: CORS on 200, 201, 400, 404, 409).
- [ ] `go vet -tags unit ./...`, a `gofmt` check and `go test -tags unit -race ./...` in CI.
- [ ] Look at the coverage report, not just the % (`-coverprofile=cover.out -coverpkg=./...`, then `go tool cover -html`). Every red line is either left alone on purpose or worth a test.
- [ ] Generated coverage files go in `.gitignore`.

### Integration tests

- [ ] Run the real database code against a local copy of the database (06: DynamoDB Local).
- [ ] Their own build tag (`//go:build integration`), run with `go test -tags integration ./...`.
- [ ] In CI, start the database as a service container, and wait for it to answer before testing.
- [ ] Each test creates its own table (same keys and indexes as the Terraform) and deletes it afterwards.
- [ ] Test what only a real database can catch: the condition expressions (exists, not exists, version check).

### End-to-end tests

- [ ] Run them against the deployed API after every deploy, so "apply complete" can't hide a broken API.
- [ ] Their own build tag (`//go:build e2e`), run with `go test -tags e2e ./...`, and the URL from an env var set from `terraform output`.
- [ ] Retry the first request: API Gateway needs a few seconds after a deploy.
- [ ] The happy path of every route, plus the errors worth checking for real (06: a real 404 and a real 409, and the CORS preflight).
- [ ] Tests that build on each other save what they need (06: the new product's id from the `POST`).
- [ ] Keep the tests in code, not inline in the workflow YAML; the workflow step stays a few lines.
- [ ] See them go red once on purpose, to trust them when they're green.

## Error handling

### Error answers

- [ ] Tell the caller's mistakes (4xx) apart from mine (5xx).
- [ ] Named errors in the repository, turned into status codes in the handler with `errors.Is` (06: `ErrProductNotFound` → 404, `ErrVersionConflict` → 409).
- [ ] One error shape for every error: `{"error": {"code", "message", "request_id"}}`.
- [ ] A `code` for programs that never changes wording, and a `message` for people.
- [ ] Validation problems as a `details` list, one per field, not one joined string.
- [ ] A 500 never shows the real error (table names, AWS text); that goes only to the logs.
- [ ] One test that puts every error side by side and checks they share the shape (06: `TestErrorsShareOneShape`).

### Logs

- [ ] Structured JSON logs, so CloudWatch can filter on fields (06: `slog` with a JSON handler).
- [ ] WARN for the caller's mistakes and temporary problems, ERROR for things that are really broken.
- [ ] The request id on every log line and in every error answer (06: `lambdacontext.FromContext(ctx)`).
- [ ] Error lines answer: which request (`request_id`), doing what (`op`), to which item (`id`), what went wrong (`err`).
- [ ] One key name for errors everywhere (06: `err`).
- [ ] No request bodies and nothing personal in the logs (06: `callerIdentityARN` stays out).

### Temporary failures

- [ ] Answer 503 "try again later" for a busy dependency, not 500 (06: `ErrUnavailable` → `service_unavailable`).
- [ ] Recognise "busy" by the AWS error code (06: `isThrottled`, using `errors.As` with `smithy.APIError`).
- [ ] Wrap with `%w` so `errors.Is` still finds the named error; `%v` keeps the AWS text for the log.
- [ ] No retry loop of my own on top of the SDK's: it already retries with backoff and jitter.
- [ ] Set the Lambda timeout explicitly: long enough for the SDK's retries, under API Gateway's 29 seconds (06: `timeout = 10`).

### After deploying

- [ ] Trace one error from start to end: `curl` an error, copy its `request_id`, find its log line with one Logs Insights query.

### Left for later, on purpose

- [ ] DLQs, Destinations and alarms: once something runs async.
- [ ] Circuit breaker and graceful degradation: once there's an optional or non-AWS dependency.
