# Lesson 5 — Testing and error handling

**Status: complete.** The API gained tests at three levels, structured error responses and request IDs for tracing failures in logs.

## Module 1 — Three levels of testing

From 06's `golang/` directory:

| Tier | What it tests | Command | Where |
|---|---|---|---|
| Unit | Handler logic, validation and error responses using simple replacements | `go test -tags unit ./...` | Locally and in CI |
| Integration | Real repository operations against DynamoDB Local | `go test -tags integration ./...` | CI service container |
| End-to-end | Requests through the deployed API Gateway and Lambdas | `go test -tags e2e ./...` | After apply, with `API_URL` set |

Lesson 6 later extends the integration tier with Valkey and cached-repository tests.

Every test file has a tier's build tag. Plain `go test ./...` runs none of these tagged tests.

Unit tests help locate logic errors quickly. Integration tests check details such as DynamoDB expressions. End-to-end tests verify that deployed components work together. Tests check HTTP responses, saved data and other side effects.

Coverage reports identify untested behavior. The current workflow reports coverage; a minimum coverage gate is still proposed in lesson 12.

## Module 2 — Error responses and logging

An error response now has a consistent shape:

```json
{
  "error": {
    "code": "not_found",
    "message": "Product not found",
    "request_id": "example-request-id"
  }
}
```

- **400:** bad input; validation errors include a `details` list.
- **404:** missing product.
- **409:** duplicate ID or an outdated product version.
- **503:** DynamoDB is still throttling after the SDK's retries.
- **500:** another unexpected failure; internal details go in logs.

The machine-readable `code` identifies the kind of error. The `message` explains it to a person. The Lambda `request_id` connects the response to its CloudWatch log lines.

## Example — Investigate a failed request

Use the returned `request_id` with the saved request-ID query in CloudWatch Logs Insights, documented in [logs-insights.md](../logs-insights.md). The matching log identifies the operation and underlying error.

The SDK handles retries with backoff. Lambda's timeout is set to ten seconds to allow time for those attempts. Further retry and deadline controls remain planned in lesson 7, module 2.

## References

- [Response and error helpers](../../golang/internal/api/response.go) and [deployed API tests](../../golang/e2e/e2e_test.go).
- Detailed notes: [testing](../notes/05-1-testing.md), [error handling](../notes/05-2-error-handling.md), and the [new-project checklist](../notes/05-3-checklist.md).
- [Full build plan](../plan.md) · [All lesson summaries](./index.md) · [Next: lesson 6](./06-photos-and-caching.md).
