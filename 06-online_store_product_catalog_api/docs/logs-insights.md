# CloudWatch Logs Insights: searching 06's logs

How I search 06's logs and keep the queries I use. Every query I run on 06 ends up here. [Keeping this file up to date](#keeping-this-file-up-to-date)

## What it is

**CloudWatch Logs Insights** is the search page for CloudWatch logs (CloudWatch → Logs Insights). Its language is the **Logs Insights query language**, "Logs Insights QL" in the language switch above the editor. It only exists in AWS CloudWatch, but the pipe style is the same idea as Splunk's SPL, Azure's KQL and shell pipes, so the habit carries over. The same switch also offers **OpenSearch SQL** and **OpenSearch PPL**; I use Logs Insights QL, the one AWS's docs and examples use.

When I look for help: "CloudWatch Logs Insights query syntax".

## How a query is built

A query is a **pipeline**: each `|` step takes the log lines coming out of the step before and does one thing to them, top to bottom.

```
SOURCE logGroups(namePrefix: ["/aws/lambda/aws-hands-on-06-dev-get_product"], class: "STANDARD") START=-1h END=0s
| fields @timestamp, msg, err
| filter level = "WARN"
| sort @timestamp desc
| limit 50
```

- **Which logs and when:** I pick the log groups and the time range at the top of the page. The new editor writes them as `SOURCE …` lines (one per log group, folded under a `>` on line 1). I keep those and write my query below them.
- **Starting with `|`:** under a `SOURCE` line, each following command starts with `|`, meaning "then do this". If my editor selects the logs separately, I leave out `SOURCE` and start with `fields`, without a leading `|`. Some examples below contain only the commands to place after the editor's `SOURCE` line.
- **06's log groups** are `/aws/lambda/aws-hands-on-06-dev-<lambda>`, one per Lambda. To search them all, I select all 8.

The long `SOURCE` line means:

- `namePrefix: ["/aws/lambda/aws-hands-on-06-dev-get_product"]` — search log groups whose names start with this text. Here, that selects my `get_product` Lambda's logs.
- `class: "STANDARD"` — search Standard-class log groups. This is a log-storage class, not a severity such as INFO or WARN.
- `START=-1h` — start one hour ago.
- `END=0s` — end now. Together, these select the last hour each time I run the query.

Changing `START=-1h` to `START=-15m` searches only the last 15 minutes. I keep the time range wide enough to include the requests I am checking.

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

I use an explicit `limit` to keep the result list manageable. `limit 50` returns at most 50 matching rows; it does not mean "search only 50 log lines". The selected log groups and time range determine what I search. See the [AWS command reference](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax.html).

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
| `@log` | which log group produced the entry, such as `<account>:/aws/lambda/<name>` |
| `@message` | the whole raw line, for searching text that isn't in a field |

**Lambda adds a `REPORT` line after every call**, with these fields: `@type` (`"REPORT"`), `@duration` (ms), `@billedDuration`, `@memorySize`, `@maxMemoryUsed`, and `@initDuration` (only on a cold start).

**The rest come from 06's own logs.** `logging.Setup()` makes slog write JSON, and Logs Insights turns each JSON key into a field by itself:

| Field | On which lines |
|---|---|
| `level` | every line: `INFO`, `WARN` or `ERROR` |
| `msg` | every line: the message, e.g. `cache read`, `get_product failed` |
| `request_id` | everything a request logs (lesson 5), the same id the error answer shows |
| `op`, `id` | ERROR lines, 503 WARNs and `product view send failed`: which operation, which product |
| `err` | every failure: the error text |
| `message_id` | `image queue message failed`: the SQS message that could not be decoded or processed (lesson 8, module 1, step 3); it is also returned in the batch failure list |
| `status`, `code` | WARNs for 4xx answers, e.g. `404`, `not_found` |
| `problems` | the validation WARN: what was wrong with the input |
| `key` | cache lines (the cache key) and photo lines (the S3 key) |
| `result`, `ms` | `cache read`: `hit` or `miss`, and milliseconds to the answer while caching is enabled (11a; settings check in lesson 7, step 3a) |
| `keys` | `cache delete failed`: the keys that couldn't be deleted |
| `endpoint` | `cache unreachable at startup`: the cache address it tried |
| `path` | `settings refresh failed`: the shared Parameter Store path (lesson 7, module 1, step 2; requires `CONFIG_PATH` and AWS setup) |
| `size` | `photo saved`: the photo's size in bytes |

When caching is off, reads go straight to DynamoDB and do not emit `cache read`. The hit/miss queries below count reads that used the cache path.

### Catalog event log group (lesson 8, module 2)

`/aws/events/aws-hands-on-06-dev-catalog` holds full EventBridge events. The Pipe sends the DynamoDB change record as the event's `detail`; the bus adds the event envelope. I confirmed this structure with a live product-update event in step 3d on 2026-11-17. See [EventBridge bus target behavior](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-pipes-event-target.html).

| Field | Meaning in a catalog event |
|---|---|
| `source` | `catalog.products`, the label set by the Pipe |
| `detail-type` | `Product Changed`, also set by the Pipe |
| `id` | The EventBridge event ID; the product ID is nested below |
| `detail.eventID` | The DynamoDB stream record's ID |
| `detail.eventName` | The table change: `INSERT`, `MODIFY` or `REMOVE` |
| `detail.dynamodb.Keys.id.S` | The product ID, in DynamoDB's string-attribute format |
| `detail.dynamodb.NewImage` | The product after a create or update, with DynamoDB attribute types |
| `detail.dynamodb.OldImage` | The product before an update or deletion, with DynamoDB attribute types |

