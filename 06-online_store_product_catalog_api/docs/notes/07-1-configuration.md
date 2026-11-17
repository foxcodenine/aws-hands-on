# Settings in Parameter Store

**Updated 2026-11-17:** I deployed the parameters, permissions and private SSM endpoint, then verified changing the cache setting without redeploying. Module 1's runtime check is complete. I confirmed a destroy on 2026-11-08, then recreated the stack for module 2's timeout trial. The README wrap-up is now complete, closing module 1's step 6 in [the plan](../plan.md). Cleanup of the current stack remains explicitly deferred.

## What I built

Parameter Store holds two text values. My Go code converts them into a cache on/off switch and a product cache lifetime. These are configuration values, separate from the product data stored in Valkey. Both are ordinary `String` parameters because they are not secrets.

| Parameter | Example text | Go value |
|---|---|---|
| `/hands-on/06/dev/cache/enabled` | `"true"` | `CacheEnabled: true` |
| `/hands-on/06/dev/cache/product-ttl-seconds` | `"3600"` | `ProductTTL: time.Hour` |

I keep resource names and addresses in Lambda environment variables: `PRODUCTS_TABLE`, `PRODUCT_IMAGES_BUCKET` and `CACHE_ENDPOINT`. `CONFIG_PATH` tells the Go code where to find settings in Parameter Store. The parameter values can change while the same Lambda code keeps running.

## Why I did not use Lambda layers

The course shares code and libraries through Lambda layers. My Go build compiles shared packages such as `api`, `repository` and `logging`, along with their Go dependencies, into each Lambda's `bootstrap` executable. I do not need a separate layer for that code. [AWS's Go guidance](https://docs.aws.amazon.com/lambda/latest/dg/golang-layers.html) recommends including these dependencies in the executable rather than managing them through layers.

This does not mean Go can never use layers: external tools or Lambda extensions may still need one. For these settings, I use the Go SDK directly instead of the Parameters and Secrets extension, so I can test the same loading code locally without running Lambda.

## Settings behavior

- I load both parameters in one AWS request.
- I reuse settings for five minutes between load attempts, including failed attempts. The next product read after that interval triggers a refresh; there is no background timer.
- I limit each refresh load to one second, or the caller's earlier deadline. A failure logs `settings refresh failed` and keeps the previous settings, or defaults if no load has succeeded.
- I use defaults for missing or invalid values: cache enabled and product TTL of one hour. Numeric TTLs outside one minute to 24 hours use the nearest limit.

Each Lambda environment remembers its own settings and picks up changes on its own refresh schedule. This remembered configuration is different from the product copies shared in Valkey.

## How the Go code fits together

The replacement [settings package](../../golang/internal/settings/README.md) separates the values, AWS read and reuse:

- `Defaults()` supplies the default values.
- `NewClient(ctx)` prepares the AWS client.
- `Load(ctx, client, path)` reads both parameters once, with defaults and TTL limits.
- `NewRefresher(client, path)` prepares the remembered settings; `Current(ctx, now)` returns them or tries a load when five minutes have passed.
- A plain `Settings` value also provides `Current(ctx, now)`, returning its values. The repository accepts either form through its `CacheSettings` interface.

I pass `time.Now()` during normal use and later times in tests, so checking a refresh after six minutes does not require waiting. Separate timeout tests check that the SDK receives the one-second limit and respects an earlier caller deadline. All settings tests use HTTP replies without contacting AWS.

The repository checks the supplied settings on every read. With caching off, it skips cache reads and saves. With caching on, product copies use `ProductTTL`; lists keep thirty minutes. Changing the TTL affects newly saved copies, not copies already in Valkey.

Successful writes still try to delete outdated copies while caching is off. If deletion fails, old copies can remain until their TTL expires; the product write itself is not rolled back.

The seven entrypoints that use a repository read `CONFIG_PATH` and pass it to `NewStore`. When Valkey is connected, an empty path supplies `settings.Defaults()`; a set path prepares a client and refresher. The first product read loads settings, rather than startup. The write handlers only write and invalidate copies, so they do not fetch parameters.

Terraform sets the path and grants the reader roles access to the two parameters. The first apply rejected the reserved parameter prefix. After the name correction, I confirmed applying without errors.

## Reaching Parameter Store from the private subnets

Permission and a network connection are both needed. The SSM interface endpoint provides private addresses in both subnets. Its security group accepts HTTPS on port 443 from the Lambda group. Private DNS makes the normal SSM hostname resolve to those private addresses. The VPC has DNS hostnames enabled; DNS resolution already defaults to enabled. See [AWS's interface endpoint prerequisites](https://docs.aws.amazon.com/vpc/latest/privatelink/create-interface-endpoint.html#vpce-interface-prerequisites).

The endpoint, its security group and its ingress rule are defined in [vpc.tf](../../terraform/vpc.tf). This lets my Lambdas reach Parameter Store without adding a NAT gateway. IAM separately allows `ssm:GetParameters` on just these two parameters for the read, upload and download roles; writers do not fetch settings.

## Why Terraform keeps my edited values

In [parameters.tf](../../terraform/parameters.tf), Terraform creates the parameters with initial values and sets `ignore_changes = [value]`. That lets me change a value through the CLI without Terraform resetting it on the next apply.

While caching was off, my plan proposed no SSM parameter changes. It did show unrelated Lambda ZIP and API deployment changes, whose cause is not yet established. I did not need to apply those changes to test the setting.

## What I verified

On 2026-11-06 I completed the runtime check in [lesson 7's plan](../plan.md):

1. With caching enabled, repeated reads produced cache hits.
2. After setting `/hands-on/06/dev/cache/enabled` to `false` and allowing settings to refresh, cache-read log lines stopped. Product reads bypassed Valkey.
3. Terraform preserved the edited parameter value.
4. I restored `true` through the CLI. It returned version 8, and `get-parameter` confirmed the saved value. Cache hits returned around 1.6–1.8 ms.
5. The settings-refresh warning query returned no rows for `get_product` in the selected hour.
6. I confirmed HTTP 200 and product JSON with caching both off and on.

The queries and their line-by-line explanations are in [logs-insights.md](../logs-insights.md). Cache-read timings are not the full HTTP response time. No warning matches means none were found in that log group and time range, not that every Lambda was tested.

This live check covered the cache switch. It was not a new integration/e2e suite run or a live TTL-expiry test.

## Parameter naming issue

Parameter Store rejected the `aws-hands-on` prefix because names beginning with `aws` or `ssm` are reserved, regardless of case. I now use `/hands-on/06/${var.stage}`. The Lambda path and IAM parameter ARNs follow that Terraform local, so the Go loading code needs no change. See the [AWS naming constraints](https://docs.aws.amazon.com/systems-manager/latest/APIReference/API_PutParameter.html#systemsmanager-PutParameter-request-Name).
