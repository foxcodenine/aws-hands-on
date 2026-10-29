# Interlude — CI/CD pipeline

**Status: complete.** The pipeline was introduced after lesson 4 and extended with lesson 5's tests and lesson 6's Valkey integration tests. This summary describes the current workflow.

GitHub Actions runs automated checks on temporary runners and provides manual deployment and cleanup jobs.

## The four jobs

| Job | When it runs | What it does |
|---|---|---|
| `test` | Matching pushes and manual apply runs | Vet, formatting, unit tests, integration tests, and build |
| `plan` | After successful tests | Build, initialize Terraform, validate, and preview AWS changes |
| `apply` | Manual **apply** on `main`, after successful tests and plan | Build, deploy, seed, and run end-to-end tests |
| `destroy` | Manual **destroy** on `main` | Build, initialize Terraform, and remove the 06 stack's resources |

Pushes match changes inside the 06 folder or its workflow file. Runs on the same branch share a concurrency group, so an active apply and destroy cannot overlap there. The active run finishes; only the latest waiting run is kept by the current queue settings.

## AWS access through OIDC

With **OIDC**, GitHub supplies a short-lived identity token. AWS checks the repository and branch against a role's trust policy, then returns temporary AWS credentials.

| Existing role | Used by | Access |
|---|---|---|
| `aws-hands-on-github-actions` | `plan`, from any branch | Read AWS resources and state; manage temporary state locks |
| `aws-hands-on-github-actions-apply` | `apply` and `destroy`, from `main` | Change AWS resources and update state |

These GitHub Actions roles are separate from the execution roles used by the Lambdas.

**State** is Terraform's inventory of its AWS resources, stored in S3. A **`.tflock` file** is a temporary state lock used to coordinate Terraform runs. The planning role can manage lock files; its state policy grants only read access to the state files themselves.

## Why the build appears in several jobs

Each job gets a fresh runner. The binaries from the test job are not automatically available in the other jobs. The current Terraform configuration expects local binaries when it packages the Lambdas, including during cleanup.

Manual deployments also require `build.sh` before applying: Terraform packages the binaries but does not compile Go.

## Operational behavior

- DynamoDB Local and Valkey are temporary service containers used by integration tests. The DynamoDB readiness probe gives each request a two-second timeout.
- The apply job makes a fresh Terraform plan and applies it, then seeds the three products.
- End-to-end tests check the deployed API. A failed test fails the job; deployed resources remain until the destroy job runs.
- Destroy targets the 06 stack. The shared state bucket and OIDC roles belong to separate setup stacks.

## References

- [Workflow](../../../.github/workflows/06-online_store_product_catalog_api.yaml) and [OIDC setup](../../../00-setup/github-oidc/README.md).
- [All lesson summaries](./index.md) · [Next: lesson 5](./05-testing-and-errors.md).
