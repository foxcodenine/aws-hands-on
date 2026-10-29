# Overall application architecture

I use this map to connect the resources configured in Terraform to the work done by my Go Lambdas.
It shows application connections, not deployment order or the VPC layout.

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    nodeSpacing: 20
    rankSpacing: 30
    curve: linear
---
flowchart LR
    client["Client"]
    gateway["API Gateway<br/>REST API"]

    subgraph lambdas["AWS Lambda - 8 Go functions"]
        direction TB

        subgraph product_api["Product API - 6 functions"]
            direction TB

            subgraph read_products["Read products"]
                direction LR
                get_product["get_product<br/>Read one"]
                query_products["query_products<br/>List or filter"]
                get_product ~~~ query_products
            end

            subgraph write_products["Write products"]
                direction LR
                insert_product["insert_product<br/>Create"]
                update_product["update_product<br/>Update"]
                insert_product ~~~ update_product
            end

            subgraph photo_links["Photo links"]
                direction LR
                upload_url["upload_url<br/>Upload link"]
                image_url["image_url<br/>Download link"]
                upload_url ~~~ image_url
            end

            %% Invisible links keep the pairs in order; they are not function calls.
            read_products ~~~ write_products
            write_products ~~~ photo_links
        end

        options["options<br/>CORS preflight"]
        process_image["process_image<br/>Save photo details"]
    end

    products[("DynamoDB<br/>Products table<br/>category-index")]
    cache[("ElastiCache<br/>Serverless Valkey")]
    photos[("S3<br/>Private photos<br/>Versioned bucket")]
    logs["CloudWatch Logs"]

    client <-->|"API calls"| gateway
    gateway -->|"Product routes"| product_api
    gateway -->|"Preflight checks"| options

    product_api -->|"Read or write"| products
    product_api -->|"Use cached copies"| cache

    client <-->|"Photo transfers<br/>using signed links"| photos
    photos -->|"Upload event"| process_image
    process_image -->|"Save photo details"| products
    process_image -->|"Delete cached copies"| cache

    lambdas -.->|"Logs from all 8"| logs

    classDef function fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef storage fill:#e8f4ea,stroke:#397746,color:#1f2937;
    classDef entry fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef neutral fill:#f3f4f6,stroke:#6b7280,color:#1f2937;

    class get_product,query_products,insert_product,update_product,upload_url,image_url,options,process_image function;
    class products,cache,photos storage;
    class gateway entry;
    class client,logs neutral;
    style lambdas fill:#fffaf2,stroke:#b56516,color:#1f2937;
    style product_api fill:#ffffff,stroke:#b56516,color:#1f2937;
    style read_products fill:#ffffff,stroke:#d1d5db,color:#1f2937;
    style write_products fill:#ffffff,stroke:#d1d5db,color:#1f2937;
    style photo_links fill:#ffffff,stroke:#d1d5db,color:#1f2937;
```

Solid arrows show application connections. The dotted arrow shows logging.
The product API group shares arrows for readability; each function performs only the operations it needs.

## How I read it

- API Gateway calls seven Lambdas: the six product API functions and `options`. `options` only
  answers browser CORS checks; it does not use DynamoDB or Valkey.
- Product reads check Valkey first when caching is available. On a miss, the Go repository reads
  DynamoDB and caches a copy. Product writes save to DynamoDB, then delete outdated cached copies.
- `upload_url` and `image_url` return signed S3 links. The client transfers the photo directly
  to or from S3; photo bytes do not pass through API Gateway or these Lambdas.
- An S3 upload ending in `.jpg` under `products/` invokes `process_image`. It uses the event's
  photo key, size and upload time to update the product and invalidate its cache. It does not
  download or resize the photo.
- All eight Lambdas send logs to CloudWatch. Lambda creates the log groups; they are not yet
  managed by this Terraform configuration.

IAM, VPC details and deployment steps belong in separate diagrams. Parameter Store is omitted
because its Terraform wiring is not built yet.

## Source files

- API and functions: [api_gateway.tf](../../terraform/api_gateway.tf), [lambda.tf](../../terraform/lambda.tf).
- Storage: [dynamodb.tf](../../terraform/dynamodb.tf), [elasticache.tf](../../terraform/elasticache.tf), [s3.tf](../../terraform/s3.tf).
- Go behavior: [image_handler.go](../../golang/internal/api/image_handler.go), [cached_product_repo.go](../../golang/internal/repository/cached_product_repo.go), [logging.go](../../golang/internal/logging/logging.go).
