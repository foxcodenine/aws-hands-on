# 06 — Session handover

Updated 2026-12-31. Follow [AGENTS.md](../../AGENTS.md) and resume at [Lesson 10, Step 22a](./plan.md#current-step).

## Where I stopped

I finished Steps 19–21, including task replacement and a rolling deployment. **Cleanup is unconfirmed.** I planned to run the main stack’s `destroy` action on `main` after Step 21. Check with me for the result. The dev stack may still be running and incurring charges. Keep the separately managed ECR repository and images. I can work on 22a without redeploying.

My last confirmed deployment in `eu-west-1` was ECS revision 4 with image `git-f3b43b947774c9fda23d51a6383ddd9f17073844`. Both revision 3 tasks stopped, both new targets were healthy and I saw no curl errors or timeouts. The response now contains `count` and `recommendations`. The unit suite passed. At handover, local `main` and the local `origin/main` reference both pointed to `f3b43b9`, matching the deployed image. Only documentation changes were pending.

## Next small action

Compare the existing [workflow](../../.github/workflows/06-online_store_product_catalog_api.yaml) with 22a and explain the remaining change before editing. I already added the `platform` dropdown and used it for manual Fargate apply. Plan defaults to Fargate on push. Both jobs use `TF_VAR_recommendations_platform` and still read the image tag from the GitHub variable `RECOMMENDATIONS_IMAGE_TAG`.

I want plan and apply to use the same `git-${{ github.sha }}` tag as `registry-push`. Until 22b connects the jobs, a manual Fargate apply needs that commit’s image in ECR first. A documentation commit also changes the SHA. Keep `none` working when the image job is skipped. Never apply the stale tracked files `terraform/plan.txt` or `terraform/plan_fargate.txt`.

## Still open

- Keep my outstanding checks in the [plan](./plan.md) open, including Steps 0, 8, 9a, 15, 17 and 18, the diagram reviews and Lesson 9 Step 4a. The browser test’s local Compose cleanup is unconfirmed.
- Step 23 tests the new response. Other end-to-end tests add Electronics products, so the first three IDs can exclude `prod_002`. Step 24 covers notes and cleanup.
- After Lesson 10, prepare the separate revision plan before Lesson 11. I want to compare AWS Console resources with Terraform and start from familiar Docker Compose concepts.
