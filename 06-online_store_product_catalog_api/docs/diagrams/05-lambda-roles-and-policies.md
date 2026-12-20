# Lambda roles and policies

My **nine Go Lambdas use six IAM execution roles**. An execution role gives a function permission to call AWS services. Several functions can share a role.

I follow one orange function to its blue role. The **purple trust policy** answers “Who can use this role?” The **two green groups** answer “What can the role do?” One contains policies I wrote for the catalog. The other contains policies AWS provides for logging and networking.

```mermaid
---
config:
  theme: base
  themeVariables:
    fontSize: 16px
    lineColor: "#475569"
    edgeLabelBackground: "#ffffff"
    primaryTextColor: "#172033"
  flowchart:
    nodeSpacing: 22
    rankSpacing: 44
    padding: 10
    wrappingWidth: 310
    curve: linear
---
flowchart LR
    trust["Who can use these roles?<br/>The AWS Lambda service<br/>local.lambda_trust_policy"]

    subgraph functions["9 Go Lambdas"]
        readers["get_product<br/>query_products<br/>options"]
        writers["insert_product<br/>update_product"]
        upload["upload_url"]
        download["image_url"]
        process["process_image"]
        transform["transform_views"]
    end

    subgraph roles["6 IAM execution roles"]
        reader["Read role<br/>aws_iam_role.lambda"]
        writer["Write role<br/>aws_iam_role.lambda_writer"]
        uploader["Upload role<br/>aws_iam_role.upload_url"]
        downloader["Download role<br/>aws_iam_role.image_url"]
        processor["Photo processing role<br/>aws_iam_role.process_image"]
        transformer["Transform role<br/>aws_iam_role.transform_views"]
    end

    subgraph custom["My policies · Catalog access"]
        readAccess["products_read · settings_read<br/>product_views_write<br/>Only get_product sends views"]
        writeAccess["products_read · products_write<br/>Read, create and update products"]
        uploadAccess["products_read · settings_read<br/>photos_upload<br/>Allow signed S3 uploads"]
        downloadAccess["products_read · settings_read<br/>photos_download<br/>Allow signed S3 downloads"]
        processAccess["image_uploads_consume<br/>products_set_image<br/>Read SQS and update DynamoDB"]
        transformAccess["transform_views_get_product<br/>Read one product by ID"]
    end

    subgraph shared["Policies AWS writes and maintains"]
        logs["All 6 roles<br/>Write logs to CloudWatch<br/>AWSLambdaBasicExecutionRole"]
        network["5 roles · All except Transform<br/>Manage VPC network interfaces<br/>and write logs to CloudWatch<br/>AWSLambdaVPCAccessExecutionRole"]
    end

    trust -.->|"All six roles trust Lambda"| roles
    readers --> reader --> readAccess
    writers --> writer --> writeAccess
    upload --> uploader --> uploadAccess
    download --> downloader --> downloadAccess
    process --> processor --> processAccess
    transform --> transformer --> transformAccess
    roles -->|"I attach these too"| shared

    classDef compute fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef role fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef policy fill:#e8f4ea,stroke:#397746,color:#1f2937
    class readers,writers,upload,download,process,transform compute
    class reader,writer,uploader,downloader,processor,transformer role
    class readAccess,writeAccess,uploadAccess,downloadAccess,processAccess,transformAccess,logs,network policy
    style trust fill:#f2ecfa,stroke:#76509d,color:#1f2937,stroke-width:2px
    style functions fill:#fffaf2,stroke:#b56516,color:#1f2937
    style roles fill:#f5f9ff,stroke:#416791,color:#1f2937
    style custom fill:#f4faf5,stroke:#397746,color:#1f2937
    style shared fill:#f4faf5,stroke:#397746,color:#1f2937
```

## How I read the extra boxes

I’ll follow `get_product` through the diagram. Its blue box says `aws_iam_role.lambda`. In Terraform, `aws_iam_role` is the resource type and `lambda` is the local name I gave the read role.

1. **Purple · Trust policy.** When Lambda runs `get_product`, the trust policy lets the Lambda service use the read role. This step gives Lambda temporary credentials for that role. The trust policy alone grants no DynamoDB access.
2. **Green · My policies.** I attach `products_read` to the read role so the function can fetch a product from DynamoDB. Two other policies let it read cache settings and send a view to Firehose.
3. **Green · AWS-managed policies.** AWS writes and maintains these policies. I choose which ones to attach in Terraform.

### Why are there two green groups?

`get_product` uses **one role with five policies**. I grouped them by who wrote them.

