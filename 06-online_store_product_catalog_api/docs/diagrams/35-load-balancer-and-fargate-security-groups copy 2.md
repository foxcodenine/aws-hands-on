# Load balancing, traffic routing and security groups

In my planned Fargate setup, I use the public address of an Application Load Balancer (ALB) for recommendations. My browser can keep using that address even when ECS replaces a task and its private IP changes.

## How does a request reach one task?

I follow `GET /recommendations/prod_001` from top to bottom. **One request goes to one task.** The two bottom arrows show possible destinations. The private IP addresses are examples.

```mermaid
---
config:
  flowchart:
    rankSpacing: 24
    wrappingWidth: 260
---
flowchart TD
    browser["My browser on the internet"]
    subgraph publicALB["Public ALB · aws_lb.recommendations"]
        listener["HTTP listener<br/>aws_lb_listener.http<br/>Port 80"]
    end
    targets["Target group<br/>aws_lb_target_group.recommendations<br/>Health check · GET /health<br/>Expected status · 200"]
    subgraph privateTasks["Private subnets A and B"]
        serverA["Fargate task A<br/>10.0.1.25:8000"]
        serverB["Fargate task B<br/>10.0.2.36:8000"]
    end

    browser -->|"HTTP port 80"| publicALB
    listener -->|"Default action · Forward"| targets
    targets -->|"HTTP port 8000"| serverA
    targets -->|"HTTP port 8000"| serverB

    style browser fill:#f8fafc,stroke:#64748b,color:#172033
    style publicALB fill:#f5f9ff,stroke:#416791,color:#172033
    style listener fill:#e8f1fc,stroke:#416791,color:#172033
    style targets fill:#e8f4ea,stroke:#397746,color:#172033
    style privateTasks fill:#fffaf2,stroke:#b56516,color:#172033
    classDef task fill:#fff1df,stroke:#b56516,color:#172033
    class serverA,serverB task
```

- **Blue · Load balancer and listener.** My browser uses the DNS name of [`aws_lb.recommendations`](../../terraform/recommendations.tf). The listener accepts HTTP on port 80.
- **Green · Target group.** ECS registers each task’s private IP and port. The ALB uses that list to select a healthy task and forwards the request directly to it.
- **Orange · Fargate tasks.** Each runs a copy of my Go server. If the ALB picks task A, the server at `10.0.1.25:8000` handles the request and sends its response back through the ALB.

The [listener in Terraform](../../terraform/modules/recommendations-fargate/alb.tf) connects the two resources. `load_balancer_arn = var.alb_arn` identifies the ALB it belongs to. Its default action uses `target_group_arn = aws_lb_target_group.recommendations.arn` to choose where to forward requests.

### What if task A stops responding?

The ALB periodically calls [`GET /health`](../../golang/internal/recommendationapi/handler.go) on **both** tasks. The target group uses `traffic-port`, so the checks also use port 8000. HTTP 200 means the Go server answered. This endpoint doesn’t check DynamoDB.

If A fails enough consecutive checks and B stays healthy, the ALB sends new requests to B. If all registered targets become unhealthy, the ALB can route to any of them. AWS calls this [failing open](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html).

## How does a request travel from my browser to my Go application?

I configure **one AWS listener** on the load balancer. My browser connects to it on **port 80**. The ALB then opens a separate connection to **port 8000** on a private Fargate task, where my Go HTTP server handles the request.

The solid arrows show where the HTTP request goes. The dotted arrow shows how the ALB chooses a destination.

```mermaid
---
config:
  flowchart:
    rankSpacing: 28
    wrappingWidth: 260
---
flowchart TD
    client["My browser"]
    front["Public Application Load Balancer<br/>aws_lb_listener.http<br/>Accepts HTTP on port 80<br/>Uses the target group to pick a task"]
    group["Target group<br/>Registered task IPs and ports<br/>Default port 8000"]
    backend["Private Fargate task<br/>My Go HTTP server<br/>server.ListenAndServe()<br/>Listens on port 8000<br/>Runs the request handler"]
    client -->|"Browser sends HTTP to port 80"| front
    front -->|"ALB sends HTTP to port 8000"| backend
    front -.->|"Chooses a healthy task from"| group
    style client fill:#f8fafc,stroke:#64748b,color:#172033
    style front fill:#e8f1fc,stroke:#416791,color:#172033
    style group fill:#e8f4ea,stroke:#397746,color:#172033
    style backend fill:#fff1df,stroke:#b56516,color:#172033
```

The **green target group** is a list of destinations. For example, if the **blue ALB** picks `10.0.1.25:8000`, it sends the request directly to the **orange Go server** at that address. The target group never receives the HTTP request.

