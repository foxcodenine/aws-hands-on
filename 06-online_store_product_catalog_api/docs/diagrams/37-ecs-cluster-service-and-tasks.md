# ECS cluster, service, task definition and tasks

I want two copies of my Go recommendations server running. **The task definition describes one copy. The ECS service asks for two. Fargate supplies the CPU and memory for each running task.** If one task stops, the service starts a replacement.

This is the planned setup when I choose `recommendations_platform = "fargate"`. The default `none` leaves it out.

## 1. Which resources does Terraform connect?

I start at the **ECS service** in [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf). It needs to know which cluster to join, which task definition to run and where to register each task’s private IP and port.

I read each arrow as **uses a value from**. For example, following `cluster` to the ECS cluster gives me `cluster = aws_ecs_cluster.main.arn`. The ARN (Amazon Resource Name) identifies the cluster. These arrows describe Terraform references. The last diagram shows actual HTTP requests.

```mermaid
---
config:
  flowchart:
    wrappingWidth: 420
    nodeSpacing: 30
    rankSpacing: 50
---
flowchart TD
    service["<b>ECS service</b><br/>aws_ecs_service.recommendations<br/><br/>Keeps two tasks running"]
    cluster["<b>ECS cluster</b><br/>aws_ecs_cluster.main<br/><br/>Groups services and tasks"]
    definition["<b>Task definition</b><br/>aws_ecs_task_definition.recommendations<br/><br/>Defines how one task runs"]
    group["<b>ALB target group</b><br/>aws_lb_target_group.recommendations<br/><br/>Holds task IPs and ports"]
    image["<b>Container image URL</b><br/>local.image_url<br/><br/>Combines the repository URL and tag"]
    repo["<b>ECR repository lookup</b><br/>data.aws_ecr_repository.recommendations<br/><br/>Reads the existing repository URL"]

    service -->|"cluster = …arn"| cluster
    service -->|"task_definition = …arn"| definition
    service -->|"target_group_arn = …arn"| group
    definition -->|"image = local.image_url"| image
    image -->|"repository_url"| repo

    classDef management fill:#e8f1fc,stroke:#416791,color:#172033
    classDef supporting fill:#e8f4ea,stroke:#397746,color:#172033
    class service,cluster management
    class group,repo supporting
    style definition fill:#fff1df,stroke:#b56516,color:#172033
    style image fill:#f2ecfa,stroke:#76509d,color:#172033
```

**Blue** shows how ECS manages the tasks. **Orange** shows the configuration for one task. **Green** identifies the supporting AWS resources. **Purple** marks a value Terraform calculates locally.

### How I match the arrows to Terraform

| Where I look in `ecs.tf` | What I find |
|---|---|
| Service | `cluster = aws_ecs_cluster.main.arn` |
| Service | `task_definition = aws_ecs_task_definition.recommendations.arn` |
| Service → `load_balancer` | `target_group_arn = aws_lb_target_group.recommendations.arn` |
| Task definition → `container_definitions` | `image = local.image_url` |
| `locals` | `image_url = "${data.aws_ecr_repository.recommendations.repository_url}:${var.image_tag}"` |

I define the target group in [alb.tf](../../terraform/modules/recommendations-fargate/alb.tf). The [registry stack](../../terraform/registry/ecr.tf) creates the ECR repository. The `data.` prefix tells me the Fargate module looks up that existing repository.

## 2. How does ECS know which Docker image to run?

Imagine I’ve built three versions of my Go recommendations server. All three are in Amazon Elastic Container Registry (ECR). **How do I tell ECS to run version 3?** I put the address of that specific image in the ECS task definition.

### 2.1 How does the image get from GitHub Actions to Fargate?

GitHub Actions builds version 3 and uploads it to ECR. That upload is called a **push**. Versions 1 and 2 stay in the same repository.

Pushing version 3 leaves my running tasks untouched. Once I configure the ECS service to use version 3, Fargate downloads that image from ECR for each new task. That download is called a **pull**. Fargate then starts my Go server inside the container.

```mermaid
flowchart LR
    build["<b>GitHub Actions</b><br/>Builds version 3"]
    ecr["<b>ECR repository</b><br/>Version 1<br/>Version 2<br/><b>Version 3 · selected</b>"]
    task["<b>Fargate task</b><br/>Runs version 3"]

    build -->|"Push version 3"| ecr
    ecr -->|"Pull version 3"| task

    style build fill:#e8f1fc,stroke:#416791,color:#172033
    style ecr fill:#e8f4ea,stroke:#397746,color:#172033
    style task fill:#fff1df,stroke:#b56516,color:#172033
```

