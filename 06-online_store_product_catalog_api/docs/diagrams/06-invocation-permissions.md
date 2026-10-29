# Invocation permissions

I read each example from left to right: a service calls Lambda, Lambda checks whether the
call is allowed, then the selected function runs. The permission is stored on that function.

## API Gateway: ten routes, seven permissions, seven Lambdas

Terraform: [api_gateway.tf](../../terraform/api_gateway.tf#L124), `aws_lambda_permission.api_gateway`.

A request reaches my REST API. I follow the matching route from left to right: API Gateway
calls its Lambda, Lambda checks that function's permission, then the function runs if allowed.

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    nodeSpacing: 28
    rankSpacing: 45
    curve: linear
---
flowchart LR
    subgraph routes["API Gateway routes"]
        route_query_products["GET /products"]
        route_insert_product["POST /products"]
        route_get_product["GET /products/{id}"]
        route_update_product["PUT /products/{id}"]
        route_upload_url["POST /products/{id}/upload-url"]
        route_image_url["GET /products/{id}/image-url"]
        route_options["OPTIONS /products<br/>OPTIONS /products/{id}<br/>OPTIONS /products/{id}/upload-url<br/>OPTIONS /products/{id}/image-url"]
    end

    subgraph checks["7 Lambda permission checks"]
        permission_query_products["Allow my API to call<br/>query_products"]
        permission_insert_product["Allow my API to call<br/>insert_product"]
        permission_get_product["Allow my API to call<br/>get_product"]
        permission_update_product["Allow my API to call<br/>update_product"]
        permission_upload_url["Allow my API to call<br/>upload_url"]
        permission_image_url["Allow my API to call<br/>image_url"]
        permission_options["Allow my API to call<br/>options"]
    end

    subgraph functions["7 API Lambdas"]
        query_products["query_products"]
        insert_product["insert_product"]
        get_product["get_product"]
        update_product["update_product"]
        upload_url["upload_url"]
        image_url["image_url"]
        options["options"]
    end

    route_query_products --> permission_query_products -->|"Allowed"| query_products
    route_insert_product --> permission_insert_product -->|"Allowed"| insert_product
    route_get_product --> permission_get_product -->|"Allowed"| get_product
    route_update_product --> permission_update_product -->|"Allowed"| update_product
    route_upload_url --> permission_upload_url -->|"Allowed"| upload_url
    route_image_url --> permission_image_url -->|"Allowed"| image_url
    route_options --> permission_options -->|"Allowed"| options

    classDef caller fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef function fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef permission fill:#f2ecfa,stroke:#76509d,color:#1f2937;

    class route_query_products,route_insert_product,route_get_product,route_update_product,route_upload_url,route_image_url,route_options caller;
    class query_products,insert_product,get_product,update_product,upload_url,image_url,options function;
    class permission_query_products,permission_insert_product,permission_get_product,permission_update_product,permission_upload_url,permission_image_url,permission_options permission;
    style routes fill:#f5f9ff,stroke:#416791,color:#1f2937;
    style checks fill:#f8f4fc,stroke:#76509d,color:#1f2937;
    style functions fill:#fffaf2,stroke:#b56516,color:#1f2937;
```

Each purple box represents a separate permission stored on the Lambda named in that box.
All seven permissions allow the same action: my API may call that function. They share the
same caller and source restriction, with a different target Lambda for each permission.

The four `OPTIONS` routes share the bottom row: one `options` permission and one `options`
Lambda. A request follows the row for its route and invokes that row's function.

## S3 calls the photo Lambda

Terraform: [s3.tf](../../terraform/s3.tf#L75), `aws_lambda_permission.s3_process_image`.

A photo is uploaded to my bucket under `products/`, with a key ending in `.jpg`.
The bucket's notification tells S3 to call `process_image`.

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    nodeSpacing: 28
    rankSpacing: 45
    curve: linear
---
flowchart LR
    bucket["S3<br/>My product images bucket"]
    permission{"Lambda checks its permission<br/>May my bucket call this function?"}
    process_image["Run process_image<br/>Save the photo details"]

    bucket -->|"Calls process_image"| permission
    permission -->|"Allowed"| process_image

    classDef caller fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef function fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef permission fill:#f2ecfa,stroke:#76509d,color:#1f2937;

    class bucket caller;
    class process_image function;
    class permission permission;
```

In both pictures, the middle step is the permission check performed by Lambda. If the
permission does not allow that call, Lambda refuses it and the function does not run.

Terraform's `aws_lambda_permission` resources add these rules to each function's
resource-based policy. The action `lambda:InvokeFunction` means permission to call the function.
([AWS Lambda resource-based policies](https://docs.aws.amazon.com/lambda/latest/dg/access-control-resource-based.html))

## What my permissions allow

`principal` identifies the calling service. `source_arn` limits which API or bucket can use
that permission.

| Terraform resource | Caller (`principal`) | Target functions | Source restriction |
| --- | --- | --- | --- |
| `aws_lambda_permission.api_gateway` | `apigateway.amazonaws.com` | The seven API Lambdas | My REST API's execution ARN, followed by `/*/*` |
| `aws_lambda_permission.s3_process_image` | `s3.amazonaws.com` | `process_image` | My product images bucket's ARN |

The API permission uses `"${aws_api_gateway_rest_api.api.execution_arn}/*/*"`. This permits
invocations from my API across its stages, HTTP methods and paths. The route integrations
choose which Lambda handles each request.
([AWS API Gateway invocation permissions](https://docs.aws.amazon.com/lambda/latest/dg/services-apigateway.html#services-apigateway-permissions))

## How I read it

- **Ten API routes need seven permissions.** The `for_each` in `api_gateway.tf` takes the
  function names from `local.routes` and uses `toset` to remove duplicates. All four `OPTIONS`
  routes share one `options` Lambda, so it gets one permission statement. The full mapping
  is in [02-api-routes.md](02-api-routes.md).
- **The permission allows the call; the trigger chooses when to call.** API Gateway's
  integrations connect routes to Lambdas. For S3, `aws_s3_bucket_notification.product_images`
  selects `s3:ObjectCreated:*` events whose keys start with `products/` and end with `.jpg`.
  The S3 permission is scoped to the bucket; the key filters belong to the notification.
  ([AWS S3 notification permissions](https://docs.aws.amazon.com/AmazonS3/latest/userguide/grant-destinations-permissions-to-s3.html#grant-lambda-invoke-permission-to-s3))
- **S3 needs the permission before the notification is configured.** The notification's
  `depends_on` makes Terraform add `aws_lambda_permission.s3_process_image` first, so S3
  can validate that it may invoke the function.
- **The execution role controls the function's work after it starts.** Once invoked, a
  Lambda uses its role to access DynamoDB, S3 and CloudWatch. Those permissions are in
  [05-lambda-roles-and-policies.md](05-lambda-roles-and-policies.md).

