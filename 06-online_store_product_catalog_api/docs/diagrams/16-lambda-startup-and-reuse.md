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
return NewCachedProductRepository(store, valkey, settings.Defaults()), nil
```

If Valkey is unavailable or no cache endpoint is configured, `NewStore` returns the DynamoDB repository directly.

## 2. Each request — use the prepared objects

For a product request with a valid ID:

```mermaid
sequenceDiagram
    participant H as Product handler
    participant R as CachedProductRepository
    participant S as settings.Settings

    loop Each product request in this environment
        H->>R: GetProduct(ctx, id)
        R->>S: Current(ctx, now)
        S-->>R: Cache enabled, product TTL one hour
        Note over R: Check Valkey first.<br/>On a miss or cache error, read DynamoDB.
        R-->>H: Product result or error
    end
```

The repository follows the settings it receives. Startup currently supplies `settings.Defaults()`, so product copies last one hour; lists last thirty minutes. `Settings.Current` returns those values directly. The [Parameter Store refresher](./32-cache-settings-refresh.md) will be passed through startup in step 3b.

The next request can reuse the same handler, repository and connections. If AWS starts a new execution environment, startup runs again and creates a separate set of objects there.

## Current configuration and other Lambdas

- The app uses default settings and makes no Parameter Store calls yet.
- `upload_url` and `image_url` also prepare an S3 client and presigner at startup, then give the repository and signer to their image handler.
- Write handlers use the prepared repository too. Their write methods invalidate affected cached copies, even when caching is off.
- `options` only prepares logging and starts its handler; it needs no repository.

## Source files

- [get_product entrypoint](../../golang/cmd/get_product/main.go) — logging, environment variables and handler startup.
- [NewStore](../../golang/internal/repository/new_store.go) — create the repository and cache connection.
- [CachedProductRepository](../../golang/internal/repository/cached_product_repo.go) — cache product reads and invalidate copies after writes.
- [Diagram index](./diagrams.md) · [Go package relationships](./15-go-package-relationships.md).
