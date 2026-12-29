# Lambda startup and reuse

If I request `prod_001` and then `prod_002`, can my Lambda reuse its DynamoDB client? **Yes, if AWS sends both requests to the same execution environment.** My Go program starts once in that environment. Lambda calls the handler separately for each request.

I’ll follow `get_product` with Valkey available, Parameter Store configured and a Firehose sender ready.

## 1. What runs once at startup?

```mermaid
---
config:
  theme: base
  themeVariables:
    fontSize: 16px
    lineColor: "#475569"
    primaryTextColor: "#172033"
  flowchart:
    curve: linear
    rankSpacing: 32
---
flowchart LR
    subgraph startup["One execution environment for get_product"]
        main["main → run()<br/>Set up logging<br/>Read startup<br/>variables"]
        repo["NewStore<br/>Create a<br/>DynamoDB client<br/>Try Valkey"]
        settings["NewRefresher<br/>Keep the SSM<br/>client and use<br/>defaults"]
        handler["Create the<br/>product handler<br/>with the repo"]
        sender["Attach the<br/>Firehose sender<br/>if configured"]
        ready["lambda.Start<br/>Wait for<br/>requests"]
        main --> repo --> settings --> handler --> sender --> ready
    end

    classDef setup fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef objects fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef runtime fill:#e8f4ea,stroke:#397746,color:#1f2937
    class main setup
    class repo,settings,handler,sender objects
    class ready runtime
    style startup fill:#f8fafc,stroke:#64748b,color:#1f2937
```

In `run()`, I set up JSON logging and read the environment variables. I pass the repository from `repository.NewStore` to `api.NewProductHandler(repo)`. If Firehose is configured and ready, I set `handler.ActivitySender`. Finally, `lambda.Start(handler.Get)` tells Lambda which function to call for each request.

[Terraform](../../terraform/lambda.tf) supplies four values that [my Go program](../../golang/cmd/get_product/main.go) reads at startup.

| Environment variable | What I use it for | What happens if it’s empty? |
| --- | --- | --- |
| `PRODUCTS_TABLE` | Find my DynamoDB table | Startup stops with an error. |
| `CACHE_ENDPOINT` | Connect to Valkey over TLS | I use DynamoDB directly and skip cache settings. |
| `CONFIG_PATH` | Find the two cache settings in Parameter Store | With Valkey connected, I use the defaults. Caching is on and a product lasts one hour. |
| `ACTIVITY_STREAM` | Send product views to Firehose | The handler still returns products and skips sending views. |

### What does the repository keep?

When Valkey connects, [`NewStore`](../../golang/internal/repository/new_store.go) combines three objects.

```go
return NewCachedProductRepository(store, valkey, cacheSettings), nil
```

- `store` reads and writes products in DynamoDB.
- `valkey` reads, saves and removes cached copies.
- `cacheSettings` supplies the cache switch and product lifetime. With `CONFIG_PATH` set, `NewStore` creates a Parameter Store client and gives it to `settings.NewRefresher`. **The first product read fetches the values.**

If the Valkey connection fails, I log a warning and use DynamoDB directly. If I can’t create the configured Parameter Store client, startup fails. If loading the AWS configuration for Firehose fails, I log a warning and continue without a sender.

## 2. What runs for each request?

The same handler now receives two requests one minute apart. In this example both products exist. I’m showing the calls that explain what gets reused.

```mermaid
sequenceDiagram
    participant H as handler.Get
    participant R as Cached repository
    participant S as Settings refresher
    participant P as Parameter Store
    participant F as Firehose

    Note over H,F: First request · prod_001
    H->>R: GetProduct(prod_001)
    R->>S: Current(ctx, now)
    S->>P: GetParameters
    P-->>S: Cache switch and product lifetime
    S-->>R: Settings
    R-->>H: Product 001
    H->>F: Send view for prod_001
    Note over H: Return HTTP 200

    Note over H,F: One minute later · same environment
    H->>R: GetProduct(prod_002)
    R->>S: Current(ctx, now)
    S-->>R: Reuse settings from memory
    R-->>H: Product 002
    H->>F: Send view for prod_002
    Note over H: Return HTTP 200
```

**Why is the second request shorter?** The refresher already has the settings in memory. It still checks the time on each read. The first read at least five minutes after the last attempt triggers another fetch. There’s no background timer.

| Time in this environment | What happens on a product read? |
| --- | --- |
| 10:00 | First read. I allow up to one second to fetch settings. |
| 10:01 | I reuse the settings. I still look up the requested product. |
| 10:06 | The next read is due for a refresh. If it fails, I keep the previous values or defaults. |
| 10:07 | I reuse those values. After the 10:06 attempt, the earliest retry is 10:11. |

### Where does each product come from?

When caching is enabled, the repository checks Valkey first. On a miss or cache error, it reads DynamoDB and tries to save a copy. With caching disabled, it goes straight to DynamoDB. `ProductTTL` controls how long a single product stays in Valkey. Lists have a separate 30-minute lifetime.

After a successful lookup, the handler builds the response and tries to send one view, even on a cache hit. It allows up to 500 ms or the remaining request time, whichever is shorter. If sending fails, I log a warning and still return the product. A missing product returns 404 without sending a view.

## 3. What happens if AWS starts another environment?

Each environment gets its own handler, clients and settings refresher. A new environment runs startup again and fetches settings on its first cached repository read. Both environments can reach the same Valkey cache and DynamoDB table.

That’s why a **warm invocation** can still miss the cache, and a **cold start** can still find a product in Valkey. Warm and cold describe the execution environment. A cache hit or miss describes the product lookup.

## How my other Lambdas differ

| Lambda | What I prepare once | What happens on each invocation |
| --- | --- | --- |
| `query_products` | Product repository and handler | Read all products or one category using the current cache settings. |
| `upload_url`, `image_url` | Repository, S3 client and presigner | Look up the product and sign a fresh photo link. |
| `insert_product`, `update_product` | Product repository and handler | Save the change and clear affected cached copies. |
| `process_image` | Product repository and queue handler | Process SQS messages, save photo details and report failed message IDs. |
| `options` | JSON logging and the CORS handler | Return preflight headers without a repository. |
| `transform_views` | DynamoDB-only repository and transform handler | Create a fresh lookup map for each Firehose batch. Reuse a product lookup only within that batch. |

When Valkey is connected, product and photo writes clear stale copies even if cache reads are switched off. The write methods don’t fetch settings.

## Where I can follow the code

- [Cached product reads and writes](../../golang/internal/repository/cached_product_repo.go) · [Settings refresher](../../golang/internal/settings/refresh.go) · [Parameter Store configuration](../../terraform/parameters.tf)
- [Product handler and view sender](../../golang/internal/api/product_handler.go) · [Firehose batch transform](../../golang/cmd/transform_views/transform.go) · [All entrypoints](../../golang/cmd/)
- [Diagram 15 · Go packages](./15-go-package-relationships.md) · [Diagram 32 · Cache settings](./32-cache-settings-refresh.md) · [Diagram index](./diagrams.md)
