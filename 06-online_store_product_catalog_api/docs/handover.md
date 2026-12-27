# 06 — Session handover

Updated 2026-12-27. Read [AGENTS.md](../../AGENTS.md) for working rules and the [active step in the plan](./plan.md#current-step) for the checks.

## Resume here

**Lesson 10, Step 18d — review [Diagram 37](./diagrams/37-ecs-cluster-service-and-tasks.md).** The four diagrams rendered locally. My next small action is to match the task and container boxes to [ecs.tf](../terraform/modules/recommendations-fargate/ecs.tf), then explain how ECS replaces task A while B keeps running. The arrows in the first diagram are Terraform references. The last diagram shows actual HTTP and DynamoDB requests. Keep my review unchecked until I confirm it.

**Before deploying.** I still need to confirm [Diagram 35](./diagrams/35-load-balancer-and-fargate-security-groups.md) for 17c and the Step 15 cluster check. The 2026-12-23 plan already showed Container Insights disabled. Steps 16a–16d passed on 2026-12-25, including missing-tag validation, the tagged plan (157 additions) and default plan (140). No need to recreate those checks.

I can verify the new [ALB and listener](../terraform/modules/recommendations-fargate/alb.tf) and ECS service together for 17a–17b.2 and 18a–18c. Formatting passed. I run the plans myself from the main `terraform/` directory. On a fresh checkout I first set up the developer profile, run `./build.sh` from `golang/` and initialise Terraform.

- `terraform plan -var='recommendations_platform=fargate' -var='recommendations_image_tag=test'` should show 161 additions if nothing else changed. Check the target group, public ALB, listener, URL and two private tasks with target registration, 30-second grace period and rollback. The [module’s NAT route dependency](../terraform/recommendations.tf) may defer the ECR lookup until apply, leaving the image URL unknown in the plan.
- `terraform plan` should still show 140 additions with the default `none`, no recommendations ALB or ECS service and an empty recommendations URL.

These are expectations, not confirmed results. Step 19 is the first planned Fargate deployment. I use an existing ECR tag instead of the plan placeholder and rebuild the Lambda binaries before applying.

**Earlier open checks.** Step 0 IAM review and plan evidence, the overall Step 8 test job, the original 9a plan count and Lesson 9 Step 4a review remain open.

## Git and AWS

- **Git at handover.** Implementation through 18c is committed. Local `main` was two commits ahead of local `origin/main` (ALB integration `e2c06b8` and rollback `32a2d17`). Before switching computers I need to commit Diagram 37, its links in Diagram 01 and the index, the plan and this handover, then push all commits. No implementation or test files were uncommitted. The tracked binary plans `terraform/plan.txt` and `terraform/plan_fargate.txt` are stale. Never apply them or commit new plans. Review untracking separately.
- **Main stack.** I verified the Lesson 9 Firehose transform and both end-to-end tests in `eu-west-1` on 2026-12-08. The exact deployed commit is unknown. On 2026-12-10 I confirmed I had already destroyed that dev stack. No later main stack apply is confirmed. The networking, ALB and Fargate changes through 18c have no confirmed deployment. The recommendations server has run locally only.
- **Registry.** Keep the separate ECR stack and its images between sessions. Steps 9b, 9c and 10 passed. On 2026-12-17 I verified the `git-<full-commit-sha>` tag for `2b71247` in `eu-west-1`. Re-running the same commit skipped login, build and push. The tracked Go source matches that commit. Current registry contents are unverified. [Image lookup](../../.github/actions/check-ecr-image/README.md)
- **Local checks.** Steps 6 and 7 passed. The check container and network were removed. Cleanup of the later [Compose run](../golang/docker-compose.yaml) used for the browser health check is unconfirmed.

## Earlier work

- Lesson 8 is complete. The photo queue and DLQ checks passed, and I matched product creation, update and photo-change emails with the EventBridge log entries. The [README](../README.md) and [lesson notes](./notes/08-1-async.md) have the wrap-up.
- Lesson 7 is complete, including the configuration README reconciliation. The [configuration](./notes/07-1-configuration.md) and [resilience](./notes/07-2-resilience.md) notes record the settings, timeouts and retry decisions.
- Package reviews are paused after storage, models and db. The workflow review is complete. Older-tutorial revision is paused after 01, 02a and 02b. Skill Builder courses through 12 have been read and planned. Course 13 is next on Skill Builder, while implementation continues in lesson order.
