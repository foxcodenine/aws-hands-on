# Public and private networking

**Lesson 10, Step 11 · Terraform configuration** — The first diagram shows routing with recommendations off. The second shows how the private subnets reach the internet with Fargate or EC2 enabled. [Lesson 6 networking](./03-private-networking.md) · [Plan](../plan.md)

## Network at a glance

```text
                    Internet
                       |
                Internet Gateway
                       |
               Public Route Table
                 /           \
        Public Subnet A    Public Subnet B
        10.0.101.0/24      10.0.102.0/24


                Main Route Table
                 /           \
       Private Subnet A    Private Subnet B
         (existing)          (existing)
```

I’ve drawn the two route tables separately because only the public route table will have a route to the internet gateway. All four subnets belong to the same VPC.

## Step 11a — Which route table does each subnet use?

Follow the dotted lines from each subnet to its route table. The solid arrows show where selected routes lead.

```mermaid
flowchart TB
    subgraph vpc["VPC · 10.0.0.0/16 · eu-west-1"]
        subgraph a["eu-west-1a"]
            pubA["Public A<br/>10.0.101.0/24"]
            privA["Private A<br/>10.0.1.0/24"]
        end
        subgraph b["eu-west-1b"]
            pubB["Public B<br/>10.0.102.0/24"]
            privB["Private B<br/>10.0.2.0/24"]
        end

        pubA -.-> publicRT["Public<br/>route table"]
        pubB -.-> publicRT
        privA -.-> mainRT["Main route table<br/>No default<br/>route"]
        privB -.-> mainRT

        publicRT -->|"0.0.0.0/0"| igw["Internet<br/>gateway"]
        mainRT -->|"DynamoDB"| endpoint["DynamoDB<br/>Gateway VPC<br/>Endpoint"]
    end
    igw --> internet["Internet"]
    endpoint --> db["DynamoDB"]

    classDef planned fill:#e0f2fe,stroke:#0369a1,color:#0c4a6e
    class pubA,pubB,publicRT,igw planned
```

## What makes a subnet public?

The route to the internet gateway makes it public. I’ll attach one internet gateway to the VPC and add a default IPv4 route (`0.0.0.0/0`) to the new public route table. That route applies when no more specific route matches the destination.

| Subnets | How I choose their route table |
|---|---|
| Public A and B | I’ll create one `aws_route_table_association` per subnet. Both point to the same public route table. |
| Private A and B | I keep their existing setup. Each automatically uses the VPC’s main route table because it has no explicit association. |

## What’s inside the public route table?

I think of a route table as a list of instructions. Each row is a **route**. The destination tells AWS which IP addresses the rule covers. The target tells AWS where to send matching traffic.

In 11a.2, I create the table and add a route pointing to the internet gateway (IGW). All four subnets still use the main table at this point. In 11a.3, I’ll associate Public A and Public B with this new table.

```text
                         Internet
                            |
                     Internet Gateway
                            ^
                            |
          +-----------------+-----------------+
          |         Public route table        |
          +-----------------+-----------------+
          | Destination     | Target          |
          +-----------------+-----------------+
          | 10.0.0.0/16     | Local VPC       |
          | 0.0.0.0/0       | IGW             |
          +-----------------+-----------------+
```

- **AWS adds the local route** to both tables automatically. `10.0.0.0/16` covers the addresses in my VPC.
- **I add the default route** to the public table through Terraform. `0.0.0.0/0` covers every IPv4 address, including those inside my VPC.

### How does AWS choose a route?

AWS picks the most specific matching route. Once Public A uses this table, I can follow two examples from that subnet.

| Destination IP | Which rules match? | Where does the traffic go? |
|---|---|---|
| `10.0.1.25` | Both rules match. The local `/16` covers a smaller range than `/0`, so it wins. | Inside the VPC, towards Private A. |
| `8.8.8.8` | Only the default `/0` matches. | To the internet gateway. |

### Which Terraform resource does what?

