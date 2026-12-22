# API routes

I use this tree to see which Lambda handles each HTTP method and URL path.
My API has four paths with methods: ten routes handled by seven Lambdas.
The paths are relative to the API's stage URL, which ends in `/dev` with the default settings.

```mermaid
---
config:
  htmlLabels: false
  themeVariables:
    fontSize: 16px
  flowchart:
    nodeSpacing: 26
    rankSpacing: 40
    curve: linear
---
flowchart LR
    root["/"]
    products["/products"]
    product["/products/{id}"]
    upload["/products/{id}<br/>/upload-url"]
    image["/products/{id}<br/>/image-url"]

    query_products["query_products"]
    insert_product["insert_product"]
    get_product["get_product"]
    update_product["update_product"]
    upload_url["upload_url"]
    image_url["image_url"]
    options["options<br/>Shared Lambda"]

    root --> products
    products --> product
    product --> upload
    product --> image

    products -->|"GET"| query_products
    products -->|"POST"| insert_product
    products -.->|"OPTIONS"| options

    product -->|"GET"| get_product
    product -->|"PUT"| update_product
    product -.->|"OPTIONS"| options

    upload -->|"POST"| upload_url
    upload -.->|"OPTIONS"| options

    image -->|"GET"| image_url
    image -.->|"OPTIONS"| options

    classDef path fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef function fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef neutral fill:#f3f4f6,stroke:#6b7280,color:#1f2937;

    class products,product,upload,image path;
    class query_products,insert_product,get_product,update_product,upload_url,image_url,options function;
    class root neutral;
```

Unlabelled arrows show how URL paths nest. Method-labelled arrows show which Lambda API
Gateway invokes. The four dotted arrows are CORS preflight routes, all using the same `options` Lambda.

## How I read it

- A route is the HTTP method and path together. `GET /products/123` invokes `get_product`,
  while `PUT /products/123` invokes `update_product`. `{id}` holds the actual product ID.
- `GET /products?category=Electronics` still invokes `query_products`. The handler reads
  the optional query parameter; it does not need another route.
- All four `OPTIONS` routes invoke `api.Options` through the same Lambda. It returns 200
  with CORS headers and an empty body, without reading products or creating photo links.
- `upload_url` and `image_url` return temporary S3 links. The client transfers the photo
  directly to or from S3 after receiving the link.
- `process_image` receives S3 upload events, so it has no HTTP route in this tree.

## Source files

- Paths, methods and Lambda connections: [api_gateway.tf](../../terraform/api_gateway.tf).
- Function definitions: [lambda.tf](../../terraform/lambda.tf).
- Route handlers: [product_handler.go](../../golang/internal/api/product_handler.go), [image_handler.go](../../golang/internal/api/image_handler.go).
- Shared preflight handler and headers: [options.go](../../golang/internal/api/options.go), [response.go](../../golang/internal/api/response.go).