I matched the event at `2026-11-17T08:52:01Z` using `detail.dynamodb.Keys.id.S = prod_001`. It has `source = catalog.products`, `detail-type = Product Changed` and `detail.eventName = MODIFY`. The old price is 199.99 with version 1; the new price is 189.99 with version 2, matching my successful `PUT`. The numeric attributes appear as strings under DynamoDB's `N` key. I inspected the supplied log event without running a Logs Insights query. The Lambda queries below search the Lambda fields described above; no catalog-event query has been run yet.

### Recommendations request logs (lesson 10, step 5b)

The Go server prints one `request completed` JSON line to standard output after each request. When I deploy the service, ECS will send these logs to `/ecs/aws-hands-on-06-dev-recommendations`.

| Field | What I use it for |
|---|---|
| `method` | The HTTP method, such as `GET`. |
| `path` | The URL path, such as `/health` or `/recommendations/prod_001`. |
| `status` | The HTTP status sent to the client, such as `200` or `404`. |
| `duration_ms` | The elapsed time in whole milliseconds while the router handled the request. |
| `request_id` | The load balancer's trace header or a generated UUID. It matches `error.request_id` in a recommendations error response. |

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

Reused for lesson 7, module 1, step 5 on 2026-11-05 in the `get_product` group. The baseline screenshot shows two misses and six hits across `prod_001` and `prod_002`; hits took about 1.3–1.4 ms. After switching caching off and deleting older logs, the next screenshot shows three scanned records and no matches, as expected for disabled cache reads. Deleting CloudWatch logs removes log history, not cached products in Valkey.

```
| fields @timestamp, @log, key, result, ms
| filter msg = "cache read"
| sort @timestamp asc
| limit 100
```

On 2026-11-06 I restored the parameter to `true` through the CLI (version 8) and ran this version for `get_product`, with the newest entries first:

```
SOURCE logGroups(namePrefix: ["/aws/lambda/aws-hands-on-06-dev-get_product"], class: "STANDARD") START=-1h END=0s
| fields @timestamp, key, result, ms
| filter msg = "cache read"
| sort @timestamp desc
| limit 100
```

How I read this query, line by line:

1. `SOURCE ...` — choose `get_product` logs from the last hour, as explained above.
2. `fields @timestamp, key, result, ms` — show when the read happened, its cache key, whether it was a hit or miss, and its measured duration in milliseconds.
3. `filter msg = "cache read"` — keep only log entries whose message is exactly `cache read`. Other messages are left out of these results.
4. `sort @timestamp desc` — put the newest entries first. `asc` would put the oldest first.
5. `limit 100` — show at most 100 matching entries.

For example, `product:prod_001 | hit | 0.807` means a usable cached copy of `prod_001` was found, and that cache read took 0.807 ms. A `miss` means there was no usable cached copy and the repository tried DynamoDB. The `ms` value is not the full HTTP request time, and these rows do not show the HTTP status.

The new entries at 14:42–14:43 UTC show three `prod_001` hits taking 1.771, 1.592 and 1.606 ms. Cache reads have returned after restoring the setting. When caching is disabled, this query has no cache-read rows for those requests: they go directly to DynamoDB. An empty result alone does not prove requests succeeded; I also check the API responses.

**Settings that could not refresh** (lesson 7, module 1, steps 2 and 5). I use this to look for failed attempts to read the settings from Parameter Store. On 2026-11-06 I ran it for `get_product` and got no rows.

```
SOURCE logGroups(namePrefix: ["/aws/lambda/aws-hands-on-06-dev-get_product"], class: "STANDARD") START=-1h END=0s
| fields @timestamp, path, err
| filter level = "WARN" and msg = "settings refresh failed"
| sort @timestamp desc
| limit 50
```

How I read this query, line by line:

1. `SOURCE ...` — choose the same Lambda's logs from the last hour.
2. `fields @timestamp, path, err` — show when the failure happened, the parameter prefix such as `/hands-on/06/dev`, and the error text.
3. `filter level = "WARN" and msg = "settings refresh failed"` — keep only entries that satisfy both conditions: warning severity AND this exact message. It does not list every warning or every error.
4. `sort @timestamp desc` — show the newest failures first.
5. `limit 50` — show at most 50 matching failures.

No rows means no matching settings-refresh warnings were found in the selected logs and time range. It does not prove every Lambda refreshed successfully, or that there are no other errors. If a refresh does fail, the code logs this warning, keeps the previous settings (defaults before the first successful load), and waits five minutes before trying again on a later read.

To finish step 5 on 2026-11-06, I also confirmed HTTP 200 for requests with caching off and on, supplying two screenshots of `200 OK` and the `prod_001` JSON. This checks the API response separately from the cache logs.

The message and fields come from [refresh.go](../golang/internal/settings/refresh.go). For the query commands, see AWS's references for [fields](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax-Fields.html), [filter](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax-Filter.html), [sort](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax-Sort.html) and [limit](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax-Limit.html).

## Queries to try

Not run yet. When I use one, I check it works and move it up into "Queries I've used".

**Product views that failed to send** (lesson 9, module 1, step 5). Select `/aws/lambda/aws-hands-on-06-dev-get_product`. The handler logs this warning with `op = get_product`, the product `id`, the Lambda `request_id` and the send error in `err`. The client still receives the product with HTTP 200.

```
| fields @timestamp, op, id, request_id, err
| filter level = "WARN" and msg = "product view send failed"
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
| fields @timestamp, @log, msg, op, id, message_id, err, request_id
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
