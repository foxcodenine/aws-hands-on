# Lambda roles and policies

I use this map to see which role each Lambda runs with and which policies that role gets.
Role labels use Terraform references so I can find their definitions in `iam.tf`.

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    nodeSpacing: 28
    rankSpacing: 45
---
flowchart LR
    subgraph functions["8 Go Lambdas"]
        direction TB
        read_functions["get_product<br/>query_products<br/>options"]
        write_functions["insert_product<br/>update_product"]
        upload_function["upload_url"]
        download_function["image_url"]
        trigger_function["process_image"]
    end

    subgraph roles["Execution roles"]
        direction TB
        read_role["Read role<br/>aws_iam_role.lambda"]
        write_role["Write role<br/>aws_iam_role.lambda_writer"]
        upload_role["Upload role<br/>aws_iam_role.upload_url"]
        download_role["Download role<br/>aws_iam_role.image_url"]
        trigger_role["Photo trigger role<br/>aws_iam_role.process_image"]
    end

    trust["Shared trust policy<br/>Allows the Lambda service<br/>to use all five roles<br/>local.lambda_trust_policy"]

    subgraph custom["My policies"]
        direction TB
        products_read["products_read<br/>Read products<br/>and indexes"]
        products_write["products_write<br/>Create or update<br/>products"]
        photos_upload["photos_upload<br/>Upload S3 photos"]
        photos_download["photos_download<br/>Download S3 photos"]
        products_set_image["products_set_image<br/>Update products"]
    end

    subgraph shared["AWS-managed policies<br/>Attached to all five roles"]
        direction TB
        basic_execution["AWSLambdaBasicExecutionRole<br/>CloudWatch logging"]
        vpc_access["AWSLambdaVPCAccessExecutionRole<br/>VPC network interfaces<br/>and logging"]
    end

    read_functions --> read_role
    write_functions --> write_role
    upload_function --> upload_role
    download_function --> download_role
    trigger_function --> trigger_role

    trust -.->|"assume_role_policy"| roles

    read_role --> products_read
    write_role --> products_read
    write_role --> products_write
    upload_role --> products_read
    upload_role --> photos_upload
    download_role --> products_read
    download_role --> photos_download
    trigger_role --> products_set_image

    roles -->|"Both policies"| shared

    classDef function fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef role fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef permission fill:#e8f4ea,stroke:#397746,color:#1f2937;
    classDef trustPolicy fill:#f2ecfa,stroke:#76509d,color:#1f2937;

    class read_functions,write_functions,upload_function,download_function,trigger_function function;
    class read_role,write_role,upload_role,download_role,trigger_role role;
    class products_read,products_write,photos_upload,photos_download,products_set_image,basic_execution,vpc_access permission;
    class trust trustPolicy;
    style functions fill:#fffaf2,stroke:#b56516,color:#1f2937;
    style roles fill:#f5f9ff,stroke:#416791,color:#1f2937;
    style custom fill:#f4faf5,stroke:#397746,color:#1f2937;
    style shared fill:#f4faf5,stroke:#397746,color:#1f2937;
```

Read left to right: functions run with a role; arrows from a role to permission policies mean
those policies are attached. The dotted arrow shows the trust document assigned to all five roles.
These are configuration relationships, not the path taken by an API request.

## Trust and shared permissions

- The trust policy answers **who can use the role**: the Lambda service, `lambda.amazonaws.com`.
  Each role sets `assume_role_policy = local.lambda_trust_policy`. This does not grant access to
  DynamoDB or S3; attached permission policies do that. ([AWS execution-role docs](https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html))
- [AWSLambdaBasicExecutionRole](https://docs.aws.amazon.com/aws-managed-policy/latest/reference/AWSLambdaBasicExecutionRole.html)
  allows creating log groups and streams and writing CloudWatch logs.
- [AWSLambdaVPCAccessExecutionRole](https://docs.aws.amazon.com/aws-managed-policy/latest/reference/AWSLambdaVPCAccessExecutionRole.html)
  allows managing VPC network interfaces (ENIs) and also includes logging permissions.
  Both managed policies are attached in the current configuration. Despite their names ending
  in `Role`, they are policies, not additional roles.

## What my permission policies allow

| Policy | Allowed actions | Resource scope |
| --- | --- | --- |
| `products_read` | `dynamodb:GetItem`, `dynamodb:Query`, `dynamodb:Scan` | Products table and all its indexes |
| `products_write` | `dynamodb:PutItem`, `dynamodb:UpdateItem` | Products table |
| `photos_upload` | `s3:PutObject` | Keys under `products/` in the photo bucket |
| `photos_download` | `s3:GetObject` | Keys under `products/` in the photo bucket |
| `products_set_image` | `dynamodb:UpdateItem` | Products table |

## Details I need to remember

- `options` shares the read role, so it has DynamoDB permissions even though its Go code does
  not use DynamoDB or Valkey. The diagram shows granted permissions, not just calls the code makes.
- `process_image` needs no S3 read permission: the S3 event provides the photo details. Its
  `products_set_image` policy allows table updates; the Go code chooses the photo fields to update.
- API Gateway and S3 invoking a Lambda is a separate permission. Those `aws_lambda_permission`
  blocks are not execution-role policy attachments and belong in the invocation-permissions diagram.

Source: [iam.tf](../../terraform/iam.tf) defines trust, roles and attachments;
[lambda.tf](../../terraform/lambda.tf) assigns roles to functions, using the read role as the default.
