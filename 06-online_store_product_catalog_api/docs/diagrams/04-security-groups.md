# Security groups

I use this map to follow a connection from a Lambda to my Valkey cache.
The request must be allowed out by the Lambda security group and in by the cache security group.

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    nodeSpacing: 28
    rankSpacing: 40
    curve: linear
---
flowchart LR
    lambda["Lambda VPC connections<br/>All 8 functions use the lambdas group"]
    outgoing["Lambda group - OUT<br/>lambdas_out<br/>Any IPv4 destination<br/>All protocols and ports"]
    incoming{"Cache group - IN<br/>cache_from_lambdas<br/>Source: lambdas group?<br/>TCP destination port: 6379 or 6380?"}
    cache[("ElastiCache Serverless<br/>Valkey cache")]
    blocked["Blocked<br/>No matching allow rule"]

    lambda --> outgoing
    outgoing -->|"Cache connection request"| incoming
    incoming -->|"Source and TCP port match"| cache
    incoming -->|"Source or TCP port does not match"| blocked
    cache -.->|"Reply allowed automatically"| lambda

    classDef function fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef rule fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef storage fill:#e8f4ea,stroke:#397746,color:#1f2937;
    classDef rejected fill:#fdecec,stroke:#b84a4a,color:#1f2937;

    class lambda function;
    class outgoing,incoming rule;
    class cache storage;
    class blocked rejected;
```

Solid arrows follow a new connection through the rule checks. The dotted arrow shows the reply.
The rule boxes represent checks on traffic, not extra network hops.

## My Terraform rules

| Security group | Incoming traffic (ingress) | Outgoing traffic (egress) |
| --- | --- | --- |
| `aws_security_group.lambdas` | No rules for new connections | All protocols and ports to any IPv4 destination (`0.0.0.0/0`) |
| `aws_security_group.cache` | TCP ports 6379–6380 from resources with the `lambdas` group | No rules for new connections |

`lambdas_out` defines the Lambda group's outgoing rule. `cache_from_lambdas` defines the cache
group's incoming rule. Both are in `vpc.tf`.

Terraform removes AWS's initial allow-all outbound rule when creating these security groups.
I explicitly add one back for the Lambda group; I add no outbound rule for the cache group.
([Terraform security-group docs](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/security_group#example-usage))

## How I read it

- **The source is a security group.** `referenced_security_group_id` points to the Lambda group,
  so I allow connections from network interfaces with that group attached. I do not need to
  list Lambda IP addresses. A source outside that group, or traffic using another protocol
  or destination port, has no matching inbound rule on the cache.
  ([AWS security-group rules](https://docs.aws.amazon.com/vpc/latest/userguide/security-group-rules.html#security-group-referencing))
- **Both cache ports are allowed.** ElastiCache Serverless uses 6379 for its primary endpoint
  (reads and writes) and 6380 for its reader endpoint. My Go client starts with the primary
  endpoint passed through `CACHE_ENDPOINT`.
  ([AWS ElastiCache ports](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/set-up.html))
- **Replies are automatic.** Security groups are stateful: they remember an allowed connection.
  The cache can reply without an outbound rule, and Lambda can receive that reply without
  an inbound rule.
  ([AWS security-group basics](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html#vpc-security-groups-basics))
- **Routes still determine where traffic can go.** The Lambda group's `0.0.0.0/0` rule permits
  outgoing IPv4 traffic, but my private subnets have no internet route. The cache uses the
  VPC's local route; DynamoDB uses the gateway endpoint shown in [03-private-networking.md](03-private-networking.md).

All eight Lambdas receive the same group in `lambda.tf`, including `options`. The diagram
shows the network permissions available to them; `options` does not open a cache connection.
Execution roles and their AWS permissions are in [05-lambda-roles-and-policies.md](05-lambda-roles-and-policies.md).

## Source files

- Groups, rules and routes: [vpc.tf](../../terraform/vpc.tf).
- Lambda group attachment: [lambda.tf](../../terraform/lambda.tf).
- Cache group attachment and connection address: [elasticache.tf](../../terraform/elasticache.tf).
- Go cache client: [valkey.go](../../golang/internal/cache/valkey.go).
