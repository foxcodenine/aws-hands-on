# Load balancer and Fargate security groups

**Lesson 10, Steps 12 and 13b** — I use two security groups to control who can reach the recommendations server. The diagram shows the planned Fargate setup. I’ve defined the load balancer’s security group and its inbound rule in Step 12. The other three rules come in Step 13b. [Terraform configuration](../../terraform/recommendations.tf)

## How a request reaches my Go server

When I request `GET /recommendations/prod_001`, my browser connects to the Application Load Balancer (ALB) on port 80. The ALB chooses one healthy task and opens a second connection to my Go server on port 8000.

```mermaid
flowchart TB
    client["My browser on the internet"]
    subgraph publicSubnets["Public subnets A and B"]
        alb["Application Load Balancer<br/>ALB security group"]
    end
    subgraph privateSubnets["Private subnets · shared task security group"]
        taskA["Fargate task A<br/>Go server · port 8000"]
        taskB["Fargate task B<br/>Go server · port 8000"]
    end
    client -->|"HTTP · TCP 80"| alb
    alb -->|"TCP 8000"| taskA
    alb -->|"TCP 8000"| taskB
```

## Which rules allow each connection?

The same connection is **outbound** for the ALB and **inbound** for the task. I need a rule at each end to allow it.

| Security group | Direction | Traffic | Allowed source or destination | Step |
|---|---|---|---|---|
| ALB | Inbound | TCP 80 | From any IPv4 address (`0.0.0.0/0`) | 12 |
| ALB | Outbound | TCP 8000 | To the task security group | 13b |
| Tasks | Inbound | TCP 8000 | From the ALB security group | 13b |
| Tasks | Outbound | All IPv4 traffic | To any IPv4 address (`0.0.0.0/0`) | 13b |

Security groups are **stateful**. Once a connection is allowed, its replies can travel back automatically. The task’s outbound rule lets it start its own connections, for example to DynamoDB. The subnet’s route table determines where that traffic goes. [Diagram 34 — Public and private networking](./34-public-and-private-networking.md)

## Why use security group IDs?

If ECS replaces task A, the new task can get a different private IP address. It joins the same task security group, so the ALB’s outbound rule still matches. I don’t need to update the rule each time a task changes.

In Step 13a, I passed the ALB security group ID into my Fargate module as `alb_security_group_id`. In Step 13b, I’ll use `var.alb_security_group_id` as the allowed source for port 8000. That also lets the ALB call `/health` on each task. [Module inputs](../../terraform/modules/recommendations-fargate/variables.tf)