### 2.2 How does Terraform select version 3?

The **repository URL** tells ECS where my images live. All three versions share that URL. The **tag** identifies the version I want. For this example, I’ll shorten the repository URL to `recommendations` and call the tag `version3`.

Terraform joins the URL and tag with a colon and saves the resulting address in the task definition. The ECS service uses that definition to start each task. Even if I push version 4, new tasks will still run version 3 until I change the tag and deploy the new task definition.

```mermaid
flowchart LR
    repo["<b>Where?</b><br/>ECR repository URL<br/>recommendations"]
    tag["<b>Which version?</b><br/>Image tag I supply<br/>version3"]
    address["<b>Image address</b><br/>recommendations:version3"]
    definition["<b>ECS task definition</b><br/>image = local.image_url"]
    service["<b>ECS service</b>"]
    task["<b>Fargate task</b><br/>Runs version 3"]

    repo --> address
    tag --> address
    address -->|"Terraform sets the image field"| definition
    definition -->|"The service uses this definition"| service
    service -->|"Starts a task"| task

    classDef terraform fill:#f2ecfa,stroke:#76509d,color:#172033
    classDef ecs fill:#fff1df,stroke:#b56516,color:#172033
    style repo fill:#e8f4ea,stroke:#397746,color:#172033
    class tag,address terraform
    class definition,service,task ecs
```

### 2.3 Which image tag do I pass to Terraform?

I replace `version3` with the **full tag of the image I want in ECR**. The prefix tells me where I built it.

| Built with | Tag format |
|---|---|
| [GitHub Actions](../../../.github/workflows/06-online_store_product_catalog_api.yaml) | `git-` followed by the full Git commit SHA |
| [Local build script](../../scripts/push-recommendations-image.sh) | `local-` followed by the UTC build date and time |

For example, I can select a local build with this Terraform argument.

```text
-var='recommendations_image_tag=local-20261216-180130-001580642'
```

Both formats work the same way. [The root module](../../terraform/recommendations.tf) passes my tag to the Fargate module as `var.image_tag`. In [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf), Terraform combines it with the repository URL to build `local.image_url`.

```hcl
locals {
  image_url = "${data.aws_ecr_repository.recommendations.repository_url}:${var.image_tag}"
}
```

The task definition uses `image = local.image_url` to run this image.

```text
<account-id>.dkr.ecr.eu-west-1.amazonaws.com/aws-hands-on-06-recommendations:local-20261216-180130-001580642
```

> **Note** — A plan can pass with a mistyped tag. If the tag is missing from ECR, Fargate can’t download the image.

## 3. What’s inside the task definition?

In `aws_ecs_service.recommendations`, I set `desired_count = 2` to keep two tasks running. **The task definition describes how to start one task.** The service selects the revision to use with `task_definition = aws_ecs_task_definition.recommendations.arn`.

Both tasks use the same Docker image and settings. Each gets its own private IP, so both can listen on port 8000.

The blue box groups the settings for one task. The orange box describes the container inside it. The two yellow boxes show the two [IAM roles](./36-ecs-roles-and-permissions.md) and what they allow. ECS needs the execution role to pull the image and send logs. Once the container starts, my Go server uses the task role to read products.

```mermaid
---
config:
  flowchart:
    wrappingWidth: 420
    nodeSpacing: 32
    rankSpacing: 48
---
flowchart TD
    subgraph blueprint["<b>ECS task definition</b><br/>aws_ecs_task_definition.recommendations"]
        settings["<b>Settings for one task</b><br/>Fargate · Linux · X86_64<br/>cpu = 256 · memory = 512 MiB<br/>network_mode = awsvpc"]
        app["<b>Go container · recommendations</b><br/>container_definitions<br/>image = local.image_url<br/>essential = true<br/>containerPort = 8000 · TCP<br/>PRODUCTS_TABLE = var.table_name<br/>PORT = 8000"]
        execution["<b>Execution role · used by ECS</b><br/>aws_iam_role.execution"]
        role["<b>Task role · used by Go</b><br/>aws_iam_role.task"]

        settings ~~~ app
        app ~~~ execution
        app ~~~ role
    end

    execution -->|"Pull the image"| ecr["Amazon ECR"]
    execution -->|"Send container logs"| logs["CloudWatch Logs"]
    role -->|"Read products"| db["DynamoDB"]
    ecr -->|"Fargate downloads the image"| running["<b>One running Fargate task</b><br/>Go listens on port 8000"]

    style blueprint fill:#f5f9ff,stroke:#416791,color:#172033
    style settings fill:#e8f1fc,stroke:#416791,color:#172033
    style app fill:#fff1df,stroke:#b56516,color:#172033
    classDef iam fill:#fff8ce,stroke:#a67c15,color:#172033
    class execution,role iam
    style running fill:#e8f4ea,stroke:#397746,color:#172033
```

