# 06 — Session handover

Updated 2026-12-20. Read [AGENTS.md](../../AGENTS.md) for working rules and the [active step in the plan](./plan.md#current-step) for checks and evidence.

## Resume here

**Lesson 10, Step 13a — module written, my check pending.** Commit `d1e859d` added the [conditional Fargate module](../terraform/recommendations.tf) and [inputs](../terraform/modules/recommendations-fargate/variables.tf). Six inputs are connected. The empty outputs file and empty defaults for `image_tag` and `alb_arn` are intentional. Formatting passed.

**Next small action.** I run `terraform init` from the main `terraform/` directory, then `terraform plan -var='recommendations_platform=fargate'`. On a fresh checkout I first set up the developer profile and run `./build.sh` from `golang/` for the Lambda binaries. Compare my new output with Step 12’s **145 additions**. The empty module should add zero resources. Leave 13a unticked until I confirm the result.

**After confirmation**, move to Step 13b, the task security group and three rules shown in [Diagram 35](./diagrams/35-load-balancer-and-fargate-security-groups.md). The diagram includes planned resources. Main stack deployment comes in Part F.

**Already checked.** Steps 11 and 12 passed on 2026-12-19, including the invalid platform check. Step 12 showed 140 additions with the default `none` and 145 with `fargate`. Don’t repeat those checks. Step 0 IAM review and plan evidence, the overall Step 8 test job, the original 9a plan count and Lesson 9 Step 4a review remain open.

## Git and AWS

- **Git.** At handover, `main` matched local `origin/main` at `d1e859d`. Commit `fb2ea4c` added the ALB security group and HTTP ingress. Commit `84830fd` recorded the Step 12 checks and updated two already tracked binary plans. Both `terraform/plan.txt` and `terraform/plan_fargate.txt` predate 13a. Never apply them or commit new plan files. Review their removal from tracking separately.
- **Diagrams.** I finished reviewing the [12 diagrams](./diagrams/diagrams.md). Eight revisions, new Diagram 35, the index and this handover need committing and pushing before switching computers. No implementation or test changes were pending. Check Git on resume.
- **Registry.** Steps 9b, 9c and 10 passed. I confirmed the lifecycle rules, registry recreation, local pushes and layer reuse. On 2026-12-17 I verified the ECR image tagged for commit `2b71247` in `eu-west-1`. Re-running the same commit skipped login, build and push. The registry has separate state. Keep it and its images between sessions. [Image lookup](../../.github/actions/check-ecr-image/README.md)
- **Main stack.** I verified the Lesson 9 Firehose transform in `eu-west-1` on 2026-12-08, including both end-to-end tests. The exact deployed commit is unknown. On 2026-12-10, I confirmed I had already destroyed the Lesson 9 dev stack. The Step 11 networking, Step 12 ALB security group and ingress rule and Step 13a module have no confirmed apply. The recommendations service has run locally and its ECS deployment is still pending.
- **Local checks.** Steps 6 and 7 passed. I checked the image build, health endpoint, graceful shutdown and dependency cache. The check container and network were removed. I also reached `/health` in my browser. Cleanup of that later Compose run is unconfirmed. [Compose configuration](../golang/docker-compose.yaml)

## Earlier work

- Lesson 8 is complete. The photo queue and DLQ checks passed, and I matched product creation, update and photo-change emails with the EventBridge log entries. The [README](../README.md) and [lesson notes](./notes/08-1-async.md) have the wrap-up.
- Lesson 7 is complete, including the configuration README reconciliation. The [configuration](./notes/07-1-configuration.md) and [resilience](./notes/07-2-resilience.md) notes record the settings, timeouts and retry decisions.
- Package reviews are paused after storage, models and db. The workflow review is complete. Older-tutorial revision is paused after 01, 02a and 02b. Skill Builder courses through 12 have been read and planned. Course 13 is next on Skill Builder, while implementation continues in lesson order.
