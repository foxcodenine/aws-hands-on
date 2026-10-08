# AWS Security Groups — A Simple Explanation

## The goal

Your **Lambda functions** need to talk to your **ElastiCache (Valkey) cache**, but the cache should accept connections **only from the Lambdas**.

```text
                 AWS VPC
  +----------------------------------------+
  |                                        |
  |   Lambda                 Cache         |
  |   [SG: lambdas]          [SG: cache]   |
  |                                        |
  |       |                       ^        |
  |       +---- TCP 6379/6380 ---+        |
  |         Request allowed!              |
  |                                        |
  |       <------ Reply ---------          |
  |         Allowed automatically          |
  |                                        |
  +----------------------------------------+
```

Think of a **security group** as a set of network traffic rules attached to a resource.

There are two directions:

- **Egress** = traffic **going OUT** of a resource.
- **Ingress** = traffic **coming IN** to a resource.

For a Lambda request to reach the cache:

1. The Lambda security group must allow the request **out**.
2. The cache security group must allow the request **in**.

## Step 1: Create the Lambda security group

```hcl
resource "aws_security_group" "lambdas" {
  name        = "${local.name}-lambdas"
  description = "Lambdas that read or write products"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-lambdas"
  }
}
```

This creates a security group named `lambdas` in your VPC. **It has no ingress or egress rules yet** (because your Terraform configuration manages rules separately).

## Step 2: Let Lambda send traffic OUT

```hcl
resource "aws_vpc_security_group_egress_rule" "lambdas_out" {
  security_group_id = aws_security_group.lambdas.id
  description       = "Anything out; the private subnets limit where it can go"
  ip_protocol       = "-1"
  cidr_ipv4         = "0.0.0.0/0"
}
```

In plain English: **"Lambda, you can send IPv4 traffic to any destination, with any protocol."**

| Terraform value | Meaning |
|---|---|
| `egress_rule` | Outgoing traffic |
| `security_group_id` | Which security group this rule belongs to |
| `ip_protocol = "-1"` | All protocols |
| `cidr_ipv4 = "0.0.0.0/0"` | All IPv4 destinations |

**Important:** An egress rule does **not** automatically provide internet access. The subnet's routes and network connectivity still matter. Lambda can reach only destinations for which a working network path exists.

## Step 3: Create the cache security group

```hcl
resource "aws_security_group" "cache" {
  name        = "${local.name}-cache"
  description = "The ElastiCache cache"
  vpc_id      = aws_vpc.main.id

  tags = {
    Name = "${local.name}-cache"
  }
}
```

This creates a separate security group for the cache. Initially it also has **no rules**.

## Step 4: Let the cache receive traffic from Lambda ONLY

```hcl
resource "aws_vpc_security_group_ingress_rule" "cache_from_lambdas" {
  security_group_id            = aws_security_group.cache.id
  description                  = "Valkey, from the Lambdas only"
  ip_protocol                  = "tcp"
  from_port                    = 6379
  to_port                      = 6380
  referenced_security_group_id = aws_security_group.lambdas.id
}
```

In plain English: **"Cache, accept incoming TCP connections on ports 6379 and 6380, but only from resources assigned to the `lambdas` security group."**

| Terraform value | Meaning |
|---|---|
| `ingress_rule` | Incoming traffic |
| `security_group_id = ...cache.id` | Apply the rule to the cache security group |
| `ip_protocol = "tcp"` | Only TCP traffic |
| `from_port = 6379` | First allowed port |
| `to_port = 6380` | Last allowed port (inclusive) |
| `referenced_security_group_id = ...lambdas.id` | Only sources belonging to the `lambdas` group |

The key idea: **you don't need to specify Lambda IP addresses**, which can change. You refer to the Lambda security group instead.

## What happens when a request arrives?

### Allowed: Lambda asks the cache for a product

```text
    Lambda                               Cache
       |                                   |
       |---- TCP request on port 6379 ---->|
       |   (1) Lambda egress: ALLOW         |
       |   (2) Cache ingress: ALLOW         |
       |                                   |
       |<------------- Reply --------------|
       |       Automatically allowed       |
```

The cache has no outbound rule in your configuration. **That's okay for replies**, because AWS security groups are **stateful**: they automatically allow response traffic for an established, permitted connection.

### Blocked: Another server tries to connect

```text
  Other server                         Cache
  [different SG]                      [SG: cache]
       |                                  |
       |---- TCP request on 6379 ------X  |
                      BLOCKED!

  Reason: the cache accepts traffic only from
          members of the `lambdas` group.
```

## When do the resources get their security groups?

These Terraform resources **create the groups and their rules**. Later you must **attach** the right security group to each resource:

- Lambda functions → `aws_security_group.lambdas.id`
- ElastiCache → `aws_security_group.cache.id`

Without that attachment, creating a group alone doesn't put it around the resource.

## Remember these three things

1. **Egress = OUT.** The Lambda group lets requests leave.
2. **Ingress = IN.** The cache group accepts requests from the Lambda group on TCP 6379–6380.
3. **Stateful = replies are automatic.** The cache can answer permitted requests without a separate outbound rule.

**In one sentence:** Lambda is allowed to send → cache is allowed to receive from Lambda → cache sends its reply back.