```text
get_product
└── Read role (aws_iam_role.lambda)
    ├── Three policies I wrote
    │   ├── products_read          → Read products from DynamoDB
    │   ├── settings_read          → Read cache settings
    │   └── product_views_write    → Send views to Firehose
    └── Two policies AWS provides
        ├── AWSLambdaBasicExecutionRole     → Write logs to CloudWatch
        └── AWSLambdaVPCAccessExecutionRole → Manage VPC interfaces and write logs
```

The two AWS policy names end in `Role`. They’re both permission policies attached to the same read role.

For comparison, `transform_views` gets the logging policy and my policy for reading a product by ID. It runs outside my VPC, so it skips the VPC policy.

## How can three functions share the read role?

I use `get_product`, `query_products` and `options` as an example. All three have permission to read DynamoDB and the two cache settings. The Go code in `options` only returns CORS headers, so it never uses those permissions.

**Only `get_product` can send product views.** I attached `product_views_write` to the shared read role and added a condition. AWS checks that `lambda:SourceFunctionArn` matches the ARN of `get_product`. The other two functions fail that check.

## What do the roles share?

- **Who can use the role?** All six roles use `local.lambda_trust_policy`. It allows the Lambda service (`lambda.amazonaws.com`) to assume the role with `sts:AssumeRole`. Attached permission policies then control what the function can do. [Lambda execution roles](https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html)
- **Who can write logs?** All six roles have [AWSLambdaBasicExecutionRole](https://docs.aws.amazon.com/aws-managed-policy/latest/reference/AWSLambdaBasicExecutionRole.html). It allows Lambda to create CloudWatch log groups and streams and write log events.
- **Who can connect to my VPC?** The first five roles also have [AWSLambdaVPCAccessExecutionRole](https://docs.aws.amazon.com/aws-managed-policy/latest/reference/AWSLambdaVPCAccessExecutionRole.html). It allows Lambda to manage network interfaces and also includes logging permissions. Those roles cover eight functions. `transform_views` runs outside my VPC.

## Which policies did I attach in Terraform?

I can find each role in [iam.tf](../../terraform/iam.tf) by its Terraform reference. [lambda.tf](../../terraform/lambda.tf) uses the read role by default for the eight VPC-connected functions, overrides it for the writers and photo functions, and assigns the transform role separately.

| Role | Terraform reference | My attached policies |
| --- | --- | --- |
| Read | `aws_iam_role.lambda` | `products_read`, `settings_read`, `product_views_write` |
| Write | `aws_iam_role.lambda_writer` | `products_read`, `products_write` |
| Upload | `aws_iam_role.upload_url` | `products_read`, `settings_read`, `photos_upload` |
| Download | `aws_iam_role.image_url` | `products_read`, `settings_read`, `photos_download` |
| Photo processing | `aws_iam_role.process_image` | `image_uploads_consume`, `products_set_image` |
| Transform | `aws_iam_role.transform_views` | `transform_views_get_product` |

## What does each policy allow?

| Policy | Allowed actions | Resource scope |
| --- | --- | --- |
| `products_read` | `dynamodb:GetItem`, `dynamodb:Query`, `dynamodb:Scan` | Products table and all its indexes |
| `products_write` | `dynamodb:PutItem`, `dynamodb:UpdateItem` | Products table |
| `settings_read` | `ssm:GetParameters` | Cache switch and product lifetime in Parameter Store |
| `product_views_write` | `firehose:PutRecord` | Product views stream, only from `get_product` |
| `photos_upload` | `s3:PutObject` | Keys under `products/` in the photo bucket |
| `photos_download` | `s3:GetObject` | Keys under `products/` in the photo bucket |
| `image_uploads_consume` | `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes` | Image uploads queue |
| `products_set_image` | `dynamodb:UpdateItem` | Products table |
| `transform_views_get_product` | `dynamodb:GetItem` | Products table only |

## Why these permissions?

- **Product updates** — If an update fails its version check, `update_product` reads the product to distinguish a missing product from a version conflict.
- **Photo links** — The client transfers the photo directly to S3. S3 checks the signing role’s permissions when the client uses the link. The upload and download roles allow different actions.
- **Photo processing** — S3 sends a notification to SQS. Lambda uses the photo processing role to poll the queue and remove successful messages. The notification already contains the photo details, so `process_image` needs no S3 download permission. Its Go code chooses which fields to update. The IAM policy allows updates across the table.
- **Product views** — `transform_views` looks up products by ID. It needs no table scan, index query or S3 write permission. Firehose uses its own delivery role to invoke the transform and save the results to S3.

[Security groups](./04-security-groups.md) control which network connections can open. IAM controls which AWS actions are allowed. For example, reaching Firehose on port 443 still leaves my function needing `firehose:PutRecord` to send a view.
