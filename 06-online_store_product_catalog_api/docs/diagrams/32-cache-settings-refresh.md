# Cache-settings refresh

**Status: settings code and startup wiring implemented; AWS configuration pending.** This diagram shows [refresh.go](../../golang/internal/settings/refresh.go). With Valkey connected, `NewStore` passes a refresher when `CONFIG_PATH` is set, or plain default settings when it is empty. The local build script check is still pending.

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

These settings live in the Lambda environment's memory. Valkey separately holds cached product data. Terraform does not set `CONFIG_PATH` or create the Parameter Store resources yet, so its current deployment configuration uses defaults: cache enabled, one hour for products and thirty minutes for lists.

## References

- [Lesson 7 plan](../plan.md) and [current lesson 7 summary](../refreshers/07-runtime-settings.md).
- [Settings package overview](../../golang/internal/settings/README.md).
- [Lambda startup and reuse](./16-lambda-startup-and-reuse.md) — selection of defaults or a refresher, followed by request handling.
- [Diagram index](./diagrams.md).
