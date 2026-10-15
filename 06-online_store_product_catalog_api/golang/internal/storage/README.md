# storage

I use this package to create temporary upload and download links for product photos in S3. The photos go directly between the client and S3.

## Files

- [client.go](./client.go) — creates the S3 client.
- [presigner.go](./presigner.go) — creates links and handles photo paths such as `products/prod_001/main.jpg`.
- [presigner_test.go](./presigner_test.go) — unit tests for links, photo paths and signing failures, without AWS.

The `upload_url` and `image_url` Lambdas use `Presigner` to make the links. `process_image` uses `ProductIDFromKey` to find which product an uploaded photo belongs to.

## Why two Content-Type helpers?

The SDK removes `Content-Type` when preparing an upload link. I put it back before signing:

- `addContentTypeStage` tells the SDK when to run our step.
- `setContentType` sets the header to `image/jpeg`.

Uploads must send `Content-Type: image/jpeg`. Upload and download links are set to last one hour (`URLLifetime`).

## Run the tests

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/storage
```
