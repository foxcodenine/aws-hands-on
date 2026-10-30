# Lesson 7 — Runtime settings and implementation status

**Status: partly complete.** The settings code and cache integration are present. The Parameter Store infrastructure and deployed checks are still pending.

## Objective

The objective is to change the cache on/off setting and product TTL without deploying new Lambda code. The planned AWS configuration stores those settings as named text values in Systems Manager Parameter Store.

| Setting | Planned parameter | Default |
|---|---|---|
| Cache on/off | `/aws-hands-on/06/dev/cache/enabled` | `true` |
| Product cache lifetime | `/aws-hands-on/06/dev/cache/product-ttl-seconds` | `3600` seconds |

The Go settings package converts the text into usable values. Product TTL is limited to one minute through twenty-four hours.

## Product and settings caches

| Cache | Where it lives | What it holds | Lifetime |
|---|---|---|---|
| Product cache from lesson 6 | Shared Valkey service | Product and list JSON | Products default to one hour; lists thirty minutes |
| Settings cache from lesson 7 | Memory in each Lambda execution environment | Cache on/off and product TTL | Reused for five minutes between read attempts |

`CachedSettings` reads Parameter Store on first use. The next request after five minutes tries a refresh. Each read has a one-second limit. If it fails, the code keeps the previous settings, or defaults on the first failure, and waits another five minutes before trying again.

The loading path has two methods: `CachedSettings.Get` decides when to refresh; `ParameterStore.Load` fetches the text and returns converted `Settings`. Refreshing happens during a request, with no background timer.

## Current implementation

- `repository.NewStore` accepts `CONFIG_PATH` and prepares the settings alongside the repository and optional Valkey connection.
- An empty path uses `NewFixedSettings(Defaults)`, which returns the defaults without fetching or refreshing settings.
- Reads consult the settings when caching is available. With caching off, reads go directly to DynamoDB.
- Writers still clear affected cached copies while caching is off. They do not fetch settings.
- The settings tests simulate time passing rather than waiting five minutes.

Shared Go packages are compiled into the Lambda binaries. Parameter Store access uses the Go SDK; this implementation does not require Lambda layers.

## Implementation status

| Part | Current position |
|---|---|
| Step 0: reproducible builds | Checked in the plan: pin the toolchain and remove machine paths and Git metadata from binaries |
| Steps 1, 2 and 3a: settings and cache behavior | Checked in the plan |
| Step 3b: settings passed from Lambda entrypoints | Code present; build and unit checks remain unchecked |
| Steps 4a–4b: AWS configuration | Still to build: parameters, permissions, `CONFIG_PATH` and a private SSM interface endpoint |
| Step 5: change a setting in AWS | Still to deploy and demonstrate |
| Module 2: retries and deadlines | Planned; not implemented |

The endpoint is needed because the private subnets currently have no internet route. The DynamoDB gateway endpoint reaches DynamoDB; Parameter Store needs its own connection path.

## Next implementation step

Verify **step 3b** from `golang/`:

```bash
go build ./...
go test -tags unit ./...
./build.sh
```

Complete the verification before marking step 3b complete in the plan. Step 4a then adds the parameters and IAM permissions.

## References

- [Settings package](../../golang/internal/settings/README.md), [shared store setup](../../golang/internal/repository/new_store.go), and [get_product entrypoint](../../golang/cmd/get_product/main.go).
- [Configuration notes](../notes/07-1-configuration.md), [build script](../../golang/build.sh), and [full build plan](../plan.md).
- [All lesson summaries](./index.md).