### How the settings in `ecs.tf` affect each task

| Setting in [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf) | What it does |
|---|---|
| `family = "${var.name_prefix}-recommendations"` | Groups revisions so I can deploy a new version or return to an earlier one. |
| `requires_compatibilities = ["FARGATE"]` | Tells ECS to check that Fargate supports my task settings. |
| `network_mode = "awsvpc"` | Gives each task its own network interface and private IP. |
| `cpu = "256"` and `memory = "512"` | Give each task 0.25 vCPU and 512 MiB of memory. |
| `execution_role_arn = aws_iam_role.execution.arn` | Lets ECS pull the image from ECR and send logs to CloudWatch. |
| `task_role_arn = aws_iam_role.task.arn` | Lets my Go server read products from DynamoDB. |
| `operating_system_family = "LINUX"` and `cpu_architecture = "X86_64"` | These `runtime_platform` settings match the Linux AMD64 image I built. |
| `name = "recommendations"` and `image = local.image_url` | Identify the container and the image it runs. |
| `essential = true` | Stops the task if the recommendations container exits. |
| `containerPort = 8000` and `protocol = "tcp"` | Declare the port and protocol in `portMappings` for traffic from the load balancer. |
| `logDriver = "awslogs"` | Sends container output to CloudWatch Logs through `logConfiguration`. |
| `PRODUCTS_TABLE` and `PORT` | The `environment` list tells my [Go server](../../golang/cmd/recommendations/main.go) which table to read and which port to listen on. |

**Why must the ports match?** The ECS service uses `container_port = 8000` to register each task with the load balancer. That port must match the task definition’s `containerPort`. If I set `PORT` to 9000, Go listens on 9000 while the load balancer still sends requests and health checks to 8000. Neither reaches the server.

## 4. How do container logs reach CloudWatch?

My ECS service runs two copies of the Go server. Both send logs to **one CloudWatch log group**, but **each task has its own log stream**. If task A reports an error, I can open its stream and see what happened just before the error.

My [Go logger](../../golang/internal/logging/logging.go) writes JSON to standard output (`stdout`), even for `slog.Error`. Each container’s `awslogs` driver collects that output and anything written to standard error (`stderr`).

The solid arrows follow log messages from each container to its stream. The dotted arrows show how the shared execution role gives each driver permission to write to CloudWatch Logs.

```mermaid
---
config:
  flowchart:
    wrappingWidth: 420
    nodeSpacing: 32
    rankSpacing: 50
---
flowchart TD
    a["<b>Fargate task A</b><br/>Go server"]
    role["<b>Execution role</b><br/>aws_iam_role.execution"]
    b["<b>Fargate task B</b><br/>Go server"]

    driverA["<b>Logging driver for A</b><br/>logDriver = #quot;awslogs#quot;"]
    driverB["<b>Logging driver for B</b><br/>logDriver = #quot;awslogs#quot;"]

    a -->|"stdout / stderr"| driverA
    role -.->|"Allows writes"| driverA
    role -.->|"Allows writes"| driverB
    b -->|"stdout / stderr"| driverB

    subgraph group[" "]
        shared["<b>CloudWatch Logs · Shared log group</b><br/>aws_cloudwatch_log_group.recommendations<br/>retention_in_days = 7"]
        streamA["<b>Log stream A</b><br/>Messages from task A"]
        streamB["<b>Log stream B</b><br/>Messages from task B"]

        shared --> streamA
        shared --> streamB
    end

    driverA --> shared
    driverB --> shared

    style shared fill:#ffffff,stroke:#397746,color:#172033
    style role fill:#fff8ce,stroke:#a67c15,color:#172033
    style group fill:#f4faf5,stroke:#397746,color:#172033
    classDef task fill:#fff1df,stroke:#b56516,color:#172033
    classDef driver fill:#e8f1fc,stroke:#416791,color:#172033
    classDef stream fill:#e8f4ea,stroke:#397746,color:#172033
    class a,b task
    class driverA,driverB driver
    class streamA,streamB stream
```

