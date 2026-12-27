# ECS cluster, service, task definition and tasks

I want two copies of my Go recommendations server running. **I describe one copy in a task definition. The ECS service keeps two tasks running from that definition.** If one stops, ECS starts a replacement.

This is my planned setup when I choose `recommendations_platform = "fargate"`. The default `none` leaves it out.

| My question | Who does it? |
| --- | --- |
| Where do I store the Docker image? | **Amazon ECR** stores the image in a repository. |
| Who manages the running containers? | **Amazon Elastic Container Service (ECS)** starts and replaces tasks. |
| Where do I group my services and tasks? | An **ECS cluster** groups them under one name. |
| What should each copy run? | An **ECS task definition** specifies the image, resources and settings. |
| How many copies should stay running? | My **ECS service** requests two with `desired_count = 2`. |
| What actually runs? | Each **ECS task** runs one copy of my Go container. |
| Who provides CPU and memory? | **AWS Fargate** supplies the compute for each task. |
| Who distributes incoming requests? | The **Application Load Balancer (ALB)** picks a task for each request. |

## 1. Which resources does Terraform connect?

I start at the blue service in [ecs.tf](../../terraform/modules/recommendations-fargate/ecs.tf). Each arrow means **uses a value from**. An ARN is an AWS resource identifier. Using the cluster’s ARN tells ECS which cluster the service belongs to.

```mermaid
---
config:
  flowchart:
    wrappingWidth: 310
---
flowchart TD
    service["aws_ecs_service.recommendations<br/>Keep two tasks running"]
    cluster["aws_ecs_cluster.main<br/>Group my services and tasks"]
    definition["aws_ecs_task_definition.recommendations<br/>Describe one task"]
    group["aws_lb_target_group.recommendations<br/>Register task addresses here"]
    repo["data.aws_ecr_repository.recommendations<br/>Look up the existing repository"]
    service -->|"cluster ARN"| cluster
    service -->|"task definition ARN"| definition
    service -->|"target group ARN"| group
    definition -->|"Image URL uses repository URL"| repo
    style service fill:#e8f1fc,stroke:#416791,color:#172033
    style group fill:#e8f4ea,stroke:#397746,color:#172033
    style definition fill:#fff1df,stroke:#b56516,color:#172033
```

The [registry stack](../../terraform/registry/ecr.tf) creates `aws_ecr_repository.recommendations`. The Fargate module uses `data.aws_ecr_repository.recommendations` to read its URL. The word **data** explains why these two similar names point to just one repository.

The task definition is reusable configuration. It doesn’t call ECR or start a container. The next diagram shows what ECS reads when it starts a task.

## 2. What’s inside the task definition?

I read the outer box as settings for the whole task. The orange box describes the one container inside it. The arrows from the [IAM roles](./36-ecs-roles-and-permissions.md) show which operations they allow. Follow ECR down to see how the image becomes a running container.

```mermaid
---
config:
  flowchart:
    wrappingWidth: 310
---
flowchart TD
    subgraph blueprint["Task definition · aws_ecs_task_definition.recommendations"]
        settings["Fargate · Linux · X86_64<br/>256 CPU units · 512 MiB memory<br/>awsvpc · One network interface per task"]
        app["Essential container · recommendations<br/>image = local.image_url<br/>containerPort = 8000 · TCP<br/>PRODUCTS_TABLE = var.table_name<br/>PORT = 8000"]
        execution["Execution role · Used by ECS<br/>aws_iam_role.execution"]
        role["Task role · Used by Go<br/>aws_iam_role.task"]
        settings ~~~ app
        app ~~~ execution
        app ~~~ role
    end
    execution -->|"Pull image"| ecr["ECR"]
    execution -->|"Send logs"| logs["CloudWatch Logs"]
    role -->|"Read products"| db["DynamoDB"]
    ecr -->|"Fargate pulls the image"| running["One running task on Fargate<br/>Go starts and listens on port 8000"]
    style running fill:#fff1df,stroke:#b56516,color:#172033
    style blueprint fill:#f5f9ff,stroke:#416791,color:#172033
    style app fill:#fff1df,stroke:#b56516,color:#172033
```

### How does ECS know which Docker image to run?

