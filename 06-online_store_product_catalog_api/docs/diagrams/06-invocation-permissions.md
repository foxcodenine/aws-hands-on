# Invocation permissions

To **invoke** a Lambda means to ask AWS to run the function. My nine Go Lambdas start in three ways. I first look at who starts the work, then where I granted permission.

| What starts the work? | Which Lambda runs? | Where did I grant permission? |
| --- | --- | --- |
| API Gateway receives an HTTP request | Seven API functions, one per request | On each function |
| Lambda finds photo notifications in SQS | `process_image` | On the queue for S3, and on the function’s execution role for polling |
| Firehose collects a batch of product views | `transform_views` | On the Firehose delivery role |

I follow the arrows from left to right. **Blue** shows the services or requests, **purple** shows the permissions and **orange** shows the Go function that runs.

## 1. API Gateway calls seven Lambdas through ten routes

For example, the integration for `GET /products/{id}` selects `get_product`. Lambda checks whether my API can invoke that function. If the check fails, the Go handler never runs.

```mermaid
---
config:
  htmlLabels: false
  themeVariables:
    fontSize: 16px
  flowchart:
    nodeSpacing: 28
    rankSpacing: 45
    curve: linear
---
flowchart LR
    subgraph routes["API Gateway routes"]
        route_query_products["GET<br/>/products"]
        route_insert_product["POST<br/>/products"]
        route_get_product["GET<br/>/products/{id}"]
        route_update_product["PUT<br/>/products/{id}"]
        route_upload_url["POST<br/>/products/{id}<br/>/upload-url"]
        route_image_url["GET<br/>/products/{id}<br/>/image-url"]
        route_options["OPTIONS<br/>All four paths"]
    end

    subgraph checks["7 Lambda permission checks"]
        permission_query_products["Can my API<br/>invoke<br/>query_products?"]
        permission_insert_product["Can my API<br/>invoke<br/>insert_product?"]
        permission_get_product["Can my API<br/>invoke<br/>get_product?"]
        permission_update_product["Can my API<br/>invoke<br/>update_product?"]
        permission_upload_url["Can my API<br/>invoke<br/>upload_url?"]
        permission_image_url["Can my API<br/>invoke<br/>image_url?"]
        permission_options["Can my API<br/>invoke<br/>options?"]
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

### Why do ten routes need only seven permissions?

The four `OPTIONS` routes share one function. In [api_gateway.tf](../../terraform/api_gateway.tf#L124), `toset` removes repeated function names from `local.routes`. Terraform creates one `aws_lambda_permission.api_gateway` statement per distinct function. Each purple box represents one statement in that function’s resource-based policy.

| Terraform field | My value | What it means |
| --- | --- | --- |
| `principal` | `apigateway.amazonaws.com` | API Gateway may make the call. |
| `action` | `lambda:InvokeFunction` | It may run the selected function. |
| `function_name` | The Lambda for this route | The permission belongs to this function. |
| `source_arn` | `${aws_api_gateway_rest_api.api.execution_arn}/*/*` | Only my REST API can use this grant, across its stages, methods and paths. |

The route integration chooses the function. The permission allows the call. [My API routes](./02-api-routes.md) · [Lambda resource-based policies](https://docs.aws.amazon.com/lambda/latest/dg/access-control-resource-based.html) · [API Gateway permissions](https://docs.aws.amazon.com/lambda/latest/dg/services-apigateway.html#services-apigateway-permissions)

## 2. Lambda polls SQS for photo uploads

When I upload `products/prod_001/main.jpg`, the photo stays in S3. Only the notification goes to the queue. There are two separate permission checks.

```mermaid
flowchart LR
    subgraph send["1 · Can S3 send the notification?"]
        bucket["S3 photo<br/>bucket"] --> policy["Queue policy<br/>sqs:SendMessage"]
        policy --> queue["SQS<br/>Image uploads"]
    end
    subgraph receive["2 · Can Lambda read the queue?"]
        role["process_image<br/>execution role<br/>SQS access"] --> poll["Lambda<br/>polls SQS"]
        poll -->|"Batch of messages"| worker["process_image"]
    end
    queue -->|"Notifications"| poll

    classDef service fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef permission fill:#f2ecfa,stroke:#76509d,color:#1f2937
    class bucket,queue,poll service
    class policy,role permission
    style worker fill:#fff1df,stroke:#b56516,color:#1f2937
    style send fill:#f5f9ff,stroke:#416791,color:#1f2937
    style receive fill:#fffaf2,stroke:#b56516,color:#1f2937
```

**S3 sends.** In [sqs.tf](../../terraform/sqs.tf#L21), `aws_sqs_queue_policy.image_uploads` allows `s3.amazonaws.com` to send messages from my photo bucket in my AWS account. It checks both `aws:SourceArn` and `aws:SourceAccount`.

In [s3.tf](../../terraform/s3.tf#L75), `aws_s3_bucket_notification.product_images` selects `s3:ObjectCreated:*` events for keys starting with `products/` and ending in `.jpg`. Terraform creates the queue policy first because S3 checks the destination when it sets up the notification.

**Lambda receives.** In [lambda.tf](../../terraform/lambda.tf#L149), `aws_lambda_event_source_mapping.image_uploads` tells Lambda which queue to poll and which function to run. Lambda uses the execution role of `process_image` to receive messages, read queue attributes and delete successful messages. Terraform waits for the [`image_uploads_consume` policy](../../terraform/iam.tf#L141) to be attached to that role before enabling polling.

Lambda passes up to ten messages to `process_image`. The handler reports failed message IDs so Lambda can retry those messages. After five unsuccessful receives, SQS moves the message to the photo dead-letter queue.

**Why is there no S3 invocation permission?** S3’s job ends when it sends the notification to SQS. Lambda starts the function when its poller finds messages.

## 3. Firehose calls the product view transform

When `get_product` sends a view to Firehose, it needs `firehose:PutRecord`. Later, Firehose uses its own role to run the transform on a batch of views.

```mermaid
flowchart LR
    fire["Amazon Data<br/>Firehose"] --> role["Firehose<br/>delivery role<br/>Can invoke<br/>Lambda"]
    role -->|"Run a batch"| transform["transform_views"]
    transform -->|"Return results"| fire
    fire -->|"Save files"| bucket[("S3 activity<br/>bucket")]

    classDef service fill:#e8f1fc,stroke:#416791,color:#1f2937
    class fire,bucket service
    style role fill:#f2ecfa,stroke:#76509d,color:#1f2937
    style transform fill:#fff1df,stroke:#b56516,color:#1f2937
```

### Why are two roles involved?

- **Firehose delivery role** — In [iam.tf](../../terraform/iam.tf#L485), `aws_iam_role.firehose_delivery` trusts `firehose.amazonaws.com`. Its policy allows `lambda:GetFunctionConfiguration` and `lambda:InvokeFunction` on the `transform_views:$LATEST` ARN selected in [firehose.tf](../../terraform/firehose.tf#L14). Firehose also uses this role to save the results to S3 and log delivery errors.
- **Lambda execution role** — Once `transform_views` starts, it uses `aws_iam_role.transform_views` to read products from DynamoDB and write CloudWatch logs. It returns the results to Firehose, which handles the S3 upload.

I use [Diagram 05](./05-lambda-roles-and-policies.md) to check what each function can do and [Diagram 01](./01-architecture.md) to follow the full request.
