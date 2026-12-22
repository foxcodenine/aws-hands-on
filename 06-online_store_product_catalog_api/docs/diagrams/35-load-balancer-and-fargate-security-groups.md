# How a browser reaches the recommendations service on Fargate

In this design, **my browser can reach the public load balancer, but it can’t connect directly to the Go servers**. Each server runs in a Fargate task in a private subnet. Both tasks share a security group that accepts connections on port 8000 only from the load balancer’s security group.

## How a request reaches my Go server

I follow the **solid arrows** from top to bottom for a request to `GET /recommendations/prod_001`.

1. **Browser → load balancer.** My browser sends an HTTP request to the Application Load Balancer (ALB) on port 80. The ALB’s inbound rule `alb_http` allows this from any IPv4 address.
2. **Load balancer → one task.** The ALB chooses one healthy task and forwards the request to its Go server on port 8000. The two arrows show the two possible destinations. Each request goes to just one of them.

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

## Why does port 8000 appear twice in the rules?

Suppose the ALB picks task A. The same connection is **outbound for the ALB** and **inbound for task A**. The green `alb_to_tasks` rule lets the ALB connect to the tasks. The blue `tasks_from_alb` rule lets task A accept that connection. The ALB also uses these rules to check `/health` on each task.

## What does the dashed arrow mean?

The **dashed arrow** shows a separate connection that either task can start, for example to read products from DynamoDB. The `tasks_ipv4` rule allows outbound traffic to any IPv4 address. The [subnet’s route table](./34-public-and-private-networking.md) determines where the traffic goes.

The Go server can reply to the ALB without using `tasks_ipv4`. Security groups are **stateful**, which means they automatically allow replies to an accepted connection.

## Which rules allow each connection?

| Security group | Direction | Traffic | Allowed source or destination | Terraform rule |
|---|---|---|---|---|
| ALB | Inbound | TCP 80 | From any IPv4 address (`0.0.0.0/0`) | `aws_vpc_security_group_ingress_rule.alb_http` |
| ALB | Outbound | TCP 8000 | To the task security group | `aws_vpc_security_group_egress_rule.alb_to_tasks` |
| Tasks | Inbound | TCP 8000 | From the ALB security group | `aws_vpc_security_group_ingress_rule.tasks_from_alb` |
| Tasks | Outbound | All IPv4 traffic | To any IPv4 address (`0.0.0.0/0`) | `aws_vpc_security_group_egress_rule.tasks_ipv4` |

## Why use security group IDs?

If ECS replaces task A, the new task can get a different private IP address. It joins the same task security group, so I don’t need to change either port 8000 rule.

I define the ALB security group and its inbound rule in [recommendations.tf](../../terraform/recommendations.tf). I pass the group’s ID to the Fargate module through [`alb_security_group_id`](../../terraform/modules/recommendations-fargate/variables.tf). In [security_groups.tf](../../terraform/modules/recommendations-fargate/security_groups.tf), I use that ID to attach `alb_to_tasks` to the ALB’s group and to specify the allowed source for `tasks_from_alb`.
