# Caching the catalog with ElastiCache for Valkey

What I learnt from the Skill Builder course *Scaling with Data Storage*, module 2 ("Caching and performance"), and how it applies to 06. The course is in Python; its code is in [`aws-skill-builder/…/06-scaling_with_data_storage`](../../../aws-skill-builder/training/aws_developer/06-scaling_with_data_storage/sample_code/02-caching_and_performance/). Here I keep the ideas, and the Go way of doing each. The network around the cache has its own notes: [the VPC](./06-2-vpc.md) and [security groups](./06-2-security-groups.md).

## The idea in one line

**Check the cache first; on a miss, read DynamoDB and keep a copy for a while; on every change, delete the copy.**

A product catalog is read far more often than it changes. A cache keeps copies of what's read in fast memory, so most reads never reach the database. The pattern is called **cache-aside** (or lazy loading): the code checks the cache itself, and only fills it after a miss.

**06:** one product reads in about **1.4 ms from the cache against 4 ms from DynamoDB**. DynamoDB is already fast for one item, so the bigger win is on heavier reads: a category list took 21 ms from DynamoDB, and the full list is a Scan that grows with the table.

## Cache-aside, step by step

1. **Look in the cache.** If a copy is there (a **hit**), answer with it. DynamoDB isn't asked.
2. **Not there (a miss):** ask DynamoDB.
3. **Save a copy** in the cache for next time, then answer.

A product that doesn't exist isn't saved: there's nothing to copy.

**06 in Go:** a **wrapper**. `CachedProductRepository` sits in front of the DynamoDB repository and has the same six methods, so the handlers use it without knowing a cache is there. The three reads follow the steps above (`readCopy`, then the real repository, then `keepCopy`); the three writes delete copies. Copies are stored as JSON text.

```
handler ──GetProduct──▶ CachedProductRepository ──1. look──▶ cache
                                   │
                                   └──2. on a miss──▶ DynamoDB, then 3. save a copy──▶ cache
```

The wrapper takes any `Store`: a type with a repository's six methods. It's the same list as the handlers' `api.ProductStore`, written again in `repository` because Go doesn't let two packages import each other.

## Keys: the name each copy is saved under

The cache works like a big map: every copy is saved under a name, its **key**.

| Course | 06 | What |
|---|---|---|
| `product:{id}` | `product:prod_001` | one product |
| `search:…` (anything a search can be) | `products:all` | the full list |
| | `products:category:Electronics` | one category's list |

**06:** each key is built in one place (`productKey`, `categoryKey`, `allProductsKey`), so reading, saving and deleting can't disagree on the name.

## TTL: how long a copy lives

Every copy gets a **TTL** (time to live). When it runs out, Valkey deletes the key by itself (`SET key value EX <seconds>`). It's a safety net: even a copy nobody deleted can only be stale for so long.

The course gives a different TTL to each kind of data:

| Data | Course TTL | Why |
|---|---|---|
| Product details | 1 hour | products change rarely |
| Search results | 30 minutes | freshness and speed balanced |
| Category lists | 2 hours | categories change rarely |
| Inventory counts | 5 minutes | stock changes often |
| User sessions | 24 hours | keep the user logged in |
| Popular products | 1 hour | trends move moderately |

**06:** two kinds only. **A product: 1 hour. A list: 30 minutes**, shorter because a list changes whenever any of its products does. 06 has no inventory, sessions or "popular" list.

## Invalidation: deleting copies after a change

After a write, the old copy is wrong. **Invalidation** deletes it, so the next read is a miss and fetches the new version.

- **Only after the real write succeeded.** If the write fails, nothing changed, so the copies stay right.
- **Delete, don't update.** The next read refills the cache with the real thing.

The course deletes the product's key, then **searches the cache for keys matching a pattern** (`scan_iter("search:*")`), because its search keys can be anything.

**06:** no searching. The list keys are known in advance: `products:all` plus one per category (`models.Categories()`).

| Write | Deletes |
|---|---|
| `POST` (new product) | every list |
| `PUT` (change) | the product's copy and every list: a `PUT` can move a product to another category |
| a new photo (`process_image`, `SetImage`) | the product's copy and every list |

Because every write goes through the wrapper, none of them can forget. That's also why `process_image` uses the cached store: without it, a new photo would stay invisible until the copy's hour ran out.

ElastiCache Serverless is a **cluster** split into parts, and one `DEL` with keys in different parts is refused. So `ValkeyCache.Delete` sends one `DEL` per key, all together in one trip (`DoMulti`).

## The cache must never break the API

The course: the cache must not become a **single point of failure**. It only holds copies; DynamoDB always has the real data. So a cache problem should cost speed, never the answer.

**06:**

