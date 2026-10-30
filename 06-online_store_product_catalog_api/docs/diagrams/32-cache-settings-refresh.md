# Cache-settings refresh

**Status: implemented in Go; AWS wiring is pending.** Terraform currently leaves `CONFIG_PATH` unset, so the application uses fixed defaults. The Parameter Store parameters, permissions and private endpoint remain pending in lesson 7.

The cached repository calls `CachedSettings.Get` when reading products. It receives two values: whether caching is enabled (`CacheOn`) and how long to cache a product (`ProductTTL`).

For how the settings object is created and passed to the repository, see [Lambda startup and reuse](./16-lambda-startup-and-reuse.md).

## How each settings request is handled

```mermaid
---
config:
  themeVariables:
    fontSize: 18px
  flowchart:
    curve: linear
---
flowchart TB
    request["Repository requests settings<br/>CachedSettings.Get"]
    fixed{"Fixed settings?"}
    due{"First read, or at least 5 minutes<br/>since the last load attempt?"}
    attempt["Record this attempt's time"]
    load["ParameterStore.Load<br/>Fetch and convert both settings<br/>One-second limit"]
    success{"Load succeeded?"}
    save["Save the new settings"]
    keep["Log a warning<br/>Keep the previous settings"]
    result["Return current settings<br/>to the repository"]

    request --> fixed
    fixed -->|Yes| result
    fixed -->|No| due
    due -->|No| result
    due -->|Yes| attempt
    attempt --> load --> success
    success -->|Yes| save
    success -->|No| keep
    save --> result
    keep --> result

    classDef action fill:#e8f1fc,stroke:#416791,color:#1f2937;
    classDef decision fill:#fff1df,stroke:#b56516,color:#1f2937;
    classDef returned fill:#e8f4ea,stroke:#397746,color:#1f2937;
    classDef failure fill:#fff0ee,stroke:#b45c48,color:#1f2937;
    class request,attempt,load,save action;
    class fixed,due,success decision;
    class keep failure;
    class result returned;
```

- **Fixed settings:** `NewFixedSettings(values)` always returns the supplied values and never calls Parameter Store. The current app supplies `Defaults`.
- **Refreshable settings:** `NewCachedSettings(loader, path)` starts with defaults and attempts the first load when `Get` is called.
- **After any load attempt:** requests reuse the saved values for five minutes. Both successful and failed attempts update `lastReadAttempt`.

Defaults are `CacheOn: true` and `ProductTTL: time.Hour`. If the first load fails, these are returned. A later failed load keeps the settings already in use.

## Example timeline — refreshable settings

This example follows one Lambda execution environment after Parameter Store has been configured. The first load returns caching enabled with a ten-minute product TTL.

| Time | What happens | Result |
|---|---|---|
| 10:00 | First product read loads settings successfully | Save and return the loaded values |
| 10:02 | The cache switch is changed to `false` in Parameter Store | The Lambda still holds its previous values |
| 10:03 | Another product read arrives; only three minutes have passed | Return the saved values without contacting AWS |
| 10:06 | The next product read attempts a refresh, but it fails or times out | Keep the previous values; record 10:06 as the attempt time |
| 10:07 | Another read arrives, even if Parameter Store is now reachable | Return the saved values; only one minute has passed since the failed attempt |
| 10:11 | A product read arrives five minutes after that attempt; loading succeeds | Save the new values and return `CacheOn: false` |

Refreshing happens during a product read. There is no background timer: if no request arrives at 10:11, the next request after that time attempts the refresh.

The five-minute interval controls how often settings are loaded. The product TTL controls how long product data stays in Valkey. These are separate durations.

## Unusable values and failed loads

| Situation | Behavior |
|---|---|
| AWS call fails or reaches its one-second limit | Log a warning and keep the previous settings; use defaults if no load has succeeded |
| AWS call succeeds, but a parameter is missing, empty or invalid | Use the default for that setting; apply any other valid value |
| A numeric product TTL is below 60 or above 86400 seconds | Use the nearest limit: one minute or 24 hours |

Each Lambda execution environment keeps its own settings copy and refresh timing. With a loader configured, a new environment starts with defaults and makes its first-load attempt on a product read.

## Source files

- [CachedSettings.Get](../../golang/internal/settings/cached_settings.go) — fixed settings, refresh timing, timeout and failure handling.
- [ParameterStore.Load](../../golang/internal/settings/parameter_store.go) — one AWS request for both parameters and conversion to Go values.
- [Settings and defaults](../../golang/internal/settings/settings.go) — values, parsing and TTL limits.
- [Refresh tests](../../golang/internal/settings/cached_settings_test.go) — reuse, refresh, failed attempts and fixed settings.
- [Diagram index](./diagrams.md) · [Lambda startup and reuse](./16-lambda-startup-and-reuse.md).
