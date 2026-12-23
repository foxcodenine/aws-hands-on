# ECS roles, trust and permissions

Why do I need two roles to run one Go server? **ECS pulls the container image. My Go code reads products.** Each needs credentials for its own work. If I gave both jobs the same role, my application would also get permission to pull images and write directly to CloudWatch Logs.

An **ECS task** is a running copy of a task definition. In my planned Fargate setup, each task runs one recommendations container. I define both roles in [iam.tf](../../terraform/modules/recommendations-fargate/iam.tf). The task definition will tell ECS which role to use for each job.

## 1. How IAM roles work

An IAM role is an identity with permissions. When an AWS service **assumes a role**, it gets temporary credentials for that identity. I read the diagram from top to bottom. The two purple boxes answer different questions about the same role.

```mermaid
flowchart TD
    service["AWS service"] --> trust["Trust policy<br/>Who can assume<br/>this role?"]
    trust --> role["IAM role"]
    role --> policy["Permissions<br/>policy<br/>What can I do?"]
    policy --> resource["AWS resource"]
    classDef rules fill:#f2ecfa,stroke:#76509d,color:#1f2937
    class trust,policy rules
```

For example, the **trust policy** lets ECS assume the task role. The **permissions policy** lets my Go server use that role’s credentials to read products from DynamoDB.

| IAM field | How I read it in this example |
|---|---|
| `Effect` | Does the statement allow or deny the action? My statements use `Allow`. |
| `Principal` | Who is asking to assume the role? |
| `Service` | Inside `Principal`, `ecs-tasks.amazonaws.com` identifies the AWS service I trust. |
| `Action` | The trust policy allows `sts:AssumeRole` to obtain temporary credentials. The read policy allows `dynamodb:GetItem` and `dynamodb:Query` in separate statements. |
| `Resource` | Which AWS resource does the action apply to? For `GetItem`, I specify the products table’s Amazon Resource Name (ARN). The trust policy applies to the role it belongs to. |

**What does `sts:AssumeRole` mean?** AWS Security Token Service (STS) issues temporary credentials for the role. ECS obtains them on my behalf. My Go server uses the credentials the SDK receives, so it doesn’t need to call `AssumeRole` itself.

### How do I recognise a service principal?

I read the value of `Service` as an AWS identity. Here are four examples from [the catalog roles](../../terraform/iam.tf) and [the Fargate roles](../../terraform/modules/recommendations-fargate/iam.tf).

| Service principal | What the service uses a role for |
|---|---|
| `ecs-tasks.amazonaws.com` | Run ECS tasks and provide credentials to the application |
| `lambda.amazonaws.com` | Give a Lambda function access to the services it calls |
| `firehose.amazonaws.com` | Invoke the view transform and deliver records to S3 |
| `pipes.amazonaws.com` | Read DynamoDB Streams and forward changes to EventBridge |

## 2. ECS execution role vs task role

The service principal is `ecs-tasks.amazonaws.com`. Both roles trust this service. The purple box represents the trust policy I write once in Terraform as `local.ecs_tasks_trust_policy` and apply to **each role separately**. I follow the branches to see who uses each set of credentials.

```mermaid
flowchart TD
    ecs["ecs-tasks.<br/>amazonaws.com"] --> trust["Trust policy<br/>sts:AssumeRole"]
    trust --> execution["Execution role<br/>Used by ECS"]
    trust --> task["Task role<br/>Used by Go"]
    execution --> managed["AWS-managed<br/>policy"]
    task --> custom["Custom policy<br/>products_read"]
    managed --> ecr["ECR<br/>Pull image"]
    managed --> logs["CloudWatch<br/>Logs<br/>Write logs"]
    custom --> db["DynamoDB<br/>GetItem<br/>Query"]
    style trust fill:#f2ecfa,stroke:#76509d,color:#1f2937
    classDef agent fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef app fill:#e8f4ea,stroke:#397746,color:#1f2937
    class execution,managed,ecr,logs agent
    class task,custom,db app
```

- **Blue · Execution role.** The planned task definition’s `execution_role_arn` will point to `aws_iam_role.execution`. ECS uses these credentials to pull the image and send container output to CloudWatch Logs. The container doesn’t receive these credentials.
- **Green · Task role.** The planned task definition’s `task_role_arn` will point to `aws_iam_role.task`. The AWS SDK in my Go server obtains temporary task role credentials automatically. I don’t put AWS keys in the image.

