# Settings in Parameter Store

**Rebuild pending, 2026-10-30.** I saved the old implementation in checkpoint commit `6fa708c`, then removed the settings package and its app wiring to start again in smaller steps.

## What the rebuild is for

Parameter Store will hold two text values. The Go code will convert them into a cache on/off switch and a product cache lifetime. These are configuration values, separate from the product data stored in Valkey.

| Parameter | Example text | Go value |
|---|---|---|
| `/aws-hands-on/06/dev/cache/enabled` | `"true"` | `CacheOn: true` |
| `/aws-hands-on/06/dev/cache/product-ttl-seconds` | `"3600"` | `ProductTTL: time.Hour` |

## Intended behavior

- Load both parameters in one AWS request.
- Reuse settings for five minutes between load attempts, including failed attempts. Refresh during a product read, without a background timer.
- Limit each load to one second. Keep the previous settings on failure, or defaults if no load has succeeded.
- Use defaults for missing or invalid values: cache enabled and product TTL of one hour. Numeric TTLs outside one minute to 24 hours use the nearest limit.

The planned Parameter Store setup lets me change cache settings without deploying Lambda again. Each Lambda environment picks up changes on its own refresh schedule.

## Current progress

The app currently uses lesson 6's fixed cache lifetimes: one hour for products and thirty minutes for lists. It has no settings package or Parameter Store calls.

The next step is the settings values and defaults, followed by one-time loading, validation and refreshing. Types, function names and wiring will be agreed during the rebuild. AWS parameters, permissions, the private SSM endpoint and deployment checks also remain pending in [lesson 7's plan](../plan.md).
