# Lesson 3 — First serverless API

**Status: complete.** This describes the API at the end of lesson 3.

The initial API exposed the product catalog through HTTP endpoints. API Gateway received each request and invoked the Go Lambda assigned to that route. At this stage, the three sample products were stored in memory.

```mermaid
flowchart LR
    Client --> Gateway["API Gateway"]
    Gateway --> Lambda["Go Lambda handler"]
    Lambda --> Catalog["In-memory catalog"]
```

## API routes

| HTTP request | Lambda | Behavior in lesson 3 |
|---|---|---|
| `GET /products` | `query_products` | List products; `?category=Electronics` filters the list |
| `GET /products/{id}` | `get_product` | Return one product or 404 |
| `POST /products` | `insert_product` | Placeholder returning 501 |
| `PUT /products/{id}` | `update_product` | Placeholder returning 501 |
| `OPTIONS /products` | `options` | Answer the browser's CORS preflight request |
| `OPTIONS /products/{id}` | `options` | Use the same preflight Lambda |

The initial API had **six method-and-path routes and five Lambdas**. One Lambda can serve several routes, as `options` does here.

## How a request works

For `GET /products/prod_001`:

1. API Gateway matches `GET /products/{id}` and passes `prod_001` to `get_product`.
2. The handler asks the repository for that product.
3. The repository reads the sample catalog.
4. The handler returns a status code, JSON body and response headers through API Gateway.

CORS headers let a browser check whether it may use the response. User sign-in comes later in phase 4.

## Key concepts

- `cmd/<function>/main.go` starts a Lambda. The request-handling code lives in `internal/api`.
- Go is compiled into a Linux binary named `bootstrap`, using Lambda's `provided.al2023` runtime.
- `build.sh` compiles the binaries. Terraform packages them and defines the AWS resources.
- A deployed API URL includes its stage, such as `/dev`.
- The in-memory catalog was a starting point. Lesson 4 moves the deployed API to DynamoDB.

## References

- [Handlers](../../golang/internal/api/README.md) and [in-memory catalog](../../golang/internal/repository/memory_product_repo.go).
- [Build script](../../golang/build.sh), [Lambda configuration](../../terraform/lambda.tf) and [API Gateway configuration](../../terraform/api_gateway.tf). These now also include later lessons.
- [Full build plan](../plan.md) · [All lesson summaries](./index.md) · [Next: lesson 4](./04-dynamodb-and-writes.md).
