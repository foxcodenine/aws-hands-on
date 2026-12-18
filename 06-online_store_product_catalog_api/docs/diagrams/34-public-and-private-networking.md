# Public and private networking

**Lesson 10, Step 11a · Planned layout** — I want to add two public subnets for a future internet-facing load balancer. This diagram combines the [private networking from Lesson 6](./03-private-networking.md) with the additions in [my plan](../plan.md).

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

## Which route table does each subnet use?

Follow the dotted lines from each subnet to its route table. The solid arrows show where selected routes lead.

```mermaid
flowchart TB
    subgraph vpc["VPC · 10.0.0.0/16 · eu-west-1"]
        subgraph a["eu-west-1a"]
            pubA["Public A · planned<br/>10.0.101.0/24"]
            privA["Private A<br/>10.0.1.0/24"]
        end
        subgraph b["eu-west-1b"]
            pubB["Public B · planned<br/>10.0.102.0/24"]
            privB["Private B<br/>10.0.2.0/24"]
        end

        pubA -.-> publicRT["Public route table · planned"]
        pubB -.-> publicRT
        privA -.-> mainRT["Main route table<br/>No default internet route"]
        privB -.-> mainRT

        publicRT -->|"0.0.0.0/0"| igw["Internet gateway · planned"]
        mainRT -->|"DynamoDB destinations"| endpoint["DynamoDB gateway endpoint"]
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
