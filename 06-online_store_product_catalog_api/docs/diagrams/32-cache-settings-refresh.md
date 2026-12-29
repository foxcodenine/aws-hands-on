# Cache settings refresh

If I switch caching off in Parameter Store, **when will my Lambda notice?** Each Lambda environment checks on its first product read, then on the first read at least five minutes after its last attempt. There’s no background timer.

## What happens on a product read?

This example follows `get_product` with Valkey connected and `CONFIG_PATH` set. The repository calls `Refresher.Current(ctx, now)` to find out whether to use Valkey and how long to cache a product.

I start at the orange box and follow the **Yes** or **No** arrows. Blue shows the refresh decisions and the Parameter Store call. Purple shows what Lambda remembers between requests. Even if the call fails (red), the repository still gets settings (green).

```mermaid
---
config:
  theme: base
  themeVariables:
    fontSize: 16px
    lineColor: "#475569"
    edgeLabelBackground: "#ffffff"
    primaryTextColor: "#172033"
  flowchart:
    nodeSpacing: 30
    rankSpacing: 36
    curve: linear
---
flowchart LR
    read["Product read<br/>Call Current()"] --> due{"First read or<br/>at least 5 min<br/>since the last<br/>attempt?"}
    due -->|"No"| reuse["Reuse settings<br/>from memory"]
    due -->|"Yes"| attempt["Record the<br/>attempt time"]
    attempt --> load["Parameter Store<br/>Read both<br/>settings in<br/>up to 1 second"]
    load --> success{"Did the AWS<br/>call succeed?"}
    success -->|"Yes"| save["Save settings<br/>in memory"]
    success -->|"No"| keep["Log a warning<br/>Keep the last<br/>settings or<br/>the defaults"]
    reuse --> result["Return the<br/>settings"]
    save --> result
    keep --> result

    classDef request fill:#fff1df,stroke:#b56516,color:#1f2937
    classDef check fill:#e8f1fc,stroke:#416791,color:#1f2937
    classDef memory fill:#f2ecfa,stroke:#76509d,color:#1f2937
    classDef ready fill:#e8f4ea,stroke:#397746,color:#1f2937
    classDef warning fill:#fff1f2,stroke:#b45360,color:#1f2937
    class read request
    class due,load,success check
    class attempt,reuse,save memory
    class result ready
    class keep warning
```

The repository uses the returned **cache switch** to decide where to look for the product. When enabled, it checks Valkey first and falls back to DynamoDB on a miss or cache error. When disabled, it goes straight to DynamoDB.

## Example · I switch caching off at 10:02

I follow one Lambda environment. Each product read below asks for the current settings. Only three of those reads contact Parameter Store.

| Time | What happens | Where I look for the product | Refresh attempts so far |
| --- | --- | --- | --- |
| 10:00 | First read. Parameter Store returns `true`. | Valkey first | 1 |
| 10:02 | I change the setting to `false` in AWS. No product request arrives. | No lookup | 1 |
| 10:04 | The Lambda still remembers `true`. | Valkey first | 1 |
| 10:06 | Refresh is due, but the AWS call fails. I keep `true`. | Valkey first | 2 |
| 10:10 | Only four minutes have passed since the failed attempt. | Valkey first | 2 |
| 10:11 | The next refresh succeeds and returns `false`. | DynamoDB directly | 3 |

**Why wait until 10:11?** I record the attempt time before calling AWS. Even a failed refresh starts a new five-minute wait. This avoids calling Parameter Store on every request during an outage.

## What lives where?

| Location | What I keep there | How long it lasts |
| --- | --- | --- |
| Parameter Store | The cache switch and product lifetime I configure in AWS | Until I change or remove them |
| Lambda memory | A copy of both settings and the last attempt time | Each environment checks again on the first read due for a refresh |
| Valkey | Cached products and lists | One hour by default for a product, 30 minutes for a list. A write can remove stale copies sooner. |

The five-minute wait controls **when I check the settings**. The product lifetime, also called TTL (time to live), controls **how long a product copy can stay in Valkey**. Each Lambda environment has its own refresh times, so two environments can notice a change at different times.

## How I load the two settings

[Terraform](../../terraform/parameters.tf) creates two string parameters. [lambda.tf](../../terraform/lambda.tf) supplies the common prefix through `CONFIG_PATH`. For dev, the prefix is `/hands-on/06/dev`.

| Parameter | Initial value | Go field |
| --- | --- | --- |
| `/hands-on/06/dev/cache/enabled` | `true` | `CacheEnabled` |
| `/hands-on/06/dev/cache/product-ttl-seconds` | `3600` seconds | `ProductTTL` |

At startup, [`NewStore`](../../golang/internal/repository/new_store.go) prepares the client and refresher with default settings. If Valkey is unavailable, the repository uses DynamoDB directly. If Valkey connects but `CONFIG_PATH` is empty, the repository uses fixed defaults and skips Parameter Store.

On a refresh, [`Load`](../../golang/internal/settings/parameter_store.go) requests both values in one `ssm:GetParameters` call through the private SSM interface endpoint. The call has one second or the remaining request time, whichever is shorter.

- **AWS call fails** — I keep the last settings in memory. Before the first successful load, those are the defaults.
- **AWS call succeeds but a value is missing or invalid** — I use the default for that field and keep the other valid value. For example, `false` and `abc` give me caching off and a one-hour product lifetime.
- **The lifetime is a number outside the allowed range** — I limit it to the nearest boundary. For example, 30 seconds becomes 60 seconds and 90,000 becomes 86,400 seconds (one day).

## How can I tell whether caching is off?

I can change `cache/enabled` in Parameter Store without redeploying. Once a Lambda environment picks up `false`, its product reads go straight to DynamoDB and the `cache read` log entries stop. Once it picks up `true` again, I can see cache hits and misses in the logs.

Terraform creates both parameters with `ignore_changes = [value]`. This lets me change their values in AWS without Terraform resetting them on the next apply.

## Where I can follow the code

- [Refresh timing](../../golang/internal/settings/refresh.go) · [Defaults](../../golang/internal/settings/settings.go) · [Cached repository](../../golang/internal/repository/cached_product_repo.go)
- [Diagram 04 · Endpoint access](./04-security-groups.md) · [Diagram 05 · IAM permissions](./05-lambda-roles-and-policies.md) · [Diagram 16 · Lambda startup and reuse](./16-lambda-startup-and-reuse.md)
- [Runtime settings](../refreshers/07-runtime-settings.md) · [Settings package](../../golang/internal/settings/README.md) · [Diagram index](./diagrams.md)