### How Terraform configures logging

I create the shared log group in [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf). The task definition’s `logConfiguration` tells each container where to send its output.

| Terraform setting | What it does |
|---|---|
| `logDriver = "awslogs"` | Selects the driver that forwards container output to CloudWatch Logs. |
| `awslogs-group = aws_cloudwatch_log_group.recommendations.name` | Sends both tasks’ logs to the same group. |
| `awslogs-region = "eu-west-1"` | Selects the AWS Region where I can find the logs. |
| `awslogs-stream-prefix = "ecs"` | Starts each stream name with `ecs/`. |
| `retention_in_days = 7` | Keeps each log entry for seven days. |
| `execution_role_arn = aws_iam_role.execution.arn` | Gives ECS the [execution role](../../terraform/modules/recommendations-fargate/iam.tf) with permission to create streams (`logs:CreateLogStream`) and send entries (`logs:PutLogEvents`). |

### Where I find each task’s logs

In dev, I look in `/ecs/aws-hands-on-06-dev-recommendations` in `eu-west-1`. Each stream name combines the prefix `ecs`, the container name and the task ID.

| Task | Stream in the shared log group |
|---|---|
| A | `ecs/recommendations/<task-id-A>` |
| B | `ecs/recommendations/<task-id-B>` |

**Container Insights** collects performance data such as CPU and memory usage. Disabling it on the cluster leaves the `awslogs` driver working independently.

## 5. What happens when task A stops?

I set `desired_count = 2` on `aws_ecs_service.recommendations` in Terraform. If task A stops, ECS sees that only one task is running and starts task C on Fargate using the same task definition. **I don’t need to run Terraform again.**

The Application Load Balancer (ALB) keeps sending requests to healthy task B while C starts. ECS registers C’s private IP and port 8000 in the target group. Once the ALB gets HTTP 200 from `GET /health` on C, it can send requests to both B and C.

The arrows show what happens over time. Green means healthy, red means stopped and blue means starting. The private IPs are examples. Task B keeps the same IP throughout.

```mermaid
---
config:
  flowchart:
    wrappingWidth: 420
    nodeSpacing: 40
    rankSpacing: 40
---
flowchart LR
    subgraph normal["1 · Two healthy tasks"]
        a["<b>Task A · Healthy</b><br/>10.0.1.10:8000"]
        b["<b>Task B · Healthy</b><br/>10.0.2.10:8000"]
    end

    subgraph failure["2 · Task A stops"]
        stopped["<b>Task A · Stopped</b><br/>Removed from the<br/>target group"]
        active["<b>Task B · Healthy</b><br/>Handles all requests"]
    end

    subgraph recovery["3 · ECS replaces A with C"]
        starting["<b>Task C · Starting</b><br/>10.0.1.25:8000"]
        ready["<b>Task C · Healthy</b><br/>Shares traffic with B"]
        stays["<b>Task B · Healthy</b><br/>Still serving requests"]
        serving["<b>Task B · Healthy</b><br/>Shares traffic with C"]

        starting -->|"ALB checks GET /health<br/>C returns HTTP 200"| ready
        stays --> serving
    end

    a --> stopped
    stopped -->|"ECS starts C<br/>Same task definition"| starting
    b --> active --> stays

    classDef healthy fill:#e8f4ea,stroke:#397746,color:#172033
    class a,b,active,ready,stays,serving healthy
    style stopped fill:#fff1f2,stroke:#b45360,color:#172033
    style starting fill:#e8f1fc,stroke:#416791,color:#172033
```

### Which settings control replacement and health checks?

I configure the ECS service in [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf) and the ALB target group in [alb.tf](../../terraform/modules/recommendations-fargate/alb.tf).

