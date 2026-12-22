# Private networking

My catalog Lambdas can reach **Valkey, DynamoDB, Parameter Store and Firehose without internet access**. Turning on recommendations adds a way out to the internet. Those four connections stay private.

## How my Lambdas reach each service

```mermaid
flowchart LR
    functions["8 Go Lambdas"] --> eni["Lambda network<br/>interfaces<br/>Private subnets<br/>A and B"]
    eni -->|"TLS"| cache["Private cache<br/>endpoint"]
    cache --> valkey[("One shared<br/>Valkey cache")]
    eni --> main["Main<br/>route table"]
    main -->|"DynamoDB route"| gateway["Gateway<br/>endpoint"]
    gateway --> products[("DynamoDB<br/>Products table")]
    eni -->|"HTTPS"| ssm["SSM interface<br/>endpoint"]
    ssm --> settings["Parameter Store<br/>Cache settings"]
    eni -->|"HTTPS"| fire["Firehose<br/>interface<br/>endpoint"]
    fire --> views["Amazon Data<br/>Firehose<br/>Product views"]

    classDef compute fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef network fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef service fill:#e8f4ea,stroke:#397746,color:#1f2937
    class functions compute
    class eni,cache,main,gateway,ssm,fire network
    class valkey,products,settings,views service
```

I follow one row at a time. For example, `get_product` can read a cached product from Valkey, then send a view to Firehose. Each call takes its own path.

| Destination | How the connection works |
| --- | --- |
| **Valkey** | My Go client uses `CACHE_ENDPOINT` with TLS encryption. ElastiCache provides private connections in both subnets to one shared serverless cache. The cache security group allows TCP ports 6379–6380 from the Lambda group. |
| **DynamoDB** | DynamoDB sits outside my VPC. A **gateway endpoint** adds a route to the main route table for the Products table and its `category-index`. Both private subnets use that route. |
| **Parameter Store** | My code reads the cache switch and product lifetime through the Systems Manager (SSM) **interface endpoint**. |
| **Firehose** | `get_product` sends product views through a separate **interface endpoint**. |

Each **interface endpoint** has a private IP address in each private subnet. Private DNS resolves the usual AWS service names to those addresses, so my Go code can use the standard names. Both endpoints share the `endpoints` security group, which allows HTTPS on TCP port 443 from the Lambda group.

### Why does the diagram show eight Lambdas when I have nine?

My seven API Lambdas and `process_image` use `vpc_config`. AWS runs the functions in its own network and connects them to my VPC through network interfaces (ENIs). Functions with the same subnet and security group can share an ENI. Even `options` has this configuration, although it only returns CORS headers.

The ninth Lambda, `transform_views`, reads DynamoDB from outside my VPC. It doesn’t use my gateway endpoint.

## Where the connections sit in my VPC

My Terraform configuration places four subnets in one VPC (`10.0.0.0/16`) across two availability zones in `eu-west-1`.

I can start at either private subnet and follow the arrows to the same AWS services. The dotted path appears only when I select `fargate` or `ec2`.

