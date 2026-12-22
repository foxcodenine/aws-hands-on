# Public and private networking

**How can my catalog read DynamoDB without internet access?** The private subnets have a route to DynamoDB through a VPC endpoint. When I enable recommendations, both private subnets also get a route to the internet through a NAT gateway. DynamoDB traffic keeps using the endpoint.

My virtual private cloud (VPC) covers `10.0.0.0/16` in `eu-west-1`. I use two Availability Zones, each with a public and a private subnet. A subnet’s **route table** tells AWS where to send traffic based on its destination.

| Subnets | Route table | Recommendations off | Recommendations on |
|---|---|---|---|
| Public A and B | Public | Internet gateway | Internet gateway |
| Private A and B | Main | No default route | NAT gateway in Public A |

The last two columns show the **default IPv4 route**. AWS uses it only when no more specific route matches.

## Which route table does each subnet use?

With `recommendations_platform = "none"`, I follow the **dotted arrows** from each subnet to the table it uses. The **solid arrows** show where traffic goes. The blue boxes mark the public subnets and their route to the internet gateway.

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
        privA -.-> mainRT["Main table<br/>No default<br/>route"]
        privB -.-> mainRT

        publicRT -->|"0.0.0.0/0"| igw["Internet<br/>gateway"]
        mainRT -->|"DynamoDB"| endpoint["DynamoDB<br/>gateway<br/>endpoint"]
    end
    igw --> internet["Internet"]
    endpoint --> db["DynamoDB"]

    classDef publicPath fill:#e0f2fe,stroke:#0369a1,color:#0c4a6e
    class pubA,pubB,publicRT,igw publicPath
```

I explicitly associate Public A and Public B with the public route table. Private A and Private B have no explicit association, so they automatically use the VPC’s main route table.

The public table’s direct route to the **internet gateway** makes those subnets public. For direct IPv4 internet access, a resource also needs a public IPv4 address and network rules that allow the connection.

## How does AWS choose a route?

AWS automatically adds a **local route** for `10.0.0.0/16` to both tables. In the public table I also configure `0.0.0.0/0`, which matches every IPv4 address. When both routes match, the more specific one wins.

| Destination from Public A | Which route wins? | Where the traffic goes |
|---|---|---|
| `10.0.1.25` | `10.0.0.0/16` covers a smaller range than `0.0.0.0/0`. | Inside the VPC to Private A. |
| `8.8.8.8` | Only `0.0.0.0/0` matches. | To the internet gateway. |

The main table also has a route for the regional DynamoDB service. It points to the **DynamoDB gateway endpoint**. This is how my private Lambdas can reach the products table even with no default route. [How my Lambdas reach other private services](./03-private-networking.md)

## How can a private task reach the internet?

Selecting `fargate` or `ec2` adds the **orange route** to the main table. Both private subnets use that table, so they share one public NAT gateway in Public A. NAT means **Network Address Translation**. It lets resources with private addresses start internet connections and receive replies.

I follow the orange arrow for an internet destination. For a DynamoDB request, the endpoint route is more specific than the orange default route, so the request bypasses NAT.

```mermaid
flowchart TB
    subgraph network["VPC · 10.0.0.0/16 · eu-west-1"]
        privateA["Private A<br/>10.0.1.0/24"] -.-> mainTable["Main<br/>route table"]
        privateB["Private B<br/>10.0.2.0/24"] -.-> mainTable

        subgraph publicA["Public A · 10.0.101.0/24"]
            nat["NAT gateway<br/>+ Elastic IP"]
        end

        mainTable -->|"0.0.0.0/0"| nat
        mainTable -->|"DynamoDB"| ddbEndpoint["DynamoDB<br/>gateway<br/>endpoint"]
        nat --> publicTable["Public<br/>route table"]
        publicB["Public B<br/>10.0.102.0/24"] -.-> publicTable
        publicTable -->|"0.0.0.0/0"| gateway["Internet<br/>gateway"]
    end
    gateway --> web["Internet"]
    ddbEndpoint --> dynamo["DynamoDB"]
    linkStyle 2 stroke:#d97706,stroke-width:3px
```

### What happens when a Fargate task downloads its image?

In this design, a task needs outbound access to pull its container image from Amazon ECR and send logs to CloudWatch Logs. Suppose the task starts in **Private B** with the address `10.0.2.25`.

1. The task connects to a public ECR address. The main table sends the traffic to the NAT gateway in **Public A**, even though the task is in a different Availability Zone.
2. The NAT gateway replaces the task’s private source address with its own private address. Public A’s route table sends the traffic to the internet gateway.
3. The internet gateway maps the NAT gateway’s private address to its **Elastic IP**, a fixed public IPv4 address. That’s the address the destination sees.
4. The reply follows the same path back. The gateways reverse the address translations so the reply reaches `10.0.2.25`.

**Why is Private B still private?** Its default route points to NAT. Someone on the internet can’t start a new connection to the task through that gateway. When a customer requests recommendations, the [public load balancer](./35-load-balancer-and-fargate-security-groups.md) accepts the request and opens a separate connection to the task inside the VPC.

## Where I define the routes in Terraform

[The VPC configuration](../../terraform/vpc.tf) defines the network shared by all three settings of [`recommendations_platform`](../../terraform/variables.tf).

| Resource | What it does |
|---|---|
| `aws_subnet.public` and `aws_subnet.private` | Create one public and one private subnet in each zone. |
| `aws_internet_gateway.main` | Attaches the internet gateway to the VPC. |
| `aws_route_table.public` | Holds the public subnets’ routes. |
| `aws_route.public_internet` | Sends default IPv4 traffic to the internet gateway. |
| `aws_route_table_association.public` | Associates each public subnet with the public table. |
| `aws_vpc_endpoint.dynamodb` | Adds the DynamoDB endpoint route to the main table. |

[The recommendations configuration](../../terraform/recommendations.tf) adds three networking resources when I select Fargate or EC2. With `none`, Terraform leaves out all three.

| Resource | What it does |
|---|---|
| `aws_eip.nat` | Reserves the Elastic IP for outbound connections. |
| `aws_nat_gateway.recommendations` | Creates the public NAT gateway in Public A and assigns it the Elastic IP. |
| `aws_route.private_internet` | Sends default IPv4 traffic from both private subnets to the NAT gateway. |
