# api

I use this package for the product API, S3 photo-upload notifications from SQS, and the recommendations HTTP routes. The handlers validate input, call the repository or photo signer, and build responses.

## Files

- [response.go](./response.go) — API Gateway responses, CORS headers, error codes, and Lambda request IDs.
- [request_context.go](./request_context.go) — reserves one second before Lambda's deadline for returning a result.
- [options.go](./options.go) — answers the browser's CORS preflight check with an empty `200` response.
- [product_handler.go](./product_handler.go) — reads, lists, creates and updates products. `ProcessImage` also saves uploaded photo details.
- [image_handler.go](./image_handler.go) — returns temporary S3 upload and download links.
- [image_queue_handler.go](./image_queue_handler.go) — handles SQS batches containing S3 upload notifications and returns the IDs of messages that need a retry.
- [recommendation_handler.go](./recommendation_handler.go) — registers the Go HTTP routes and returns recommendations as JSON.

## Where it fits

- **Product and photo requests.** API Gateway selects the Lambda. The Lambda calls a handler here with the API Gateway event.
- **Photo uploads.** S3 sends a notification to SQS. Lambda polls the queue and invokes [`process_image`](../../cmd/process_image/main.go) with a batch. The entrypoint calls `ProcessImageQueue` here to save the photo details.
- **Recommendations.** Go's `http.ServeMux` selects a handler using the HTTP method and path. The handler reads an `http.Request` and writes the status and JSON to an `http.ResponseWriter`.

The [`transform_views` Lambda](../../cmd/transform_views/transform.go) handles Firehose batches in its own entrypoint folder. The [entrypoint guide](../../cmd/README.md) shows where each Lambda starts.

`ProductStore` and `ImageSigner` list the operations the handlers need, letting unit tests use simple replacements. The product API and the recommendations handler share `ProductStore`.

The [repository package](../repository/README.md) handles product storage and caching. The [storage package](../storage/README.md) creates the S3 links.

The product and photo Lambda handlers use a request context with a deadline one second before Lambda's. They pass it to repository and signing calls and release its timer when they return. `ProcessImage` shares that context across the S3 records in a notification. For local calls and tests without a deadline, `requestContext` keeps the supplied context. The recommendations handler passes the HTTP request context to the repository.

## Products and photos

- New products get a server-generated ID and version `1`.
- Updating a product requires the version the client last read. An outdated version returns `409 Conflict`.
- Photos travel directly between the client and S3, not through Lambda. Uploads require the Content-Type returned with the link.
- After an upload, `ProcessImage` saves the photo's key, size and upload time without changing the product version. A download link requires a saved photo key.

A successful `GET /products/{id}` sends a `product_view` when the activity sender is configured. The `X-Traffic-Source: e2e` header marks the view as test traffic. I give the send up to 500 ms within the request deadline. If the send fails, I log a warning and still return the product. [Streaming notes](../../../docs/notes/09-1-streaming.md)

## Recommendations

- `GET /health` returns `200` with `{"status":"ok"}` so the load balancer can check that the server answers.
- `GET /recommendations/{id}` reads the product and its category, then calls [`recommend.ForProduct`](../recommend/recommend.go) to pick up to three other products. It returns a JSON array, or `404` if the requested product is missing.

## Errors

Both APIs use an `error` object with `code` and `message`. Catalog validation errors also include `details`. In a catalog error, `request_id` identifies the Lambda invocation when available.

The DynamoDB repository returns `ErrUnavailable` for throttling and timeouts, including an expired request deadline. The catalog handler answers `503` with `service_unavailable`, the existing try-again-later message and the request ID. Other catalog repository or signing failures return `500`. The catalog handlers log the underlying error and give the client a generic message. The recommendations handler returns a generic `500` for repository errors.

## Tests

The unit tests cover responses, CORS, product requests, photo handling, request deadlines, and the recommendation routes. They use an in-memory repository and plain structs with fixed data or recorded contexts. The recommendations tests use `httptest` to send requests through the router.

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/api
```
