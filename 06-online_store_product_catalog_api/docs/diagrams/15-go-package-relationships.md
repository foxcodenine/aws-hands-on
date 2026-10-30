# Go package relationships

I use this map to see how my Go code fits together. `cmd/*` groups eight separate Lambda
programs, each with its own `package main`. The other boxes are packages under `internal/`.

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    nodeSpacing: 26
    rankSpacing: 40
---
flowchart LR
    cmd["cmd/*<br/>Start the 8 Lambdas"]

    subgraph internal_packages["internal/"]
        api["api<br/>Request and event<br/>handlers"]
        repository["repository<br/>Read and save products<br/>Manage cached copies"]
        models["models<br/>Product data<br/>and input validation"]
        storage["storage<br/>S3 links<br/>and photo keys"]
        cache["cache<br/>Get, set and delete<br/>cached strings"]
        db["db<br/>Create the<br/>DynamoDB client"]
        settings["settings<br/>Cache options<br/>and runtime refresh"]
        logging["logging<br/>Set up JSON logs"]
    end

    cmd --> api
    cmd --> repository
    cmd --> storage
    cmd --> logging

    api --> repository
    api --> models
    api --> storage

    repository --> models
    repository --> cache
    repository --> db
    repository --> settings

    classDef entry fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef application fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef helper fill:#e8f4ea,stroke:#397746,color:#1f2937;
    classDef data fill:#f2ecfa,stroke:#76509d,color:#1f2937;

    class cmd entry;
    class api,repository application;
    class storage,cache,db,settings,logging helper;
    class models data;
    style internal_packages fill:#fafafa,stroke:#6b7280,color:#1f2937;
```

`A → B` means code in A imports package B. These are code dependencies, not the order of
an API request. Standard-library, third-party and test-only imports are left out.

## How I read it

- `cmd/*` prepares logging, repositories and photo signers, then gives them to the handlers.
  Not every program needs all of these: `options` only uses `api` and `logging`; only
  `upload_url` and `image_url` create a photo signer.
- `api` handles requests and S3 events. It uses `models` for product data and validation,
  `repository` for shared errors, and `storage` for photo keys. Product operations and link
  signing go through its `ProductStore` and `ImageSigner` interfaces, supplied by `cmd/*`.
- `repository.NewStore` creates the DynamoDB repository, adding Valkey caching when available.
  It uses `db` to create the DynamoDB client. The product queries and writes stay in
  `repository`, not `db`.
- `repository` decides what to cache and converts products to JSON. `cache` only reads,
  saves and deletes strings; it does not import `models`. The repository asks `settings`
  for the cache switch and product TTL. Lists keep a thirty-minute lifetime.
- `models` is shared by the handlers and repository. It does not depend on the other
  application packages.
- `logging.Setup` configures Go's default logger. Other packages use the standard
  `log/slog` package, so they do not need to import `logging` themselves.

The entrypoints read `CONFIG_PATH` and pass it to `NewStore`. When Valkey is connected, an empty path supplies `settings.Defaults()`; a set path prepares a `Refresher` for Parameter Store loading and five-minute reuse. The repository calls `Current` during reads. Startup and write operations do not fetch parameter values. The local build script check and AWS configuration remain pending.

## Source files

- Startup: [cmd/](../../golang/cmd/).
- Handlers and data: [api](../../golang/internal/api/README.md), [models](../../golang/internal/models/README.md).
- Products and caching: [NewStore](../../golang/internal/repository/new_store.go), [repository](../../golang/internal/repository/README.md), [db](../../golang/internal/db/README.md), [cache](../../golang/internal/cache/README.md), [settings](../../golang/internal/settings/README.md).
- Photos and logs: [storage](../../golang/internal/storage/README.md), [logging](../../golang/internal/logging/README.md).
