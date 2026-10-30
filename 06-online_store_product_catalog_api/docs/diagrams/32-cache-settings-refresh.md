# Cache-settings refresh

**Status: refresh behavior pending.** The rebuilt [settings package](../../golang/internal/settings/README.md) defines defaults and reads both parameters once, with validation and unit tests. Refreshing and app wiring remain pending. The previous implementation and diagram are preserved in checkpoint commit `6fa708c`.

The current app uses fixed cache lifetimes: one hour for products and thirty minutes for lists. It makes no Parameter Store calls.

## Diagram to rebuild

Recreate the flowchart and timeline once the simpler settings design is agreed and implemented. They should explain:

- The first settings load.
- Five-minute reuse between load attempts.
- A one-second limit on loading.
- Defaults for missing or invalid values.
- Keeping previous settings after a failed refresh.

Review the single load before agreeing the refresh step. The replacement can use different types and function names from the previous implementation.

## References

- [Lesson 7 plan](../plan.md) and [current lesson 7 summary](../refreshers/07-runtime-settings.md).
- [Lambda startup and reuse](./16-lambda-startup-and-reuse.md) — the current app without settings.
- [Diagram index](./diagrams.md).
