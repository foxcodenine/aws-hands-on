# 06 — Session handover

Updated 2026-12-13. Read [AGENTS.md](../../AGENTS.md) for working rules and the [active step in the plan](./plan.md#current-step) for checks and evidence.

## Resume here

**Lesson 10, step 8. Build the image in CI.** I still need to confirm that the push for `1594c87` has a green `test` job and that `Build recommendations image` passed. The workflow YAML and Dockerfile path passed local checks. The push triggers the test job. [Step 8](./plan.md#current-step)

Step 9a has been explained. After my CI confirmation and go-ahead, create the private ECR repository in `terraform/registry/` using a separate state key, immutable tags and scan on push. I run the registry's Terraform commands and confirm the repository and its URL. Keep the lifecycle policy for 9b and the first image push for step 10.

I agreed to run tasks in private subnets with one NAT gateway. Step 0's CI permissions are committed in `d71a1f6`, `aa75b1e` and `b1afade`. My diff reviews and combined Terraform plan and apply in `00-setup/github-oidc/terraform/` are still open. My plan output counts as confirmation of the plan when it shows the expected changes. The permission update is due before the workflow checks in 22a. My Lesson 9 step 4a review of the [view fields and sender interface](../golang/internal/activity/activity.go) is also open.

## Git and AWS

- **Git.** `main` matched local `origin/main` at `1594c87` with a clean working tree before these documentation edits. The Go service is committed through `c8294f8`, the Dockerfile is in `9e9e1a5`, and Compose is in `f345eba`.
- **Local checks.** Steps 6 and 7 passed. The Linux amd64 image built, and [Docker Compose](../golang/docker-compose.yaml) passed the health, graceful shutdown and dependency-cache checks. The check container and network were removed. I also saw `{"status":"ok"}` in my own browser. Cleanup of that later Compose run is unconfirmed.
- **Last confirmed AWS deployment and cleanup.** I verified the Lesson 9 Firehose transform in `eu-west-1` on 2026-12-08, including both end-to-end tests. The exact deployed commit is unknown. On 2026-12-10, I confirmed I had already destroyed the Lesson 9 dev stack. Lesson 10's recommendations service is ahead of that deployment and has only run locally. The ECR repository and ECS deployment are pending.

## Earlier work

- Lesson 8 is complete. The photo queue and DLQ checks passed, and I matched product creation, update and photo-change emails with the EventBridge log entries. The [README](../README.md) and [lesson notes](./notes/08-1-async.md) have the wrap-up.
- Lesson 7 is complete, including the configuration README reconciliation. The [configuration](./notes/07-1-configuration.md) and [resilience](./notes/07-2-resilience.md) notes record the settings, timeouts and retry decisions.
- Package reviews are paused after storage, models and db. The workflow review is complete. Older-tutorial revision is paused after 01, 02a and 02b. Skill Builder courses through 12 have been read and planned. Course 13 is next on Skill Builder, while implementation continues in lesson order.
