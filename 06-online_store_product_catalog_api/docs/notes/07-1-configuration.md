# Settings in Parameter Store

**Updated 2026-11-05:** local code/build checks are complete. Apply failed because Parameter Store reserves names beginning with `aws` or `ssm`. The prefix is corrected to `/hands-on/06/<stage>`. The new plan, successful deployment and runtime checks remain pending.

## What the rebuild is for

Parameter Store will hold two text values. The Go code will convert them into a cache on/off switch and a product cache lifetime. These are configuration values, separate from the product data stored in Valkey.

| Parameter | Example text | Go value |
|---|---|---|
| `/hands-on/06/dev/cache/enabled` | `"true"` | `CacheEnabled: true` |
| `/hands-on/06/dev/cache/product-ttl-seconds` | `"3600"` | `ProductTTL: time.Hour` |

## Settings behavior

- Load both parameters in one AWS request.
- Reuse settings for five minutes between load attempts, including failed attempts. Refresh during a product read, without a background timer.
- Limit each load to one second. Keep the previous settings on failure, or defaults if no load has succeeded.
- Use defaults for missing or invalid values: cache enabled and product TTL of one hour. Numeric TTLs outside one minute to 24 hours use the nearest limit.

The planned Parameter Store setup lets me change cache settings without deploying Lambda again. Each Lambda environment picks up changes on its own refresh schedule.

## Current progress

The replacement [settings package](../../golang/internal/settings/README.md) separates the values, AWS read and reuse:

- `Defaults()` supplies the default values.
- `NewClient(ctx)` prepares the AWS client.
- `Load(ctx, client, path)` reads both parameters once, with defaults and TTL limits.
- `NewRefresher(client, path)` prepares the remembered settings; `Current(ctx, now)` returns them or tries a load when five minutes have passed.
- A plain `Settings` value also provides `Current(ctx, now)`, returning its values. The repository accepts either form through its `CacheSettings` interface.

I pass `time.Now()` during normal use and later times in tests, so checking a refresh after six minutes does not require waiting. Separate timeout tests check that the SDK receives the one-second limit and respects an earlier caller deadline. All settings tests use HTTP replies without contacting AWS.

The repository now checks the supplied settings on every read. With caching off, it skips cache reads and saves. With caching on, product copies use `ProductTTL`; lists keep thirty minutes. Writes still delete old copies while caching is off, so enabling caching again cannot bring those copies back.

The seven entrypoints that use a repository read `CONFIG_PATH` and pass it to `NewStore`. When Valkey is connected, an empty path supplies `settings.Defaults()`; a set path prepares a client and refresher. The first product read loads settings, rather than startup. The write handlers only write and invalidate copies, so they do not fetch parameters.

Terraform sets the path and grants the reader roles access to the two parameters. I reported passing tests, then supplied an apply error for the parameter names. A plan summary of 92 additions did not establish that creation succeeded.

## Reaching Parameter Store from the private subnets

Permission and a network connection are both needed. The SSM interface endpoint provides private addresses in both subnets. Its security group accepts HTTPS on port 443 from the Lambda group. Private DNS makes the normal SSM hostname resolve to those private addresses. The VPC has DNS hostnames enabled; DNS resolution already defaults to enabled. See [AWS's interface endpoint prerequisites](https://docs.aws.amazon.com/vpc/latest/privatelink/create-interface-endpoint.html#vpce-interface-prerequisites).

The endpoint, its security group and its ingress rule are defined in `terraform/vpc.tf`. I still need to validate and plan this change before deployment, then check runtime setting changes in [lesson 7's plan](../plan.md). Formatting has passed; the assistant has not run my Terraform checks or inspected AWS.

## Parameter naming issue

Parameter Store rejected the `aws-hands-on` prefix because names beginning with `aws` or `ssm` are reserved, regardless of case. I now use `/hands-on/06/${var.stage}`. The Lambda path and IAM parameter ARNs follow that Terraform local, so the Go loading code needs no change. See the [AWS naming constraints](https://docs.aws.amazon.com/systems-manager/latest/APIReference/API_PutParameter.html#systemsmanager-PutParameter-request-Name).
