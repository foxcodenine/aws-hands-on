# Go package relationships

I have **ten Go programs** under [`cmd/`](../../golang/cmd/). Nine run as Lambdas. The tenth, `recommendations`, runs as an HTTP server in a Docker container. Each directory has its own `package main`. They share code from twelve packages under [`internal/`](../../golang/internal/).

## How the packages fit together

I read **A → B** as “A imports B”. For example, `repository → db` means the repository imports the package that creates my DynamoDB client. The arrows show code dependencies. For the order of an actual request, I use [Diagram 01](./01-architecture.md).

```mermaid
---
config:
  theme: base
  htmlLabels: false
  themeVariables:
    fontSize: 16px
    lineColor: "#475569"
    primaryTextColor: "#172033"
  flowchart:
    nodeSpacing: 24
    rankSpacing: 44
    padding: 10
    curve: linear
---
flowchart LR
    subgraph handlers["Handlers"]
        api["api<br/>API Gateway<br/>and photo<br/>queue handlers"]
        recommendationapi["recommendationapi<br/>HTTP routes<br/>and handlers"]
    end

    subgraph products["Product logic"]
        repository["repository<br/>Read and save<br/>products<br/>Manage cache"]
        recommend["recommend<br/>Find related<br/>products"]
        models["models<br/>Product data<br/>and input<br/>validation"]
    end

    subgraph helpers["Service clients and settings"]
        activity["activity<br/>Send views<br/>to Firehose"]
        storage["storage<br/>S3 links and<br/>photo keys"]
        cache["cache<br/>Cache strings<br/>in Valkey"]
        db["db<br/>DynamoDB client"]
        settings["settings<br/>Load settings<br/>from Parameter<br/>Store"]
        awsconfig["awsconfig<br/>AWS SDK<br/>retries and<br/>timeouts"]
    end

    api --> activity
    api --> storage
    api --> repository
    api --> models
    recommendationapi --> repository
    recommendationapi --> recommend
    recommend --> models
    repository --> models
    repository --> cache
    repository --> db
    repository --> settings
    storage --> awsconfig
    db --> awsconfig
    settings --> awsconfig

    subgraph startup["Shared startup code"]
        cmd["All 10 programs<br/>in cmd/"] --> logging["logging<br/>Set up<br/>JSON logs"]
    end

    classDef entry fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef application fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef helper fill:#e8f4ea,stroke:#397746,color:#1f2937
    classDef data fill:#f2ecfa,stroke:#76509d,color:#1f2937
    class cmd entry
    class api,recommendationapi,repository,recommend application
    class activity,storage,cache,db,settings,awsconfig,logging helper
    class models data
    style handlers fill:#f5f9ff,stroke:#416791,color:#1f2937
    style products fill:#f8f6fc,stroke:#76509d,color:#1f2937
    style helpers fill:#f4faf5,stroke:#397746,color:#1f2937
    style startup fill:#fffaf2,stroke:#b56516,color:#1f2937
```

**Why is logging separate?** Each program calls `logging.Setup()` at startup. That sets up Go’s default logger. The other packages can use `log/slog` directly without importing my `logging` package.

## Which packages does each program import?

Every row also imports `logging`. I’ve left out standard library, third-party and test-only imports. A direct import means the program itself names that package in a Go file.

| Program under `cmd/` | Other direct imports from `internal/` |
| --- | --- |
| `get_product` | `api`, `repository`, `activity`, `awsconfig` |
| `query_products`, `insert_product`, `update_product` | `api`, `repository` |
| `options` | `api` |
| `upload_url`, `image_url` | `api`, `repository`, `storage` |
| `process_image` | `api`, `repository` |
| `transform_views` | `activity`, `models`, `repository` |
| `recommendations` | `recommendationapi`, `repository` |

For example, `recommendations` imports `recommendationapi`. The handler in `recommendationapi` imports `recommend` to choose products. That makes `recommend` an **indirect dependency** of the program.

## How I follow the code

### 1. Reading a product and recording a view

[`get_product`](../../golang/cmd/get_product/main.go) creates the repository and passes it to [`api`](../../golang/internal/api/product_handler.go) through the `ProductStore` interface. The handler uses [`models`](../../golang/internal/models/) for product data and checks errors defined in `repository`, such as a missing product or a version conflict.

When `ACTIVITY_STREAM` is set, `get_product` uses [`awsconfig`](../../golang/internal/awsconfig/awsconfig.go) to build the Firehose client. It gives the handler an [`activity.Sender`](../../golang/internal/activity/activity.go) for successful reads. This is why the program imports `awsconfig` directly even though `activity` doesn’t.

Later, Firehose calls [`transform_views`](../../golang/cmd/transform_views/transform.go). Its handler lives in the program itself. It reads `activity.View` records and uses the repository to look up each product’s name and category.

### 2. Uploading a photo

Only `upload_url` and `image_url` create an S3 signer from [`storage`](../../golang/internal/storage/). They pass it to the [photo handler](../../golang/internal/api/image_handler.go) through the `ImageSigner` interface.

After an upload, [`ProductHandler.ProcessImageQueue`](../../golang/internal/api/image_queue_handler.go) reads the S3 notifications inside SQS messages. The handler uses `storage` to extract the product ID from the photo key and the repository to save the photo details. That’s why `process_image` can handle photo keys without importing `storage` directly.

### 3. Choosing recommendations

[`recommendationapi`](../../golang/internal/recommendationapi/handler.go) reads the viewed product and its category through `repository.Store`. It passes that data to [`recommend.ForProduct`](../../golang/internal/recommend/recommend.go), which removes the viewed product, sorts the others by ID and returns up to three. The selection code imports only `models` from my project.

## What the repository does for all three examples

- **DynamoDB** — [`repository.NewStore`](../../golang/internal/repository/new_store.go) asks [`db`](../../golang/internal/db/client.go) to create the client. The queries and writes live in [`repository`](../../golang/internal/repository/product_repo.go). Both `transform_views` and `recommendations` pass empty cache settings and use DynamoDB directly.
- **Valkey** — When a cache endpoint is set and the connection succeeds, [the cached repository](../../golang/internal/repository/cached_product_repo.go) decides what to cache, converts products to JSON and removes stale copies after writes. [`cache`](../../golang/internal/cache/) reads, saves and deletes strings. It doesn’t need to know what a product is.
- **Settings** — With Valkey connected, an empty `CONFIG_PATH` selects defaults. A configured path prepares a [settings refresher](../../golang/internal/settings/refresh.go). Reads call `Current()` and reuse settings for five minutes. Startup and writes don’t fetch parameter values. Parameter Store controls the cache switch and product lifetime. Lists last 30 minutes.
- **AWS clients** — `db`, `storage` and `settings` use the same `awsconfig.Load` helper as `get_product`. It sets a two-second HTTP timeout per attempt, up to three attempts and a maximum one-second wait between retries.

[Program entrypoints](../../golang/cmd/README.md) · [Logging setup](../../golang/internal/logging/logging.go) · [Diagram index](./diagrams.md)
