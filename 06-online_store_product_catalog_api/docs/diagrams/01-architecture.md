# Overall application architecture

When I open a product page, my browser asks the catalog API for the product details and downloads the photo directly from S3 using a signed link. **DynamoDB holds the product record**, including the location of the photo. Valkey keeps temporary copies of product data so repeated reads can skip a database lookup.

Two things can happen in the background. When someone **changes** a product, DynamoDB Streams captures the change so I can log it and receive an email. When someone **views** a product, the API sends a separate event to Firehose so I can analyse visits without changing the product record.

I can follow each path below or jump to the [complete architecture map](#6-complete-application-architecture) to see how they fit together.

## 1. How a request reaches my catalog

```mermaid
flowchart LR
    client["Client"] --> gateway["API Gateway<br/>REST API"]
    gateway -->|"OPTIONS"| cors["options<br/>CORS preflight"]
    gateway -->|"Other routes"| api["Six Go Lambdas<br/>Product data<br/>and photo links"]
    api -->|"Cache settings"| settings["SSM<br/>Parameter Store"]
    api <-->|"Cached data"| cache[("ElastiCache<br/>Serverless<br/>Valkey")]
    api -->|"Read or write"| db[("DynamoDB<br/>Products table")]
    api -->|"Product found<br/>by ID"| views["Firehose<br/>Product views"]
    db -->|"Saved changes"| stream["DynamoDB<br/>Streams"]
    client <-->|"Signed links"| photos[("S3<br/>Private photos")]

    classDef compute fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef storage fill:#e8f4ea,stroke:#397746,color:#1f2937
    classDef service fill:#e8f1fc,stroke:#416791,color:#1f2937
    class api,cors compute
    class cache,db,photos storage
    class gateway,settings,views,stream service
```

My catalog has **nine Go Lambdas**. [API Gateway](./02-api-routes.md) calls seven. Lambda polls SQS for `process_image`, and Firehose calls `transform_views`. All nine write logs to CloudWatch Logs.

| What the client asks for | Which Lambda handles it |
| --- | --- |
| Read one product by ID | `get_product` |
| List all products or filter by category | `query_products` scans the table or queries its `category-index` |
| Create or update a product | `insert_product` or `update_product` |
| Get a signed upload or download link | `upload_url` or `image_url` |
| Check whether the browser can make a cross-origin request | `options` returns CORS headers without reading any products |

**Reads.** When caching is enabled, my Go repository checks Valkey first. On a miss or cache error, it reads DynamoDB and tries to cache the result. Lists last 30 minutes. A single product lasts one hour by default.

**Settings.** Parameter Store controls whether caching is enabled and how long a single product stays cached. Each Lambda environment reuses the settings for five minutes. If a refresh fails, it keeps the previous values or uses defaults.

**Writes.** I save to DynamoDB first, then delete affected cached copies. If deletion fails, I log a warning. An old copy can remain until it expires.

## 2. What happens when I upload a photo?

```mermaid
flowchart LR
    client["Client"] <-->|"Upload or download<br/>via a signed link"| photos[("S3 photo bucket<br/>Private with<br/>versioning")]
    photos -->|"New .jpg under<br/>products/"| queue["SQS<br/>Image uploads"]
    queue -->|"Lambda polls up to<br/>10 messages"| worker["process_image"]
    queue -->|"After 5 failed<br/>attempts"| dlq["SQS dead-letter<br/>queue"]
    worker -->|"Save key, size<br/>and upload time"| db[("DynamoDB<br/>Products")]
    worker -->|"Remove stale copies"| cache[("Valkey")]
```

I get a signed link from the API, valid for one hour. My client uploads `image/jpeg` directly to S3 at `products/{id}/main.jpg`. Downloads also go directly to the client.

Only the notification goes through SQS. `process_image` saves the photo details without downloading or resizing the photo. It reports failed message IDs so only those messages are retried. The dead-letter queue (DLQ) keeps repeated failures for inspection.

## 3. What happens when a product changes?

```mermaid
flowchart LR
    db[("DynamoDB<br/>Products")] --> stream["DynamoDB<br/>Streams<br/>Old and new<br/>values"]
    stream --> pipe["EventBridge<br/>Pipe"]
    pipe --> bus["EventBridge<br/>Catalog bus"]
    bus -->|"All events"| logs["CloudWatch<br/>Logs"]
    bus -->|"Product created<br/>or updated"| sns["SNS topic"]
    sns --> email["My email"]
```

Saving photo details also updates the product, so it follows this path too. I can compare the short email with the full event in CloudWatch. The Pipe and the rule that sends to SNS each have their own SQS dead-letter queue. [Product-change rules and retries](./33-product-change-events.md)

## 4. What happens when someone views a product?

When I open a product page, my API returns the product and sends a small event to Firehose to record the visit.

```mermaid
flowchart TD
    client["Customer"] -->|"GET /products/prod_001"| api["API Gateway"]
    api --> get["Lambda<br/>get_product"]
    get <-->|"Check cache first"| cache[("Valkey")]
    get <-->|"Read if not cached"| db[("DynamoDB<br/>Products")]
    get -->|"Through API Gateway"| response["Customer sees<br/>the product"]
    get -->|"Send a view event"| fire["Firehose"]
    fire -->|"Batch of views"| transform["Lambda<br/>transform_views"]
    transform <-->|"Look up name<br/>and category"| db
    transform -->|"Return results"| fire
    fire -->|"Save views"| bucket[("S3<br/>Activity bucket")]
```

- **For the customer**, `get_product` checks Valkey first. If caching is off or there’s no usable copy, it reads DynamoDB. A missing product returns 404 and sends no view.
- **For analytics**, `transform_views` reads DynamoDB because the view event has the product ID but no name or category. It looks up each product once per batch and adds those details when available. The customer doesn’t wait for this work.

If sending the event fails, I still return the product. I drop test views. Firehose saves valid views as compressed files under `product-views/` and malformed records under `errors/processing-failed/`.

## 5. Where do recommendations fit?

The optional recommendations service uses the same products table as the catalog. In the **planned Fargate setup**, my browser sends requests to a public load balancer. It forwards each request to a private Fargate task running my Go HTTP server.

The solid arrows follow a request. The dotted arrow shows how the task gets its container image from Amazon Elastic Container Registry (ECR) at startup. The registry has its own Terraform state so I can keep the image when I recreate the catalog.

```mermaid
flowchart LR
    browser["Browser"] -->|"HTTP 80"| alb["Public Application<br/>Load Balancer"]
    alb -->|"HTTP 8000"| task["Private ECS task<br/>on Fargate"]
    task -->|"Read by ID and category"| db[("DynamoDB<br/>Products")]
    ecr["ECR"] -.->|"Image at startup"| task
```

For `GET /recommendations/{id}`, my server reads DynamoDB directly, skips the viewed product and returns up to three others in the same category, sorted by ID. With the default `recommendations_platform = "none"`, the catalog runs without this service.

[Public and private networking](./34-public-and-private-networking.md) · [Load balancer and task security groups](./35-load-balancer-and-fargate-security-groups.md) · [ECS roles and permissions](./36-ecs-roles-and-permissions.md) · [ECS cluster, service, task definition and tasks](./37-ecs-cluster-service-and-tasks.md)

## 6. Complete application architecture

I start at **Client** and follow one path at a time. For example, I can follow `get_product` to the shared repository to see where the product comes from, then follow its other arrow to Firehose to see where the view is recorded.

- **Solid arrows** show the catalog connections. **Dotted arrows** and purple boxes show the planned Fargate path.
- **Orange** boxes are Go Lambdas. **Green** boxes store data or configuration. **Blue** boxes route requests, messages and events.
- **Pink** boxes are dead-letter queues (DLQs). Each holds messages that a particular part of the system couldn’t deliver or process.

```mermaid
---
config:
  theme: base
  htmlLabels: false
  themeVariables:
    fontSize: 18px
    clusterBkg: "#f8fafc"
    clusterBorder: "#94a3b8"
    lineColor: "#475569"
    edgeLabelBackground: "#ffffff"
    primaryColor: "#ffffff"
    primaryTextColor: "#172033"
    primaryBorderColor: "#64748b"
  flowchart:
    nodeSpacing: 22
    rankSpacing: 32
    padding: 9
    curve: linear
---
flowchart TD
    client["Client"]
    gateway["API Gateway"]
    client -->|"Catalog requests"| gateway

    subgraph api["Seven API Lambdas"]
        cors["options<br/>CORS preflight"]
        read["get_product<br/>Read one<br/>product"]
        list["query_products<br/>List or filter"]
        write["insert_product<br/>update_product<br/>Create or<br/>update"]
        links["upload_url<br/>image_url<br/>Sign photo<br/>links"]
    end
    gateway --> api

    subgraph photos["Photo uploads and downloads"]
        bucket[("S3 · Photos")]
        queue["SQS<br/>Image uploads"]
        worker["process_image<br/>Save photo<br/>details"]
        failed["SQS<br/>Photo DLQ"]
        bucket -->|"Upload notification"| queue
        queue -->|"Lambda polls"| worker
        queue -->|"Repeated failures"| failed
    end
    client <-->|"Signed link"| bucket

    repo["Shared Go<br/>repository<br/>code"]
    read --> repo
    list --> repo
    write --> repo
    links --> repo
    worker --> repo
    repo -->|"Cache settings"| settings["SSM<br/>Parameter<br/>Store"]
    repo <-->|"Read, save or<br/>remove copies"| cache[("Valkey")]
    repo -->|"Read or write"| db[("DynamoDB<br/>Products<br/>Key · id<br/>category-index")]

    subgraph views["Product views"]
        fire["Amazon Data<br/>Firehose"]
        transform["transform_views<br/>Add name<br/>and category"]
        activity[("S3 · Activity<br/>Views and<br/>errors")]
        fire <-->|"Batch and results"| transform
        fire -->|"Save files"| activity
    end
    read -->|"Successful read"| fire
    transform -->|"Look up products"| db

    subgraph changes["Product changes"]
        stream["DynamoDB<br/>Streams"]
        pipe["EventBridge<br/>Pipe"]
        bus["EventBridge<br/>Catalog bus"]
        rule["Product<br/>change rule"]
        topic["SNS topic"]
        stream --> pipe --> bus
        pipe -->|"Delivery failure"| pipeDLQ["SQS<br/>Pipe DLQ"]
        bus -->|"Create or update"| rule
        rule --> topic --> email["My email"]
        rule -->|"SNS delivery failure"| snsDLQ["SQS<br/>Target DLQ"]
        bus -->|"All events"| logs["CloudWatch<br/>Logs<br/>Catalog events<br/>and logs from<br/>9 Lambdas"]
    end
    db -->|"Saved changes"| stream

    subgraph recommendations["Recommendations<br/>Planned AWS service"]
        alb["Public load<br/>balancer"]
        tasks["Private ECS<br/>tasks on<br/>Fargate"]
        alb -.->|"HTTP 8000"| tasks
    end
    client -.->|"HTTP 80"| alb
    registry[("ECR<br/>Published<br/>image")] -.->|"Image at startup"| tasks
    tasks -.->|"Read by ID and category"| db

    classDef compute fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef storage fill:#e8f4ea,stroke:#397746,color:#1f2937
    classDef service fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef planned fill:#f5f3ff,stroke:#76509d,color:#1f2937,stroke-dasharray:5 4
    class cors,read,list,write,links,worker,transform compute
    class bucket,settings,cache,db,activity,logs,registry storage
    class gateway,queue,failed,fire,stream,pipe,bus,rule,topic,pipeDLQ,snsDLQ service
    class alb,tasks planned
    classDef failure fill:#fff1f2,stroke:#b45360,color:#1f2937
    class failed,pipeDLQ,snsDLQ failure
    style recommendations fill:#faf8ff,stroke:#8b76b3,stroke-dasharray:5 4
    style api fill:#fffbf5,stroke:#d69b58
    style repo fill:#fff,stroke:#475569,stroke-width:2px
```

The shared repository runs inside each Lambda that uses it. I drew it once so I can see which functions share the cache and database logic.

## Where I can follow the code

- **API and cache** · [Routes](../../terraform/api_gateway.tf) · [Lambdas](../../terraform/lambda.tf) · [Products](../../terraform/dynamodb.tf) · [Valkey](../../terraform/elasticache.tf) · [Settings](../../terraform/parameters.tf) · [Go repository](../../golang/internal/repository/cached_product_repo.go) · [Logging](../../golang/internal/logging/logging.go)
- **Photos** · [Signed links](../../golang/internal/api/image_handler.go) · [S3](../../terraform/s3.tf) · [Queues](../../terraform/sqs.tf)
- **Changes** · [Pipe](../../terraform/pipes.tf) · [EventBridge](../../terraform/eventbridge.tf) · [SNS](../../terraform/sns.tf)
- **Views** · [Product handler](../../golang/internal/api/product_handler.go) · [Firehose](../../terraform/firehose.tf) · [Transform](../../golang/cmd/transform_views/)
- **Recommendations** · [HTTP server](../../golang/cmd/recommendations/main.go) · [Selection logic](../../golang/internal/recommend/recommend.go) · [ECR](../../terraform/registry/ecr.tf) · [Terraform module call](../../terraform/recommendations.tf)
