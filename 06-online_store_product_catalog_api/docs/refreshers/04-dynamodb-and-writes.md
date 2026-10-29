# Lesson 4 — Persistent products and safe writes

**Status: complete.** DynamoDB replaced the deployed API's in-memory catalog. The `POST` and `PUT` endpoints create and update persistent product records.

```mermaid
flowchart LR
    Gateway["API Gateway"] --> Handler["Go handler"]
    Handler --> Repository["ProductRepository"]
    Repository --> DynamoDB["Products table"]
```

## Module 1 — DynamoDB reads

The products table uses `id` as its primary key. A global secondary index, **`category-index`**, supports product lookups by category.

| API request | DynamoDB operation | What it reads |
|---|---|---|
| `GET /products/{id}` | `GetItem` | One product using its ID |
| `GET /products` | `Scan` | Products from the table |
| `GET /products?category=Electronics` | `Query` | Matching entries in `category-index` |

The current list methods read one page; pagination is not implemented. The all-products scan is suitable for the small sample catalog.

## Module 2 — Validation and writes

- **POST:** validates the input, generates an ID, and creates a product with version `1`. A client-supplied ID is rejected.
- **PUT:** validates the input and updates an existing product using the version the client last read.
- **Validation:** requires a nonempty title and description, a positive price and an allowed category. Invalid input returns 400.
- **Conditional writes:** reject duplicate product IDs and prevent updates from creating missing products.
- **Audit fields:** record creation and update metadata. Before authenticated users are added, the recorded identity can be `unknown`.

## Example — Concurrent updates

1. Both read version `1`.
2. The first update supplies version `1`, succeeds, and stores version `2`.
3. The second update still supplies version `1`, so the API returns **409 Conflict**.

This is **optimistic locking**: a version check confirms that the product has not changed since the client read it.

## Key concepts

- The handler manages HTTP input and responses. The repository manages DynamoDB calls and write conditions.
- Lambda execution roles control AWS access: read functions use the read role; insert and update use the writer role.
- The in-memory repository stays available for unit tests.
- The seed script loads three sample products. Re-running it replaces those sample items.

## References

- [Product model](../../golang/internal/models/product.go) and [input rules](../../golang/internal/models/product_input.go).
- [DynamoDB repository](../../golang/internal/repository/product_repo.go), [table and index](../../terraform/dynamodb.tf), and [Lambda roles](../../terraform/iam.tf).
- [Seed script](../../scripts/seed-products.sh) · [Full build plan](../plan.md).
- [All lesson summaries](./index.md) · [Next: the pipeline interlude](./ci-pipeline.md).