### Why do I set port 8000 in three places?

I want the ALB to send traffic to the same port that ECS registers and my Go server listens on.

| Where I set it | What it tells the service |
| --- | --- |
| [Target group](../../terraform/modules/recommendations-fargate/alb.tf) · `port = 8000` | The ALB uses this destination port by default when connecting to a task. |
| [ECS task definition](../../terraform/modules/recommendations-fargate/ecs.tf) · `containerPort = 8000` | ECS knows which container port the service can register with the target group. Declaring the port doesn’t start a server. |
| [Go server](../../golang/cmd/recommendations/main.go) · `PORT=8000` | My code reads the environment variable, sets the server address to `:8000` and calls `ListenAndServe()`. It defaults to 8000 if `PORT` is empty. |

If I change only `PORT` to 9000, Go listens on 9000 while the ALB still checks 8000. The health checks fail even though the Go process is running.

## Which security groups allow these connections?

I follow the **solid arrows** from top to bottom. My browser can reach port 80 on the ALB. Only the ALB’s security group can start connections to the Go servers on port 8000.

```mermaid
flowchart TB
    client["My browser"]
    subgraph publicSubnets["Public subnets A and B"]
        subgraph albSG["aws_security_group.alb"]
            albIn["Inbound<br/>alb_http<br/>TCP 80"]
            alb["Application<br/>Load Balancer"]
            albOut["Outbound<br/>alb_to_tasks<br/>TCP 8000"]
        end
    end
    subgraph privateSubnets["Private subnets A and B"]
        subgraph taskSG["aws_security_group.tasks"]
            taskIn["Inbound<br/>tasks_from_alb<br/>TCP 8000"]
            taskA["Fargate task A<br/>Go · TCP 8000"]
            taskB["Fargate task B<br/>Go · TCP 8000"]
            taskOut["Outbound<br/>tasks_ipv4<br/>All IPv4"]
        end
    end
    destination["Any IPv4 destination<br/>0.0.0.0/0"]
    client -->|"HTTP · TCP 80"| alb
    alb -->|"TCP 8000"| taskA
    alb -->|"TCP 8000"| taskB
    taskSG -.->|"All outbound IPv4"| destination
    classDef inbound fill:#e0f2fe,stroke:#0284c7,color:#0c4a6e
    classDef outbound fill:#dcfce7,stroke:#16a34a,color:#14532d
    class albIn,taskIn inbound
    class albOut,taskOut outbound
```

The **outer boxes** show where the ALB and tasks run. The **inner boxes** group each resource with the security rules that apply to it. Blue means the resource can accept a connection. Green means it can start one.

### Why does port 8000 appear twice in the rules?

Suppose the ALB picks task A. The same connection is **outbound for the ALB** and **inbound for task A**. The green `alb_to_tasks` rule lets the ALB connect to the tasks. The blue `tasks_from_alb` rule lets task A accept that connection. The ALB also uses these rules to check `/health` on each task.

### What does the dashed arrow mean?

The **dashed arrow** shows a separate connection that either task can start, for example to read products from DynamoDB. The `tasks_ipv4` rule allows outbound traffic to any IPv4 address. The [subnet’s route table](./34-public-and-private-networking.md) determines where the traffic goes.

The Go server can reply to the ALB without using `tasks_ipv4`. Security groups are **stateful**, which means they automatically allow replies to an accepted connection.

### Which rules allow each connection?

| Security group | Direction | Traffic | Allowed source or destination | Terraform rule |
|---|---|---|---|---|
| ALB | Inbound | TCP 80 | From any IPv4 address (`0.0.0.0/0`) | `aws_vpc_security_group_ingress_rule.alb_http` |
| ALB | Outbound | TCP 8000 | To the task security group | `aws_vpc_security_group_egress_rule.alb_to_tasks` |
| Tasks | Inbound | TCP 8000 | From the ALB security group | `aws_vpc_security_group_ingress_rule.tasks_from_alb` |
| Tasks | Outbound | All IPv4 traffic | To any IPv4 address (`0.0.0.0/0`) | `aws_vpc_security_group_egress_rule.tasks_ipv4` |

### Why use security group IDs?

If ECS replaces task A, the new task can get a different private IP address. It joins the same task security group, so I don’t need to change either port 8000 rule.

I define the ALB security group and its inbound rule in [recommendations.tf](../../terraform/recommendations.tf). I pass the group’s ID to the Fargate module through [`alb_security_group_id`](../../terraform/modules/recommendations-fargate/variables.tf). In [security_groups.tf](../../terraform/modules/recommendations-fargate/security_groups.tf), I use that ID to attach `alb_to_tasks` to the ALB’s group and to specify the allowed source for `tasks_from_alb`.