1. I run the [GitHub Actions registry-push job](../../../.github/workflows/06-online_store_product_catalog_api.yaml). It tags the image with `git-` followed by the full Git commit SHA and pushes it to ECR.
2. I pass that same tag to Terraform with `-var='recommendations_image_tag=git-<full-commit-sha>'`, replacing the placeholder with the actual SHA.
3. The [module call](../../terraform/recommendations.tf) passes that value as `image_tag`. In `ecs.tf`, `local.image_url` combines the repository URL and tag into `<repository_url>:<tag>`.
4. ECS uses the task definition to start two tasks on Fargate. For each task, Fargate pulls the image using the execution role and starts the container. Both tasks run the same image with separate private IPs.

I can use `test` for a plan because Terraform looks up the repository without checking that tag. To start a task, I need a tag that actually exists in ECR.

The [Go server](../../golang/cmd/recommendations/main.go) reads `PORT` and listens on port 8000. The `containerPort` mapping tells ECS which port the service can register. If the essential container exits, its task stops.

### How do container logs reach CloudWatch?

My Go program writes to standard output and standard error. The `awslogs` driver sends both to the shared log group `/ecs/${var.name_prefix}-recommendations` in `eu-west-1`. The execution role grants `logs:CreateLogStream` and `logs:PutLogEvents`.

Each stream name combines the prefix, container name and task ID. I can tell which copy produced a message even though both run the same code.

| Task | Stream in the shared log group |
| --- | --- |
| A | `ecs/recommendations/<task-id-A>` |
| B | `ecs/recommendations/<task-id-B>` |

I keep application logs for seven days. **Container Insights** collects performance data such as CPU and memory usage. I disabled it on the cluster. The log driver still sends my application messages.

## 3. Who registers tasks and replaces a failed one?

The blue ECS service manages the orange tasks inside the cluster. The green target group holds their private addresses. The arrows show what ECS does when task A stops and task B keeps running.

```mermaid
flowchart TD
    subgraph cluster["ECS cluster · aws_ecs_cluster.main"]
        service["ECS service · desired_count = 2<br/>Uses the same task definition"]
        a["Fargate task A<br/>Stopped"]
        b["Fargate task B<br/>Still running"]
        c["Fargate task C<br/>New private IP"]
        service -->|"Replaces"| a
        service -->|"Keeps running"| b
        service -->|"Starts replacement"| c
    end
    group["ALB target group<br/>Registered tasks after replacement · B and C"]
    service -->|"ECS removes A and registers C on port 8000"| group
    style cluster fill:#f5f9ff,stroke:#416791,color:#172033
    style service fill:#e8f1fc,stroke:#416791,color:#172033
    style a fill:#f8fafc,stroke:#64748b,color:#172033
    style group fill:#e8f4ea,stroke:#397746,color:#172033
    classDef task fill:#fff1df,stroke:#b56516,color:#172033
    class b,c task
```

ECS initially registers A and B using the service’s `load_balancer` block. When A stops, ECS deregisters A and registers C’s private IP with port 8000. The ALB checks `GET /health` on C and expects HTTP 200. ECS gives each new task 30 seconds before acting on failed load balancer health checks.

**What if the new image is broken?** Replacing one stopped task keeps the same version running. If a new deployment repeatedly fails to start healthy tasks, the deployment circuit breaker can stop the rollout and restore the last completed deployment. On the first deployment there’s no previous version to restore.

## 4. Who handles my browser request?

Here the arrows show actual requests. I follow one example where the ALB picks B. The [target group](./35-load-balancer-and-fargate-security-groups.md) helps the ALB choose a destination. The ALB connects directly to the chosen task.

```mermaid
flowchart TD
    browser["My browser"] -->|"GET /recommendations/prod_001"| alb["Public ALB<br/>HTTP listener on port 80"]
    alb -->|"HTTP to private IP on port 8000"| server["Task B · Go HTTP server"]
    server -->|"GetItem · Read prod_001"| table["DynamoDB · Products table"]
    server -->|"Query · Find products in its category"| index["DynamoDB · category-index"]
    style alb fill:#e8f1fc,stroke:#416791,color:#172033
    style server fill:#fff1df,stroke:#b56516,color:#172033
```

My [Go handler](../../golang/internal/recommendationapi/handler.go) first looks up the product. If it exists, the handler uses its category for the second read. It excludes the viewed product and returns up to three recommendations through the ALB to my browser.

ECR supplied the image at startup. ECS keeps the tasks running. Neither handles the browser request.