### Which Terraform resources grant each permission?

| Operation | IAM actions | Policy and attachment in `iam.tf` |
|---|---|---|
| Authenticate to ECR and pull the image | `ecr:GetAuthorizationToken`, `ecr:BatchCheckLayerAvailability`, `ecr:BatchGetImage`, `ecr:GetDownloadUrlForLayer` | `AmazonECSTaskExecutionRolePolicy` via `aws_iam_role_policy_attachment.execution` |
| Create a log stream and send log entries | `logs:CreateLogStream`, `logs:PutLogEvents` | Same execution policy and attachment. [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf) creates the log group. |
| Read a product by ID | `dynamodb:GetItem` on `var.table_arn` | `aws_iam_policy.products_read` via `aws_iam_role_policy_attachment.task_products_read` |
| Find products in the same category | `dynamodb:Query` on `${var.table_arn}/index/category-index` | Same task policy and attachment |

A role can have several permissions policies. Here I attach one to each role. The task policy contains two statements because each action needs a different resource. This is **least privilege** in practice. My application can read a product and query the category index without permission to scan the table or change a product.

## 3. What happens when I ask for recommendations?

I follow a task from startup to its first request. The blue box is work ECS does at startup. The green boxes are DynamoDB calls my Go server makes for a request. ECS keeps sending container logs while the server runs.

```mermaid
flowchart TD
    pull["ECS pulls<br/>the image"] --> start["Go server<br/>starts"]
    start --> request["Request for<br/>prod_001"]
    request --> get["GetItem<br/>Read prod_001"]
    get --> query["Query<br/>Same category"]
    query --> choose["Skip prod_001<br/>Choose up to<br/>3 products"]
    style pull fill:#e8f1fc,stroke:#416791,color:#1f2937
    style get fill:#e8f4ea,stroke:#397746,color:#1f2937
    style query fill:#e8f4ea,stroke:#397746,color:#1f2937
```

For `GET /recommendations/prod_001`, the [handler](../../golang/internal/recommendationapi/handler.go) calls `GetProduct` to learn the product’s category. If it finds the product, it calls `GetProductsByCategory`. The [repository](../../golang/internal/repository/product_repo.go) makes the two DynamoDB calls. The [selection code](../../golang/internal/recommend/recommend.go) excludes the requested product.

## 4. Troubleshooting an access denial

I follow two IAM decisions. First, can ECS obtain temporary credentials for the task role? Later, when my application uses those credentials, can it read a product?

```mermaid
flowchart TD
    ecs["ECS tasks"] --> trust{"Trust policy<br/>Can ECS assume<br/>this role?"}
    trust -->|Yes| creds["Temporary<br/>task role<br/>credentials"]
    trust -->|No| denied["No task role<br/>credentials"]
    creds --> sdk["Go SDK calls<br/>GetItem"]
    sdk --> permissions{"Permissions<br/>Can I read<br/>this table?"}
    permissions -->|Yes| table["DynamoDB<br/>reads the item"]
    permissions -->|No| error["Access denied"]
    style trust fill:#f2ecfa,stroke:#76509d,color:#1f2937
    style permissions fill:#f2ecfa,stroke:#76509d,color:#1f2937
    classDef blocked fill:#fff1f2,stroke:#b45360,color:#1f2937
    class denied,error blocked
```

The red boxes show two different failures. If trust fails, ECS can’t assume the role. If the read is denied, the application may already have valid credentials. I then check the action and the resource in the permissions policy.

**If the image pull is denied**, I check the execution role. **If the first read works but the category query is denied**, I check the task role’s `Query` permission and the index ARN. Granting access to the table alone won’t cover that index.

[Architecture](./01-architecture.md) · [Fargate networking](./35-load-balancer-and-fargate-security-groups.md) · [Diagram index](./diagrams.md)

AWS references · [Execution role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html) · [Managed policy](https://docs.aws.amazon.com/aws-managed-policy/latest/reference/AmazonECSTaskExecutionRolePolicy.html) · [Task role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html)
