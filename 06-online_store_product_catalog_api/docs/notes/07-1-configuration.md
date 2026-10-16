# Settings in Parameter Store

## How the settings reach the cache

```text
AWS Parameter Store            the real values, as text
  /aws-hands-on/06/dev/cache/enabled             "true"
  /aws-hands-on/06/dev/cache/product-ttl-seconds "3600"
          │
          │  asked at most every 5 minutes
          ▼
CachedSettings (one per Lambda copy, made when the Lambda starts)
  current: Settings{CacheOn: true, ProductTTL: 1 hour}   ← the copy, as Go values
  lastReadAttempt: 10:05                              ← when it last tried to read settings
          │
          │  r.settings.Get(ctx, time.Now())
          ▼
the cache wrapper uses current.CacheOn (cache on or off)
and current.ProductTTL (how long to keep a product)
```

So:

- **Parameter Store** holds the real values. I change them there.
- **The settings package** is the code: how to ask, how to turn the text into Go values, and how long to remember them. It reads the values someone may change while the API is running. Unlike environment variables, they change without a deploy.
- **CachedSettings** holds the copy while the Lambda is running.
