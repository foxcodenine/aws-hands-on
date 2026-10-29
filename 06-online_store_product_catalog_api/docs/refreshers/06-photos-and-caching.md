# Lesson 6 — Product photos and caching

**Status: complete.** Product photos are stored in S3, and Valkey caches product reads. DynamoDB holds the product records.

## Module 1 — Product photos in S3

Creating a product and adding its photo are separate operations:

1. **Create the product:** `POST /products` saves the product details in DynamoDB and returns its ID.
2. **Add a photo:** use that ID to request an upload link, then upload the file to S3. After the upload, the photo handler updates the existing product with the photo details.

A product can exist without a photo. The same upload process can add or replace its photo later.

S3 stores the actual photo file. DynamoDB stores the product details and, once a photo is linked, its `image_key`: the photo's location inside the private S3 bucket.

Two Lambdas handle different parts of an upload:

| Lambda | Responsibility |
|---|---|
| `upload_url` | Create a temporary link allowing the client to upload a product photo |
| `process_image` | Update the product's photo details after S3 receives the file |

### Example — Upload a photo for product `prod_001`

1. **Request an upload link from the API.** The client calls `POST /products/prod_001/upload-url`. API Gateway invokes `upload_url`, which returns a presigned URL: a link containing temporary permission to upload to `products/prod_001/main.jpg`. This request contains no photo.

2. **Upload the file directly to S3.** The client makes a second request: `PUT` to the returned URL, with `Content-Type: image/jpeg` and the photo bytes as the body. S3 stores the file. The photo bytes do not pass through API Gateway or Lambda.

3. **Notify the photo handler.** The bucket's notification configuration makes S3 invoke `process_image` when a matching object is created. The event contains upload information, including the object key and size; it does not contain the photo bytes.

4. **Save the photo details on the product.** `process_image` extracts `prod_001` from the object key and updates that product in DynamoDB with `image_key`, `image_size` and `image_uploaded_at`. This update runs asynchronously and may finish shortly after the upload succeeds.

The result is a photo file in S3 and a product record in DynamoDB that references it through `image_key: products/prod_001/main.jpg`.

### Download links and storage settings

For a download, the client calls `GET /products/{id}/image-url`. The `image_url` Lambda signs a download link; the client downloads from S3.

Upload and download links are configured for one hour using `URLLifetime`. The photo bytes travel between the client and S3. The API handles the links and metadata.

The bucket blocks public access. Signing uses the photo Lambda's IAM permissions. Versioning keeps earlier uploads, and lifecycle rules move or expire objects based on age. Destroying the dev stack also removes the bucket's photos and versions.

## Module 2 — Product caching with Valkey

`CachedProductRepository` wraps the DynamoDB repository and adds caching behind the same repository methods. The handlers continue using that interface.

```mermaid
flowchart LR
    Read["Product read"] --> Cache["Valkey cache"]
    Cache -->|Hit| Response["Return result"]
    Cache -->|Miss or cache error| DynamoDB
    DynamoDB --> Response
```

- A **hit** returns a cached copy.
- A **miss** reads DynamoDB and tries to save a copy for later requests.
- A successful write deletes the cached copies it makes outdated. The next read can load fresh data.
- A cache failure logs a warning and falls back to DynamoDB. Failed cache deletion can leave an old copy until its TTL expires.

**TTL** means time to live: how long a cached copy may remain. Product copies default to one hour; lists use thirty minutes. Lesson 7 adds runtime control of the product TTL and cache on/off switch.

## Private networking

ElastiCache Serverless for Valkey uses private networking. The Lambdas connect to the VPC through two private subnets to reach the cache.

| Component | Purpose in 06 |
|---|---|
| VPC and private subnets | Provide the network used to reach the cache |
| Security groups | Allow the Lambda group to connect to the cache's permitted ports |
| DynamoDB gateway endpoint | Provide a route to DynamoDB without internet access |
| IAM execution roles | Grant permission to perform the DynamoDB and S3 actions |

AWS API calls require network connectivity and IAM permissions. The gateway endpoint provides private access from the subnets to the regional DynamoDB service.

## Routes, Lambdas and permissions after this lesson

- **Ten HTTP routes**, including four `OPTIONS` routes sharing the `options` Lambda.
- **Seven API Lambdas**, with seven API Gateway invocation permissions: one per function, covering its routes.
- **One additional Lambda**, `process_image`, called by S3 with a separate S3 invocation permission. That makes eight Lambdas in total.

An **invocation permission** lets API Gateway or S3 call a Lambda. An **execution role** grants that Lambda access to services while its code runs. Several Lambdas can share an execution role.

## Validation

Deployment checks verified photo upload and download, the S3 event updating DynamoDB, and cache hits and misses in logs. Cache usage was checked explicitly because API requests can still succeed through the DynamoDB fallback when the cache fails.

## References

- [Photo signing](../../golang/internal/storage/README.md), [S3 bucket and trigger](../../terraform/s3.tf), and [cache wrapper](../../golang/internal/repository/cached_product_repo.go).
- [VPC configuration](../../terraform/vpc.tf), [ElastiCache configuration](../../terraform/elasticache.tf), and [invocation-permission diagram](../diagrams/06-invocation-permissions.md).
- Detailed notes: [S3](../notes/06-1-s3.md), [VPC](../notes/06-2-vpc.md), [security groups](../notes/06-2-security-groups.md), and [caching](../notes/06-2-caching.md).
- [All lesson summaries](./index.md) · [Next: lesson 7](./07-runtime-settings.md).