| Resource in [vpc.tf](../../terraform/vpc.tf) | What I use it for |
|---|---|
| `aws_internet_gateway.main` | Attach an internet gateway to my VPC. |
| `aws_route_table.public` | Create the table that holds the routing rules. |
| `aws_route.public_internet` | Add the default route pointing to the gateway. |
| `aws_route_table_association` (11a.3) | Tell each new subnet to use the public table. |

## What I’ll check in the Terraform plan

I’ll look for the internet gateway, two public subnets, one public route table, its default route and two subnet associations. I’ll check that the default route goes on the public table and that the private subnets keep using the main table.

## Step 11c — How a private task will reach the internet

NAT stands for **Network Address Translation**.

### Why do we need it?

Our Fargate tasks will have private IP addresses. In our setup, they need internet access to download Docker images from ECR and send logs to CloudWatch.

The NAT Gateway allows them to make outgoing requests and receive responses without exposing them directly to incoming internet connections.

### Step 11c.3 — Routes with Fargate or EC2 enabled

The **orange arrow** shows the default route I added in [recommendations.tf](../../terraform/recommendations.tf). Both private subnets use the main route table, so they share the NAT gateway in Public A. With `recommendations_platform = "none"`, Terraform leaves out this route, the NAT gateway and its Elastic IP.

```mermaid
flowchart TB
    subgraph network["VPC · 10.0.0.0/16 · eu-west-1"]
        privateA["Private A<br/>10.0.1.0/24"] -.-> mainTable["Main<br/>route table"]
        privateB["Private B<br/>10.0.2.0/24"] -.-> mainTable

        subgraph publicA["Public A · 10.0.101.0/24"]
            nat["NAT gateway<br/>+ Elastic IP"]
        end

        mainTable -->|"0.0.0.0/0"| nat
        mainTable -->|"DynamoDB"| ddbEndpoint["DynamoDB<br/>Gateway VPC<br/>Endpoint"]
        nat --> publicTable["Public<br/>route table"]
        publicB["Public B<br/>10.0.102.0/24"] -.-> publicTable
        publicTable -->|"0.0.0.0/0"| gateway["Internet<br/>gateway"]
    end
    gateway --> web["Internet"]
    ddbEndpoint --> dynamo["DynamoDB"]
    linkStyle 2 stroke:#d97706,stroke-width:3px
```

The NAT gateway uses Public A’s route table to reach the internet gateway. DynamoDB traffic still takes the more specific route through the DynamoDB endpoint.

### Which Terraform resources provide outbound internet access?

I define these three resources in [recommendations.tf](../../terraform/recommendations.tf). Terraform creates them when I select Fargate or EC2.

| Terraform resource | What it does |
|---|---|
| `aws_eip.nat` | Reserves the public IP address that websites see when my tasks connect to them. |
| `aws_nat_gateway.recommendations` | Creates the NAT gateway in Public A and assigns it the Elastic IP. |
| `aws_route.private_internet` | Adds a default route to the main route table so both private subnets send internet traffic through the NAT gateway. |

### How it works

```text
              Internet
                  ↑
          Internet Gateway
                  ↑
            NAT Gateway
           54.72.123.45
           (Public Subnet)
                  ↑
          Main Route Table
                  ↑
           Fargate Task
            10.0.1.25
          (Private Subnet)
```

In this example, `10.0.1.25` is the task’s private IP address and `54.72.123.45` is the NAT Gateway’s public address, called an Elastic IP.

### Internet Gateway vs NAT Gateway

| | Internet Gateway | NAT Gateway |
|---|---|---|
| Purpose | Connects a VPC to the internet | Provides outbound access for private resources |
| Location | Attached to the VPC | Inside a public subnet (in our setup) |
| Outgoing connections | Yes | Yes |
| Unsolicited incoming connections | Possible with proper configuration | No |

### A simple example

Imagine your Fargate task wants to download something from the internet.

1. The task sends a request to the NAT Gateway.
2. The NAT Gateway replaces the task’s private IP address with its own private IP address.
3. The Internet Gateway translates the NAT Gateway’s private address to its Elastic IP.
4. The destination sees the Elastic IP.
5. The response travels back to the Fargate task.

**The private task can initiate a connection to the internet, but someone on the internet cannot initiate a connection to the task through the NAT Gateway.**
