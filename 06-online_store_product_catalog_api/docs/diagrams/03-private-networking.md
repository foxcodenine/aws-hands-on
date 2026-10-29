# Private networking

I use this map to see how my Lambdas reach Valkey and DynamoDB without an internet route.
It shows the network configured by Terraform, including connections AWS creates for the services.

```mermaid
flowchart LR
    subgraph region["AWS region: eu-west-1"]
        direction LR

        runtime["AWS Lambda service<br/>8 Go functions<br/>AWS-managed execution environment"]

        subgraph vpc["My VPC: 10.0.0.0/16"]
            direction TB

            subgraph subnet_a["Private subnet: eu-west-1a<br/>10.0.1.0/24"]
                direction LR
                lambda_a["Lambda network interfaces<br/>lambdas security group"]
                cache_a["Cache endpoint network interfaces<br/>cache security group"]
            end

            subgraph subnet_b["Private subnet: eu-west-1b<br/>10.0.2.0/24"]
                direction LR
                lambda_b["Lambda network interfaces<br/>lambdas security group"]
                cache_b["Cache endpoint network interfaces<br/>cache security group"]
            end

            routes["Main route table - shared by both subnets<br/>Local VPC traffic<br/>DynamoDB service route<br/>No internet route"]
            gateway["DynamoDB gateway endpoint<br/>aws_vpc_endpoint.dynamodb"]
        end

        valkey[("ElastiCache Serverless<br/>One shared Valkey cache<br/>AWS-managed service")]
        products[("DynamoDB<br/>Products table and category-index<br/>Outside my VPC")]
    end

    runtime -->|"VPC connection"| lambda_a
    runtime -->|"VPC connection"| lambda_b

    lambda_a -->|"Encrypted cache requests"| cache_a
    lambda_b -->|"Encrypted cache requests"| cache_b
    cache_a -->|"AWS private connection"| valkey
    cache_b -->|"AWS private connection"| valkey

    lambda_a -->|"DynamoDB requests"| routes
    lambda_b -->|"DynamoDB requests"| routes
    routes -->|"DynamoDB traffic"| gateway
    gateway -->|"AWS network"| products

    classDef function fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef connection fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef routing fill:#f2ecfa,stroke:#76509d,color:#1f2937;
    classDef storage fill:#e8f4ea,stroke:#397746,color:#1f2937;

    class runtime function;
    class lambda_a,lambda_b,cache_a,cache_b connection;
    class routes,gateway routing;
    class valkey,products storage;
    style region fill:#f8fafc,stroke:#94a3b8,color:#1f2937;
    style vpc fill:#f5f9ff,stroke:#416791,color:#1f2937;
    style subnet_a fill:#ffffff,stroke:#64748b,color:#1f2937;
    style subnet_b fill:#ffffff,stroke:#64748b,color:#1f2937;
```

The arrows show available network paths; replies use the same connections. The two cache paths
are examples, not a rule that a request must stay in one availability zone.
Interface boxes represent AWS-managed connections, not a fixed count of interfaces or one per function.

## How I read it

1. **Lambda connects into my VPC.** The functions still run in Lambda's AWS-managed network.
   `vpc_config` gives them access through network interfaces (ENIs) in my selected subnets.
   Functions using the same subnet and security group can share these interfaces.
   ([AWS Lambda VPC docs](https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html))
2. **Valkey has private access in both subnets.** ElastiCache creates the cache's VPC endpoint
   connections using the subnets and security group I pass in `elasticache.tf`. Both paths reach
   the same serverless cache; I do not create one cache per subnet. My Go client uses the
   `CACHE_ENDPOINT` address with TLS encryption.
   ([AWS ElastiCache networking docs](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.corecomponents.html))
3. **DynamoDB is outside my VPC.** Both subnets use the VPC's main route table. The gateway
   endpoint adds a route for DynamoDB, so calls stay on the AWS network without using the
   internet. Unlike the cache endpoint connections, this gateway endpoint is a route-table
   connection, not a network interface inside a subnet.
   ([AWS gateway-endpoint docs](https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html))
4. **There is no general internet route.** This configuration has no internet gateway, NAT
   gateway or default internet route. An outbound security-group rule alone cannot provide one.
   Parameter Store access is not wired yet; its endpoint belongs to the next lesson steps.

All eight functions receive the VPC configuration, including `options`, although `options` does
not make cache or DynamoDB calls. The security-group rules are a separate diagram; IAM permissions
are shown in [05-lambda-roles-and-policies.md](05-lambda-roles-and-policies.md).

The cache endpoint interfaces and Lambda ENIs are created by AWS as part of configuring those
services; they are not separate interface resources declared in this Terraform folder.
The cache connection shown here is for Valkey commands, not an ElastiCache management API endpoint.

## Source files

| File | What it configures |
| --- | --- |
| [vpc.tf](../../terraform/vpc.tf) | VPC, two private subnets, security groups and the DynamoDB endpoint's route-table association |
| [lambda.tf](../../terraform/lambda.tf) | All eight functions use both private subnets and the Lambda security group |
| [elasticache.tf](../../terraform/elasticache.tf) | One Valkey cache using both private subnets and the cache security group |

For the API requests, direct S3 photo transfers and logs, see [01-architecture.md](01-architecture.md).
