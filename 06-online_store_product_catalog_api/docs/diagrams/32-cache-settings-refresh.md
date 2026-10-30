# Cache-settings refresh

**Status: refresh code and repository support built; Parameter Store startup wiring pending.** This diagram shows [refresh.go](../../golang/internal/settings/refresh.go). The repository can accept a refresher, but `NewStore` currently passes the plain default settings.

`NewRefresher` starts with defaults and remembers the AWS client and parameter path. Each call to `Refresher.Current(ctx, now)` follows this flow:

```mermaid
flowchart TD
    A["Refresher.Current(ctx, now)"] --> B{"A load was attempted<br/>less than five minutes ago?"}
    B -->|Yes| C["Return remembered settings"]
    B -->|"No / first call"| D["Record attempt time"]
    D --> E["Load from Parameter Store<br/>one-second timeout"]
    E --> F{"Read succeeded?"}
    F -->|Yes| G["Remember returned settings"]
    G --> C
    F -->|No| H["Log WARN<br/>keep remembered settings"]
    H --> C
```

`Load` converts both text parameters into Go values. Missing or invalid values use that field's default; TTLs outside 60–86400 seconds use the nearest limit. If the AWS request fails, `Current` keeps its previous values instead. Before any successful load, those values are defaults.

## Example timeline

Times below are measured from the first call. The five-minute interval starts at each load attempt, including failed attempts.

| Time | What `Current` does | Total AWS reads attempted |
|---|---|---|
| 0 minutes | Loads successfully and remembers the values | 1 |
| 4 minutes | Returns the remembered values | 1 |
| 6 minutes | Tries a refresh; AWS fails, so it keeps the previous values | 2 |
| 10 minutes | Returns the remembered values, still within five minutes of the failed attempt | 2 |
| 11 minutes | Tries again; a successful read replaces the remembered values | 3 |

There is no background timer. A call triggers a read only when one is due. Each read has a one-second timeout or the caller's earlier deadline.

These settings live in the Lambda environment's memory. Valkey separately holds cached product data. Until Parameter Store startup wiring is complete, the app uses defaults: cache enabled, one hour for products and thirty minutes for lists.

## References

- [Lesson 7 plan](../plan.md) and [current lesson 7 summary](../refreshers/07-runtime-settings.md).
- [Settings package overview](../../golang/internal/settings/README.md).
- [Lambda startup and reuse](./16-lambda-startup-and-reuse.md) — the current app using default settings.
- [Diagram index](./diagrams.md).
