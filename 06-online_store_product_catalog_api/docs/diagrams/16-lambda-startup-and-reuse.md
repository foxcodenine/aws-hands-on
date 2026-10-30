# Lambda startup and reuse

The Lambda prepares its handler, repository and clients when its execution environment starts. Requests handled in that environment reuse those objects.

This example follows `get_product` with Valkey available.

## 1. Startup — prepare the objects once

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    curve: linear
---
flowchart LR
    main["main.go: run()<br/>Set up logging<br/>Read environment variables"]
    setup["repository.NewStore<br/>Create the repository<br/>and connect the cache"]
    handler["NewProductHandler(repo)<br/>Give the prepared<br/>repository to the handler"]
    ready["lambda.Start(handler.Get)<br/>Start handling requests"]

    main --> setup --> handler --> ready

    classDef startup fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef repository fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef runtime fill:#e8f4ea,stroke:#397746,color:#1f2937;
    class main startup;
    class setup,handler repository;
    class ready runtime;
```

`main.go` passes the table name and cache address to `NewStore`. That function prepares the DynamoDB repository and Valkey connection, then puts them together:

```go
return NewCachedProductRepository(store, valkey), nil
```

If Valkey is unavailable or no cache endpoint is configured, `NewStore` returns the DynamoDB repository directly.

## 2. Each request — use the prepared objects

For a product request with a valid ID:

```mermaid
sequenceDiagram
    participant H as Product handler
    participant R as CachedProductRepository

    loop Each product request in this environment
        H->>R: GetProduct(ctx, id)
        Note over R: Check Valkey first.<br/>On a miss or cache error, read DynamoDB.
        R-->>H: Product result or error
    end
```

The cache uses fixed lifetimes: one hour for products and thirty minutes for lists. The rebuilt [settings package](../../golang/internal/settings/README.md) can load values once, but the app does not call it yet. [Cache-settings refresh](./32-cache-settings-refresh.md) remains planned work.

The next request can reuse the same handler, repository and connections. If AWS starts a new execution environment, startup runs again and creates a separate set of objects there.

## Current configuration and other Lambdas

- There are no Parameter Store calls or runtime cache settings in the current app.
- `upload_url` and `image_url` also prepare an S3 client and presigner at startup, then give the repository and signer to their image handler.
- Write handlers use the prepared repository too. Their write methods invalidate affected cached copies.
- `options` only prepares logging and starts its handler; it needs no repository.

## Source files

- [get_product entrypoint](../../golang/cmd/get_product/main.go) — logging, environment variables and handler startup.
- [NewStore](../../golang/internal/repository/new_store.go) — create the repository and cache connection.
- [CachedProductRepository](../../golang/internal/repository/cached_product_repo.go) — cache product reads and invalidate copies after writes.
- [Diagram index](./diagrams.md) · [Go package relationships](./15-go-package-relationships.md).