| Terraform setting | What happens when A stops |
|---|---|
| `desired_count = 2` | ECS starts a replacement because B alone falls short of the desired count. |
| `task_definition = aws_ecs_task_definition.recommendations.arn` | ECS uses the service’s selected revision to start C. |
| `target_group_arn = aws_lb_target_group.recommendations.arn` | ECS registers C in the same target group as B. |
| `container_port = 8000` | ECS registers C’s private IP with port 8000. |
| `path = "/health"` | The ALB sends an HTTP GET request to C’s health endpoint. |
| `matcher = "200"` | The ALB expects HTTP 200 before routing requests to C. |
| `health_check_grace_period_seconds = 30` | ECS ignores failed health checks during C’s first 30 seconds. The ALB can still check C during this time. |
| `deployment_circuit_breaker` with `enable = true` and `rollback = true` | During a deployment, ECS can stop a failing rollout and restore the last completed deployment. |

**What if a new image is broken?** Replacing A during normal operation keeps the same application version running. The circuit breaker applies when I deploy a new revision and its tasks repeatedly fail to start or become healthy. On the first deployment there’s no previous version to restore.

## 6. Who handles my browser request?

When I open `/recommendations/prod_001`, my browser sends a product ID to the public Application Load Balancer (ALB). The ALB selects a [healthy target](./35-load-balancer-and-fargate-security-groups.md). In this example, it forwards the request directly to the Go server on task B at `10.0.2.10:8000`.

**Why does Go read DynamoDB twice?** The request gives me the product ID, but I need its category to find similar products. The first read finds the product and its category. The second uses that category to find candidates. Go excludes `prod_001`, sorts the remaining products by ID and returns up to three as JSON.

Solid arrows show requests. Dotted arrows show the data coming back. The numbers follow one successful request.

```mermaid
---
config:
  flowchart:
    wrappingWidth: 420
    nodeSpacing: 42
    rankSpacing: 55
---
flowchart TD
    browser["<b>My browser</b><br/>GET /recommendations/prod_001"]
    alb["<b>Public load balancer</b><br/>aws_lb.recommendations"]
    server["<b>Fargate task B · Go server</b><br/>10.0.2.10:8000<br/>getRecommendations()"]
    product["<b>DynamoDB · Products table</b><br/>aws_dynamodb_table.products"]
    category["<b>Category index on the same table</b><br/>category-index"]

    browser -->|"1 · HTTP port 80"| alb
    alb -->|"2 · Forward to B<br/>HTTP port 8000"| server
    server -->|"3 · GetItem<br/>ID = prod_001"| product
    product -.->|"Product with category"| server
    server -->|"4 · Query by category"| category
    category -.->|"Matching products"| server
    server -.->|"5 · HTTP 200<br/>Up to three products"| alb
    alb -.->|"6 · JSON response"| browser

    style alb fill:#e8f1fc,stroke:#416791,color:#172033
    style server fill:#fff1df,stroke:#b56516,color:#172033
    classDef data fill:#e8f4ea,stroke:#397746,color:#172033
    class product,category data
```

If the first read finds no product, Go returns `404 Product not found` through the ALB and skips the category query.

### Where I follow the request in Terraform and Go

| Action | Terraform or Go | File |
|---|---|---|
| Accept HTTP on port 80 | `aws_lb_listener.http` | [alb.tf](../../terraform/modules/recommendations-fargate/alb.tf) |
| Choose a healthy target | `aws_lb_target_group.recommendations` | [alb.tf](../../terraform/modules/recommendations-fargate/alb.tf) |
| Configure the target port for task registration | `containerPort = 8000` and `container_port = 8000` | [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf) |
| Route the request to the Go handler | `getRecommendations()` | [routes.go](../../golang/internal/recommendationapi/routes.go) |
| Look up the product by ID | `GetProduct()` calls `GetItem` | [product_repo.go](../../golang/internal/repository/product_repo.go) |
| Read products in the same category | `GetProductsByCategory()` calls `Query` | [product_repo.go](../../golang/internal/repository/product_repo.go) |
| Select up to three other products | `recommend.ForProduct()` | [recommend.go](../../golang/internal/recommend/recommend.go) |
| Send the JSON response | `writeRecommendationJSON()` | [handler.go](../../golang/internal/recommendationapi/handler.go) |

### Where do ECR, ECS and Fargate fit?

ECR stores the image. ECS keeps the tasks running. Fargate provides the CPU and memory for each task. Once the server is running, **the ALB sends HTTP requests directly to Go**. Go reads DynamoDB directly. ECR and the ECS control plane stay outside the request path.
