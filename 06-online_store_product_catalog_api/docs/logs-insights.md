# CloudWatch Logs Insights: searching 06's logs

How I search the Lambdas' logs, and the queries I keep. It's a living file: every query I run on 06 ends up here (see [Keeping this file up to date](#keeping-this-file-up-to-date)).

## What it is

**CloudWatch Logs Insights** is the search page for CloudWatch logs (CloudWatch → Logs Insights). Its language is the **Logs Insights query language**, "Logs Insights QL" in the language switch above the editor. It only exists in AWS CloudWatch, but the pipe style is the same idea as Splunk's SPL, Azure's KQL and shell pipes, so the habit carries over. The same switch also offers **OpenSearch SQL** and **OpenSearch PPL**; I use Logs Insights QL, the one AWS's docs and examples use.

When I look for help: "CloudWatch Logs Insights query syntax".

## How a query is built

A query is a **pipeline**: each `|` step takes the log lines coming out of the step before and does one thing to them, top to bottom.

```
SOURCE "/aws/lambda/aws-hands-on-06-dev-get_product" START=-3600s END=0s   ← which logs, which time
| fields @timestamp, msg, err                                              ← which columns
| filter level = "WARN"                                                    ← keep only some lines
| sort @timestamp desc                                                     ← newest first
| limit 50                                                                 ← at most 50 rows
```

- **Which logs and when:** I pick the log groups and the time range at the top of the page. The new editor writes them as `SOURCE …` lines (one per log group, folded under a `>` on line 1). I keep those and write my query below them.
- **Starting with `|`:** under `SOURCE` lines, every step starts with `|`, including the first. In the classic editor (log groups only in the drop-down), the first line has no `|`. All the queries in this file start with `|`.
- **06's log groups** are `/aws/lambda/aws-hands-on-06-dev-<lambda>`, one per Lambda. To search them all, I select all 8.

The same query in SQL, to see the match:

```sql
SELECT timestamp, msg, err FROM lambda_logs
WHERE  level = 'WARN'
ORDER  BY timestamp DESC
LIMIT  50;
```

## The commands I use

| Command | Does | SQL |
|---|---|---|
| `fields a, b` | which columns to show | `SELECT` |
| `filter …` | keep only the lines that match | `WHERE` |
| `stats count(*) by a` | count, average… per group | `GROUP BY` |
| `sort a desc` | order the rows | `ORDER BY` |
| `limit 50` | at most 50 rows | `LIMIT` |

Without `limit`, the page shows up to 1,000 rows. `limit` can go up to 10,000.

## Writing a filter

| Write | Means |
|---|---|
| `level = "WARN"` / `level != "INFO"` | equal / not equal |
| `ms > 10` | bigger than (also `<`, `>=`, `<=`) |
| `msg like /cache/` | contains "cache": a regular expression between slashes |
| `msg like /(?i)cache/` | the same, ignoring upper and lower case |
| `level in ["WARN", "ERROR"]` | one of these |
| `ispresent(request_id)` | the line has this field |
| `a and b`, `a or b`, `not a` | combine conditions |

Two `filter` lines one after the other mean "and"; I use that to keep each line short.

## stats: counting and averaging

| Function | Gives |
|---|---|
| `count(*)` | how many lines |
| `avg(ms)`, `min(ms)`, `max(ms)`, `sum(ms)` | over a number field |
| `pct(ms, 95)` | the 95th percentile: 95% of values are below it |
| `by result` | one row per value of `result` |
| `by bin(5m)` | one row per 5 minutes, which can be shown as a graph (the *Visualization* tab) |

`as` names a column: `stats avg(ms) as avg_ms by result`.

## Where the fields come from

**Fields starting with `@` are added by CloudWatch** to every line:

| Field | What |
|---|---|
| `@timestamp` | when |
| `@log` | which log group, so which Lambda (`<account>:/aws/lambda/<name>`) |
| `@message` | the whole raw line, for searching text that isn't in a field |

**Lambda adds a `REPORT` line after every call**, with these fields: `@type` (`"REPORT"`), `@duration` (ms), `@billedDuration`, `@memorySize`, `@maxMemoryUsed`, and `@initDuration` (only on a cold start).

**The rest come from 06's own logs.** `logging.Setup()` makes slog write JSON, and Logs Insights turns each JSON key into a field by itself:

| Field | On which lines |
|---|---|
| `level` | every line: `INFO`, `WARN` or `ERROR` |
| `msg` | every line: the message, e.g. `cache read`, `get_product failed` |
| `request_id` | everything a request logs (lesson 5), the same id the error answer shows |
| `op`, `id` | ERROR lines and 503 WARNs: which operation, which product |
| `err` | every failure: the error text |
| `status`, `code` | WARNs for 4xx answers, e.g. `404`, `not_found` |
| `problems` | the validation WARN: what was wrong with the input |
| `key` | cache lines (the cache key) and photo lines (the S3 key) |
| `result`, `ms` | `cache read`: `hit` or `miss`, and milliseconds to the answer while caching is enabled (11a; settings check in lesson 7, step 3a) |
| `keys` | `cache delete failed`: the keys that couldn't be deleted |
| `endpoint` | `cache unreachable at startup`: the cache address it tried |
| `path` | `settings refresh failed`: the shared Parameter Store path (lesson 7, module 1, step 2; requires `CONFIG_PATH` and AWS setup) |
| `size` | `photo saved`: the photo's size in bytes |

When caching is off, reads go straight to DynamoDB and do not emit `cache read`. The hit/miss queries below count reads that used the cache path.

## Queries I've used

Each one has been run on 06, with what it's for and when I first used it.

**Find one request by its `request_id`** (lesson 5). A client got an error, and the answer's `request_id` finds every line that request logged:

```
| fields @timestamp, @log, level, msg, err
| filter request_id = "<paste the request_id>"
| sort @timestamp asc
```

**Any cache trouble?** (10c, all 8 log groups). Expect no rows: green end-to-end tests aren't proof on their own, since a cache that fails only logs a WARN and falls back to DynamoDB. `msg like /cache/` leaves out the expected WARNs (404s, validation):

```
| fields @timestamp, @log, msg, err
| filter level = "WARN"
| filter msg like /cache/
| sort @timestamp desc
| limit 50
```

**Every cache read, in order** (11a, all 8 log groups). Shows a miss, then hits, and a miss again after a write deletes the copy:

Reused for lesson 7, module 1, step 5 on 2026-11-05 in the `get_product` group. The baseline screenshot shows two misses and six hits across `prod_001` and `prod_002`; hits took about 1.3–1.4 ms. After switching caching off and deleting older logs, the next screenshot shows three scanned records and no matches, as expected for disabled cache reads. Restoring true and confirming hits return remains pending. Deleting CloudWatch logs removes log history, not cached products in Valkey.

```
| fields @timestamp, @log, key, result, ms
| filter msg = "cache read"
| sort @timestamp asc
| limit 100
```

## Queries to try

Not run yet. When I use one, I check it works and move it up into "Queries I've used".

**Settings that could not refresh** (lesson 7, module 1, step 2; available after AWS setup and deployment with `CONFIG_PATH`). The code keeps the previous values, or defaults if no read has succeeded, and waits five minutes before another attempt:

```
| fields @timestamp, @log, path, err
| filter level = "WARN" and msg = "settings refresh failed"
| sort @timestamp desc
| limit 50
```

**Hits and misses, with the average time** (11a):

```
| filter msg = "cache read"
| stats count(*) as reads, avg(ms) as avg_ms by result
```

**The cache's hit rate per 5 minutes**, from my own lines (`strcontains` gives 1 when `result` contains "hit", else 0):

```
| filter msg = "cache read"
| stats count(*) as reads, sum(strcontains(result, "hit")) as hits by bin(5m)
```

**The most-read cache keys:**

```
| filter msg = "cache read"
| stats count(*) as reads by key
| sort reads desc
| limit 10
```

**Every error, newest first:**

```
| fields @timestamp, @log, msg, op, id, err, request_id
| filter level = "ERROR"
| sort @timestamp desc
| limit 50
```

**Errors per Lambda:**

```
| filter level = "ERROR"
| stats count(*) as errors by @log
```

**The 4xx answers, by status and code:**

```
| filter level = "WARN" and ispresent(status)
| stats count(*) as answers by status, code
```

**Everything about one product** (any line with its id):

```
| fields @timestamp, @log, level, msg
| filter id = "prod_001" or key like /prod_001/
| sort @timestamp asc
```

**How long each Lambda takes** (from Lambda's REPORT lines):

```
| filter @type = "REPORT"
| stats count(*) as calls, avg(@duration) as avg_ms, max(@duration) as max_ms by @log
```

**Cold starts per Lambda:**

```
| filter @type = "REPORT" and ispresent(@initDuration)
| stats count(*) as cold_starts, avg(@initDuration) as avg_init_ms by @log
```

**Search the raw text**, for something that isn't in a field:

```
| fields @timestamp, @log, @message
| filter @message like /timeout/
| sort @timestamp desc
| limit 50
```

## What it costs

Logs Insights charges for the data each query **scans**: about half a US cent per GB in most regions. 06's logs are tiny, so a query costs a fraction of a cent. A shorter time range and fewer log groups scan less.

## Keeping this file up to date

- **Every Logs Insights query I run on 06 goes in here.** A new one goes under "Queries I've used", with what it's for and the step it came from.
- **When one from "Queries to try" works**, it moves up. If it needed fixing, the fixed version goes in.
- **When the logs change** (a new field, a renamed message), the fields table and any query using it get updated in the same step.
