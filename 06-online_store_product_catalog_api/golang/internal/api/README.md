# api

I use this package to handle product API requests and S3 photo-upload events. It validates input, calls the repository or photo signer, and builds API responses.

## Files

- [response.go](./response.go) — shared JSON responses, CORS headers, error messages and Lambda request IDs.
- [request_context.go](./request_context.go) — reserves one second before Lambda's deadline for returning a result.
- [options.go](./options.go) — answers the browser's CORS preflight check with an empty `200` response.
- [product_handler.go](./product_handler.go) — reads, lists, creates and updates products. `ProcessImage` also saves uploaded photo details.
- [image_handler.go](./image_handler.go) — returns temporary S3 upload and download links.

## Where it fits

The Lambda entrypoints in [cmd/](../../cmd/) create the handlers with a repository and signer. `ProductStore` and `ImageSigner` list the methods needed, letting unit tests use simple replacements.

The [repository package](../repository/README.md) handles product storage and caching. The [storage package](../storage/README.md) creates the S3 links.

Each product and photo handler prepares one request context and passes it to repository and signing calls. Its deadline is one second before Lambda's, and the handler releases its timer when it returns. `ProcessImage` shares that context across the whole event. Contexts without deadlines stay unchanged for local calls and tests.

## Products and photos

- New products get a server-generated ID and version `1`.
- Updating a product requires the version the client last read. An outdated version returns `409 Conflict`.
- Photos travel directly between the client and S3, not through Lambda. Uploads require the Content-Type returned with the link.
- After an upload, `ProcessImage` saves the photo's key, size and upload time without changing the product version. A download link requires a saved photo key.

A successful `GET /products/{id}` sends a `product_view` when the activity sender is configured. The `X-Traffic-Source: e2e` header marks the view as test traffic. I give the send up to 500 ms within the request deadline. If the send fails, I log a warning and still return the product. [Streaming notes](../../../docs/notes/09-1-streaming.md)

## Errors

API error responses contain an `error` object with `code` and `message`. Validation errors also include `details`. When available, `request_id` identifies the Lambda invocation, not the user.

The DynamoDB repository returns `ErrUnavailable` for throttling and timeouts, including an expired request deadline. The handler answers `503` with `service_unavailable`, the existing try-again-later message and the request ID. Other repository or signing failures return `500`. Internal error details stay in the logs, not the response.

## Tests

The unit tests cover responses, CORS, product requests, photo handling and request deadlines. They use an in-memory repository and plain structs with fixed data or recorded contexts, without AWS calls.

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/api
```
