# Lambda startup and reuse

The Lambda prepares its handler, repository and clients when its execution environment starts. Requests handled in that environment reuse those objects.

This example follows `get_product` with Valkey available and `CONFIG_PATH` set. The startup code is implemented; AWS configuration and deployment checks are still pending.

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
    setup["repository.NewStore<br/>Prepare DynamoDB and Valkey<br/>Select defaults or refresher"]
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

`main.go` reads `PRODUCTS_TABLE`, `CACHE_ENDPOINT` and `CONFIG_PATH`, then passes their values to `NewStore`. That function prepares the DynamoDB repository and Valkey connection, selects the settings and puts them together:

```go
return NewCachedProductRepository(store, valkey, cacheSettings), nil
```

If Valkey is unavailable or no cache endpoint is configured, `NewStore` returns the DynamoDB repository directly.

When Valkey is connected:

| `CONFIG_PATH` | Settings object | What `Current` does |
|---|---|---|
| Empty | Plain `settings.Settings` from `Defaults()` | Returns the defaults |
| Set | `*settings.Refresher`, prepared with a client and path | Reuses values or loads Parameter Store when due |

Preparing the client and refresher does not fetch parameter values.

## 2. Each request — use the prepared objects

For a product request with a valid ID:

```mermaid
sequenceDiagram
    participant H as Product handler
    participant R as CachedProductRepository
    participant S as settings.Refresher
    participant P as Parameter Store

    loop Each product request in this environment
        H->>R: GetProduct(ctx, id)
        R->>S: Current(ctx, now)
        opt First read or five minutes since the last attempt
            S->>P: GetParameters, with a one-second timeout
            P-->>S: Values or a read error
        end
        S-->>R: Current settings
        Note over R: Cache off: read DynamoDB.<br/>Cache on: check Valkey first, then DynamoDB on a miss.
        R-->>H: Product result or error
    end
```

The repository follows `CacheEnabled` and `ProductTTL`; lists keep thirty minutes. A failed settings read keeps previous values or defaults, and another attempt waits five minutes. [Cache-settings refresh](./32-cache-settings-refresh.md) shows that behavior in detail.

The next request can reuse the same handler, repository and connections. If AWS starts a new execution environment, startup runs again and creates a separate set of objects there.

## Current configuration and other Lambdas

- The code supports Parameter Store, but Terraform does not set `CONFIG_PATH` or create its AWS resources yet. With an empty path, the app uses defaults without reading Parameter Store.
- `upload_url` and `image_url` also prepare an S3 client and presigner at startup, then give the repository and signer to their image handler.
- `insert_product`, `update_product` and `process_image` use the same startup setup. Their write methods invalidate copies without fetching settings, including when caching is off.
- `options` only prepares logging and starts its handler; it needs no repository.

## Source files

- [get_product entrypoint](../../golang/cmd/get_product/main.go) — logging, environment variables and handler startup.
- [NewStore](../../golang/internal/repository/new_store.go) — create the repository and cache connection.
- [CachedProductRepository](../../golang/internal/repository/cached_product_repo.go) — cache product reads and invalidate copies after writes.
- [Diagram index](./diagrams.md) · [Go package relationships](./15-go-package-relationships.md).