- **Any cache error is a miss.** A failed read, a copy that can't be decoded, a failed save or delete: each logs a **WARN** and carries on with DynamoDB. A failed delete leaves old copies until their TTL runs out.
- **At startup too.** If the cache can't be reached when a Lambda starts, `NewStore` logs a WARN and runs without it.
- **Short time limits.** A healthy cache answers in about a millisecond. Without limits, a silent one could hold a request until Lambda's 10 seconds run out. So connecting gets 1 second, and each command 500 ms.
- **Switched on by one setting.** `CACHE_ENDPOINT` empty means DynamoDB only, so the code shipped and ran safely before the cache existed.

## Connect once, outside the handler

The course's tech talk traced a cache that made things **slower** to a connection opened on every request. Opening a connection (with TLS) costs far more than a GET.

**06:** `repository.NewStore` connects once, in `main`, when the Lambda starts. Every request after that reuses the connection, for as long as AWS keeps that Lambda warm. A Lambda's very first call is still slower (74–241 ms in my logs), because it opens its connections then.

## ElastiCache for Valkey

- **Valkey** is the open-source key-value store that speaks the Redis protocol. The course uses Python's `redis` client against it; **06 uses `valkey-go`**, Valkey's own Go client, where commands are built step by step: `client.B().Get().Key(k).Build()`.
- **The course creates a node-based cluster** (one `cache.t3.micro` node, via boto3). **06 uses ElastiCache Serverless**: no nodes to pick or size, AWS grows and shrinks it, and bills for what it stores (at least 100 MB) and what it does (ECPUs).
- **Encrypted connections only.** Serverless refuses plain connections, and a client without TLS doesn't fail, it **hangs**. `NewValkeyCache` has a TLS switch: on in AWS, off for the local Valkey in CI.
- **Usage limits** keep the bill safe: 06 allows at most 1 GB and 1,000 ECPUs a second. When full, the cache throws out the least recently used keys that have a TTL; above the ECPU limit, it slows requests down.
- **Inside a VPC only**, so the Lambdas moved in next to it ([the VPC note](./06-2-vpc.md)).
- valkey-go's client-side caching is switched off (`DisableCache: true`): 06 doesn't use it.

## Other ways the course mentions

| Course | What | 06 |
|---|---|---|
| **Write-through** | every write updates the cache at the same time as the database | not built: the course names it for carts and sessions, which 06 doesn't have |
| **Write-behind** | write the cache now, the database later | not built: the course names it for inventory counts |
| **DAX** | a cache made only for DynamoDB | not used: the course explains it and picks ElastiCache |
| **Memcached** | a simpler cache engine (port 11211): plain values only | not used: the course picks Valkey, which also has lists, hashes and sets |

## Testing it

**06**, the same three tiers as lesson 5:

- **Unit tests** with `MemoryCache`, an in-memory cache with the same three methods (`Get`, `Set` with a TTL, `Delete`), and a `brokenCache` that always fails. They check a second read is a hit, a missing product isn't saved, each write deletes the right copies, and a broken cache still answers.
- **Integration tests** against a real Valkey: a `valkey/valkey:8` service container in the GitHub Actions test job, next to DynamoDB Local. One test walks the whole story on both: a miss, a hit, a change through the wrapper, a fresh read.
- **A red-on-purpose check:** with the product's key left out of the invalidation, the integration test went red. The unit tests caught it first, so that push needed `continue-on-error` on the unit step to reach the integration one.

## Measuring it

The course reads Valkey's `INFO` command for its numbers, and judges them:

| Number | Course's targets |
|---|---|
| Hit rate (hits ÷ all lookups) | 90%+ excellent, 70%+ good, below that "review the strategy" |
| Memory used | above 80% risks evictions |
| Evicted keys | any means the cache is too small |

**06**, two views of the same thing:

- **My own log line per read** (`logRead`): `cache read`, the key, `hit` or `miss`, and the milliseconds to the answer. Searched with Logs Insights ([`logs-insights.md`](../logs-insights.md)).
- **ElastiCache's own CloudWatch metrics** (`AWS/ElastiCache`, picked by `clusterId` = the cache's name): `CacheHits`, `CacheMisses`, `CacheHitRate`, `SuccessfulReadRequestLatency` (in microseconds), `CurrItems`, `Evictions`.

Both counted **7 hits and 15 misses** over two test runs: a 32% hit rate. That's low, and expected: the end-to-end tests mostly create and change products, which deletes copies, and new products always miss first. A real shop reads far more than it writes.

**A hit rate needs steady traffic to mean anything.** The CloudWatch graph showed almost 0%, because each point averaged an hour of mostly quiet minutes. Counts (`CacheHits`, `CacheMisses` as a Sum) were easier to read.