```mermaid
flowchart LR
    subgraph region["AWS Region · eu-west-1"]
        runtime["AWS Lambda<br/>8 functions<br/>linked to VPC"]

        subgraph vpc["My VPC · 10.0.0.0/16"]
            subgraph subnet_a["Private A · eu-west-1a · 10.0.1.0/24"]
                lambda_a["Lambda ENIs<br/>lambdas group"]
                cache_a["Cache interface<br/>cache group"]
                endpoints_a["SSM and<br/>Firehose<br/>interfaces<br/>endpoints group"]
                lambda_a -->|"TLS"| cache_a
                lambda_a -->|"HTTPS"| endpoints_a
            end

            subgraph subnet_b["Private B · eu-west-1b · 10.0.2.0/24"]
                lambda_b["Lambda ENIs<br/>lambdas group"]
                cache_b["Cache interface<br/>cache group"]
                endpoints_b["SSM and<br/>Firehose<br/>interfaces<br/>endpoints group"]
                lambda_b -->|"TLS"| cache_b
                lambda_b -->|"HTTPS"| endpoints_b
            end

            routes["Main<br/>route table<br/>Private A and B"]
            gateway["DynamoDB<br/>gateway<br/>endpoint"]
            public_a["Public A<br/>eu-west-1a<br/>10.0.101.0/24"]
            public_b["Public B<br/>eu-west-1b<br/>10.0.102.0/24"]
            nat["Optional<br/>NAT gateway<br/>in Public A<br/>with Elastic IP"]
            public_routes["Public<br/>route table"]
            igw["Internet<br/>gateway"]
        end

        valkey[("One shared<br/>Valkey cache")]
        services["Parameter Store<br/>and Firehose"]
        products[("DynamoDB<br/>Products table")]
    end

    runtime --> lambda_a
    runtime --> lambda_b
    cache_a --> valkey
    cache_b --> valkey
    endpoints_a --> services
    endpoints_b --> services
    lambda_a --> routes
    lambda_b --> routes
    routes -->|"DynamoDB"| gateway
    gateway --> products
    routes -.->|"Optional default route"| nat
    nat -.-> public_routes
    public_a --> public_routes
    public_b --> public_routes
    public_routes -->|"0.0.0.0/0"| igw
    igw --> internet["Internet"]

    classDef compute fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef connection fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef routing fill:#f2ecfa,stroke:#76509d,color:#1f2937
    classDef service fill:#e8f4ea,stroke:#397746,color:#1f2937
    class runtime,nat compute
    class lambda_a,lambda_b,cache_a,cache_b,endpoints_a,endpoints_b,public_a,public_b connection
    class routes,gateway,public_routes,igw routing
    class valkey,products,services service
    style region fill:#f8fafc,stroke:#94a3b8,color:#1f2937
    style vpc fill:#f5f9ff,stroke:#416791,color:#1f2937
    style subnet_a fill:#ffffff,stroke:#64748b,color:#1f2937
    style subnet_b fill:#ffffff,stroke:#64748b,color:#1f2937
```

I’ve grouped the SSM and Firehose interfaces together to save space. Each service has its own interface in each private subnet. The arrows show example paths. A request can cross availability zones, and replies use the same connection.

## When can my subnets reach the internet?

| Subnets | A · eu-west-1a | B · eu-west-1b | Shared route table |
| --- | --- | --- | --- |
| Public | `10.0.101.0/24` | `10.0.102.0/24` | Public table → Internet Gateway |
| Private | `10.0.1.0/24` | `10.0.2.0/24` | Main table → optional NAT gateway |

**With `recommendations_platform = "none"` (default)**, the public subnets still have their internet route. The private subnets have no default internet route. Allowing outbound traffic in a security group alone won’t give them one.

**With `fargate` or `ec2`**, Terraform adds one NAT gateway with an Elastic IP in Public A. Both private subnets share this outbound path.

```text
Private A or B → Main route table → NAT gateway in Public A
                                          ↓
Internet ← Internet Gateway ← Public route table
```

The main table sends traffic to NAT only when no more specific route matches (`0.0.0.0/0`). DynamoDB still uses its gateway endpoint. Valkey and the two interface endpoints still use local VPC addresses.

This lets private resources start internet connections and receive replies. For example, a future Fargate task can pull its image from ECR. The NAT gateway won’t accept a new connection from a browser to that task.

## Where I can follow the details

- [Diagram 01 · Application architecture](./01-architecture.md) · [Diagram 34 · Route tables and NAT](./34-public-and-private-networking.md) · [Diagram 35 · Planned load balancer and task connections](./35-load-balancer-and-fargate-security-groups.md)
- [VPC, subnets and endpoints](../../terraform/vpc.tf) · [Lambda connections](../../terraform/lambda.tf) · [Valkey](../../terraform/elasticache.tf) · [Platform choice](../../terraform/variables.tf) · [Conditional NAT route](../../terraform/recommendations.tf)
- AWS reference — [Lambda networking](https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html) · [ElastiCache](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.corecomponents.html) · [Gateway endpoints](https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html)
