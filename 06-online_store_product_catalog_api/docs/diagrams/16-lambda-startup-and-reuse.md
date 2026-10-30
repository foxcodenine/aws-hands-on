# Lambda startup and reuse

The Lambda prepares its handler, repository and settings when its execution environment starts. Requests handled in that environment reuse those objects.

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
    setup["repository.NewStore<br/>Create the repository,<br/>cache and settings object"]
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

`main.go` reads `CONFIG_PATH` and passes it to `NewStore`. When preparing the cached repository, `NewStore` creates the settings object and stores it alongside the DynamoDB repository and Valkey connection:

```go
return NewCachedProductRepository(store, valkey, cachedSettings), nil
```

| Configuration | Settings object created |
|---|---|
| `CONFIG_PATH` empty | `NewFixedSettings(Defaults)` — use fixed defaults |
| `CONFIG_PATH` provided | `NewCachedSettings(...)` — prepare to load settings from Parameter Store on the first read |

If Valkey is unavailable or no cache endpoint is configured, `NewStore` returns the DynamoDB repository directly and skips the settings setup.

## 2. Each request — use the prepared objects

For a product request with a valid ID:

```mermaid
sequenceDiagram
    participant H as Product handler
    participant R as CachedProductRepository
    participant S as CachedSettings

    loop Each product request in this environment
        H->>R: GetProduct(ctx, id)
        R->>S: Get(ctx, time.Now())
        S-->>R: Settings: CacheOn and ProductTTL
        Note over R: Use CacheOn to choose cache or DynamoDB.<br/>Use ProductTTL when caching a product.
        R-->>H: Product result or error
    end
```

The repository asks for settings with this line:

```go
currentSettings := r.settings.Get(ctx, time.Now())
```

`Get` returns fixed settings or the saved settings. When a refresh is due, it calls `ParameterStore.Load` before returning. The repository uses the resulting Go values.

With a loader configured, the first read loads settings and the next read after five minutes tries a refresh. There is no background timer. See [Cache-settings refresh](./32-cache-settings-refresh.md) for the refresh flow and failure timeline.

The next request can reuse the same handler, repository, connections and settings object. If AWS starts a new execution environment, startup runs again and creates a separate set of objects there.

## Current configuration and other Lambdas

- Terraform currently leaves `CONFIG_PATH` unset, so the cached repository uses fixed defaults. Parameter Store loading exists in Go; its AWS resources, permissions and endpoint remain pending in lesson 7.
- `upload_url` and `image_url` also prepare an S3 client and presigner at startup, then give the repository and signer to their image handler.
- Write handlers use the prepared repository too. Their write methods invalidate cached copies without loading settings.
- `options` only prepares logging and starts its handler; it needs no repository or settings.

## Source files

- [get_product entrypoint](../../golang/cmd/get_product/main.go) — logging, environment variables and handler startup.
- [NewStore](../../golang/internal/repository/new_store.go) — create the repository and settings.
- [CachedProductRepository](../../golang/internal/repository/cached_product_repo.go) — use settings during product reads.
- [Settings package](../../golang/internal/settings/README.md) — fixed settings and refresh behavior.
- [Diagram index](./diagrams.md) · [Go package relationships](./15-go-package-relationships.md).
