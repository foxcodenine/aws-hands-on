# Step 10c practice — Push the recommendations image from GitHub Actions

I’ll write the workflow myself and use this checklist as I go. By the end, I can manually publish a recommendations image to ECR and rerun the job for the same commit without building or pushing it again. [Main plan](plan.md#current-step)

## 1. Add the manual choice and job

- [ ] Open the [tutorial workflow](../../.github/workflows/06-online_store_product_catalog_api.yaml). Add `registry-push` to the existing `workflow_dispatch` choices under `inputs.action.options`.
- [ ] Under `jobs`, add a `registry-push` job on `ubuntu-latest`. Use `registry-apply` as a model for the job’s `if`. Check for a manual run, `refs/heads/main`, and the new action choice.
- [ ] Set the job’s default working directory for `run` steps to `06-online_store_product_catalog_api/golang`. Add the checkout step so the runner has the Go source and Dockerfile.

**Check my YAML** — The new job is alongside `registry-apply`, and a regular Git push skips it. This job only needs the existing ECR repository, so it can run on its own.

## 2. Give the runner AWS credentials

- [ ] Add the AWS credentials step from `registry-apply`. Use the same action version, the same `aws-hands-on-github-actions-apply` role, and the same region, `eu-west-1`.
- [ ] Give the job the same permissions as `registry-apply`. `contents: read` lets it check out the code, and `id-token: write` lets it request a GitHub OIDC token. The credential action exchanges that token for temporary AWS credentials. Docker signs in to ECR in a later step.

## 3. Check whether this commit already has an image

- [ ] Set `IMAGE_TAG` to `git-${{ github.sha }}` in the job’s `env` section. The lookup and build must use the same tag.
- [ ] After configuring AWS credentials, call the [local Go action](../../.github/actions/check-ecr-image/README.md) with ID `check-image`. Pass `aws-hands-on-06-recommendations` as the repository and `${{ env.IMAGE_TAG }}` as the tag.
- [ ] Read `steps.check-image.outputs.exists`. A match returns `'true'`, a missing tag returns `'false'`, and an AWS error fails the step.

**Why I check first** — ECR tags are immutable in this repository. A rerun for the same commit can use the image that already has that SHA.

## 4. Log Docker in, build and push when the tag is missing

- [ ] Add the AWS ECR login action after the lookup and give it an ID such as `login-ecr`. Use its `registry` output for the registry address. [ECR login action example](https://github.com/aws-actions/amazon-ecr-login#building-and-pushing-an-image)
- [ ] Add a shell step for the build and push. Pass the login step’s registry output into the shell through a step environment variable. Form the image name as `<registry>/aws-hands-on-06-recommendations:git-<commit-sha>`.
- [ ] Adapt the existing **Build recommendations image** command from the `test` job. Keep `--platform linux/amd64`, `-f cmd/recommendations/Dockerfile`, and the final `.` for the `golang/` build context. Replace `recommendations:dev` with my full image name. Push that same name with `docker push` and print it after the push succeeds.
- [ ] Set both the ECR login step and the build-and-push step to run only when the lookup output is `'false'`.

## 5. Check both paths in GitHub Actions

- [ ] Review my workflow diff. Once the change is on `main`, open the tutorial workflow in **Actions**, select **Run workflow**, choose `main` and select `registry-push`.
- [ ] Check that the first run finds the tag missing, then logs in, builds and pushes. In **ECR → Repositories → aws-hands-on-06-recommendations → Images**, confirm the tag starts with `git-` followed by the full commit SHA.
- [ ] Open that same Actions run and choose **Re-run all jobs**. This keeps the original commit SHA. Check that the lookup reports reuse, the Docker login and build-and-push steps show **Skipped**, and the job succeeds. [GitHub rerun guide](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs)
