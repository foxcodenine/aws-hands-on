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

Both tables also have a local route for `10.0.0.0/16`. For example, traffic from Public A to an address in Private B stays inside the VPC because the local route is more specific than `0.0.0.0/0`.

## What I’ll check in the Terraform plan

I’ll look for the internet gateway, two public subnets, one public route table, its default route and two subnet associations. I’ll check that the default route goes on the public table and that the private subnets keep using the main table.
