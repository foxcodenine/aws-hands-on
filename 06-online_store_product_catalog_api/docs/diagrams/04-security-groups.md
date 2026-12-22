# Security groups

A security group controls which network connections are allowed. I check two things for each request. Can it leave Lambda? Can it enter the destination?

## Which connections are allowed?

```mermaid
flowchart TD
    lambda["Lambda<br/>get_product"] --> outgoing["Lambda<br/>security group<br/>Outbound<br/>All IPv4 traffic"]
    outgoing -->|"To Valkey"| cacheRule["Cache<br/>security group<br/>Inbound TCP<br/>6379 and 6380"]
    outgoing -->|"To an interface<br/>endpoint"| endpointRule["Endpoint<br/>security group<br/>Inbound HTTPS<br/>TCP 443"]
    cacheRule -->|"Match"| cache["Valkey"]
    cacheRule -->|"No match"| blocked["Connection<br/>blocked"]
    endpointRule -->|"No match"| blocked
    endpointRule -->|"Match"| settings["Parameter Store"]
    endpointRule -->|"Match"| views["Firehose"]

    classDef compute fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef rule fill:#e8f1fc,stroke:#416791,color:#1f2937,stroke-width:2px
    classDef service fill:#e8f4ea,stroke:#397746,color:#1f2937
    class lambda compute
    class outgoing,cacheRule,endpointRule rule
    class cache,settings,views service
    style blocked fill:#fdecec,stroke:#b84a4a,color:#1f2937
```

**Match** means the request comes from the **Lambda security group** and uses a protocol and port the destination allows. **No match** means the destination blocks the connection.

- **Left branch** — I read a cached product from Valkey on port **6379**. Port **6380** is also available for reads.
- **Right branch** — I use port **443** to read cache settings from Parameter Store or send a product view to Firehose.

For example, TCP port **443** works for Firehose. If I try the same port on Valkey, the Lambda group lets the request out, but the cache group blocks it.

## My Terraform rules

| Security group | New connections in (ingress) | New connections out (egress) | Rule in [vpc.tf](../../terraform/vpc.tf) |
| --- | --- | --- | --- |
| `lambdas` | None | All protocols and ports to any IPv4 address (`0.0.0.0/0`) | `lambdas_out` |
| `cache` | TCP 6379–6380 from `lambdas` | None | `cache_from_lambdas` |
| `endpoints` | TCP 443 from `lambdas` | None | `endpoints_from_lambdas` |

Terraform removes the initial allow-all outbound rule when it creates these groups. I add it back only for `lambdas`. [Terraform security group rules](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/security_group#example-usage)

### How does AWS know the request came from my Lambdas?

Both inbound rules use `referenced_security_group_id = aws_security_group.lambdas.id`. AWS checks whether the source network interface has that group attached. I don’t need to maintain a list of changing IP addresses. The source, protocol and destination port must all match. [AWS security group references](https://docs.aws.amazon.com/vpc/latest/userguide/security-group-rules.html#security-group-referencing)

My seven API Lambdas and `process_image` share this group. That includes `options`, even though it only handles CORS. The ninth Lambda, `transform_views`, runs outside my VPC and doesn’t use this group.

### Why these ports?

- **6379 and 6380** — My Go client uses TLS and starts with the primary Valkey address in `CACHE_ENDPOINT`. Port 6379 supports reads and writes. Port 6380 is for the reader endpoint. [ElastiCache ports](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/set-up.html)
- **443** — My code reads cache settings from Parameter Store and sends product views to Firehose over HTTPS. Each service has its own interface endpoint. Both use the same `endpoints` group.

### How can the cache and endpoints reply without outbound rules?

Security groups are **stateful**. AWS remembers an allowed connection. The destination can reply on that connection, and Lambda can receive the reply without an inbound rule. A new connection in the opposite direction would need its own rules. [AWS security group basics](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html#vpc-security-groups-basics)

## Does allowing all outbound traffic give Lambda internet access?

Only if the subnet also has a route. My Lambda security group stays the same when I change `recommendations_platform`.

| Platform | What happens to internet traffic from either private subnet? |
| --- | --- |
| `none` (default) | There’s no default internet route. The public subnets’ Internet Gateway route applies only to those public subnets. |
| `fargate` or `ec2` | Both private subnets use the main route table’s default route through one NAT gateway in Public A. The VPC-connected Lambdas can use it too. |

In both cases, Valkey and the interface endpoints use private VPC addresses. DynamoDB uses a **gateway endpoint** with a more specific route in the main route table. It needs no endpoint security group. All four services remain reachable without NAT.

I still need [IAM permissions](./05-lambda-roles-and-policies.md) for AWS API calls. For example, reaching Firehose on port 443 lets me connect. The Lambda execution role determines whether I can send a record.

## Where I can follow the details

- [Diagram 03 · Private connections](./03-private-networking.md) · [Diagram 34 · Routes and NAT](./34-public-and-private-networking.md) · [Diagram 35 · Load balancer and Fargate security groups](./35-load-balancer-and-fargate-security-groups.md)
- [Groups and endpoints](../../terraform/vpc.tf) · [Lambda group attachment](../../terraform/lambda.tf) · [Conditional NAT route](../../terraform/recommendations.tf)
- [Cache group and address](../../terraform/elasticache.tf) · [Go Valkey client](../../golang/internal/cache/valkey.go)
