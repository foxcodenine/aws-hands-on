# 06 — Session handover

Updated 2026-12-18. Read [AGENTS.md](../../AGENTS.md) for working rules and the [active step in the plan](./plan.md#current-step) for checks and evidence.

## Resume here

**Lesson 10, Step 11c.3 — verification pending.** All seven Step 11 substeps are implemented and committed. Formatting passed. I still need to confirm the Terraform plans for 11a.1 through 11c.3. [Network diagram](diagrams/34-public-and-private-networking.md) · [Platform and NAT resources](../terraform/recommendations.tf)

**Next small action.** Review my plan output together. I run these commands from the main `terraform/` directory after building the Lambda binaries. Use the same three results for all seven checks.

- `terraform plan` — check the internet gateway, two new public subnets, public route table, default route and two associations. Both private subnets stay on the main table. With the default `none`, omit the Elastic IP, NAT gateway and main-table default route.
- `terraform plan -var='recommendations_platform=fargate'` — check that one Elastic IP, one NAT gateway in Public A and the main table’s default route through NAT appear. Keep existing VPC endpoints and the DynamoDB route.
- `terraform plan -var='recommendations_platform=fargte'` — the deliberate typo should trigger variable validation.

After confirmation, move to Step 12, the conditional ALB security group and inbound TCP port 80. Deployment comes in Part F. I’ll revisit the networking theory in the AWS course.

**Earlier open checks.** Step 0 IAM review and plan evidence, the overall Step 8 test job, the original 9a plan count and Lesson 9 Step 4a review remain open. The registry workflow has already succeeded. Keep the existing repository and images between sessions.

## Git and AWS

- **Git.** Before this handover, the working tree was clean and `main` matched local `origin/main` at `8a0dbe7`. Step 11 implementation spans `6e2e829` through `8a0dbe7`. Commit `5769d21` recorded the ECR checks and networking plan.
- **Registry.** Steps 9b, 9c and 10 passed. I confirmed the lifecycle rules, registry recreation, local pushes and layer reuse. On 2026-12-17 I verified the ECR image tagged for commit `2b71247` in `eu-west-1`. Re-running the same commit skipped login, build and push. The registry has separate state. [Image lookup](../../.github/actions/check-ecr-image/README.md)
- **Main stack.** I verified the Lesson 9 Firehose transform in `eu-west-1` on 2026-12-08, including both end-to-end tests. The exact deployed commit is unknown. On 2026-12-10, I confirmed I had already destroyed the Lesson 9 dev stack. The Step 11 network changes are in Git with no confirmed apply. The recommendations service has run locally and its ECS deployment is still pending.
- **Local checks.** Steps 6 and 7 passed. I checked the image build, health endpoint, graceful shutdown and dependency cache. The check container and network were removed. I also reached `/health` in my browser. Cleanup of that later Compose run is unconfirmed. [Compose configuration](../golang/docker-compose.yaml)

## Earlier work

- Lesson 8 is complete. The photo queue and DLQ checks passed, and I matched product creation, update and photo-change emails with the EventBridge log entries. The [README](../README.md) and [lesson notes](./notes/08-1-async.md) have the wrap-up.
- Lesson 7 is complete, including the configuration README reconciliation. The [configuration](./notes/07-1-configuration.md) and [resilience](./notes/07-2-resilience.md) notes record the settings, timeouts and retry decisions.
- Package reviews are paused after storage, models and db. The workflow review is complete. Older-tutorial revision is paused after 01, 02a and 02b. Skill Builder courses through 12 have been read and planned. Course 13 is next on Skill Builder, while implementation continues in lesson order.
