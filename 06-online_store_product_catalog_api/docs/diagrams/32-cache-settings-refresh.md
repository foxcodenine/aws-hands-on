# Cache-settings refresh

**Status: pending a fresh rebuild.** The settings package, its tests and its app wiring were removed on 2026-10-30 after checkpoint commit `6fa708c`. The previous implementation and diagram are preserved in that commit.

The current app uses fixed cache lifetimes: one hour for products and thirty minutes for lists. It makes no Parameter Store calls.

## Diagram to rebuild

Recreate the flowchart and timeline once the simpler settings design is agreed and implemented. They should explain:

- The first settings load.
- Five-minute reuse between load attempts.
- A one-second limit on loading.
- Defaults for missing or invalid values.
- Keeping previous settings after a failed refresh.

Start with the two values and defaults, then add loading and refresh behavior in separate small steps. The new implementation can use different types and function names.

## References

- [Lesson 7 plan](../plan.md) and [current lesson 7 summary](../refreshers/07-runtime-settings.md).
- [Lambda startup and reuse](./16-lambda-startup-and-reuse.md) — the current app without settings.
- [Diagram index](./diagrams.md).
