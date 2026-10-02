# aws-hands-on

A collection of hands-on AWS tutorials, one numbered folder per topic, plus my AWS Skill Builder coursework.

## Tutorials

| # | Topic | Runtimes |
|---|-------|----------|
| 01 | [Create your first Lambda function](https://docs.aws.amazon.com/lambda/latest/dg/getting-started.html) | [Python](./01-create_your_first_lambda_function/python/) · [Node](./01-create_your_first_lambda_function/node/) · [Go](./01-create_your_first_lambda_function/golang/) |
| 02a | [Trigger a Lambda function with S3](https://docs.aws.amazon.com/lambda/latest/dg/with-s3-example.html) | [Python](./02a-trigger_a_lambda_function_with_s3/python/) · [Node](./02a-trigger_a_lambda_function_with_s3/node/) · [Go](./02a-trigger_a_lambda_function_with_s3/golang/) · [Terraform](./02a-trigger_a_lambda_function_with_s3/terraform/) |
| 02b | [S3 trigger to create thumbnail images](https://docs.aws.amazon.com/lambda/latest/dg/with-s3-tutorial.html) | [Python](./02b-s3_trigger_to_create_thumbnail_images/02-python/) · [Node](./02b-s3_trigger_to_create_thumbnail_images/03-node/) · [Go](./02b-s3_trigger_to_create_thumbnail_images/04-golang/) · [Terraform](./02b-s3_trigger_to_create_thumbnail_images/05-terraform/) |
| 03 | [DynamoDB CRUD with Go](https://oneuptime.com/blog/post/2026-02-12-use-dynamodb-with-go/view) | [Go](./03-dynamodb_crud_with_go/golang/) · [Terraform](./03-dynamodb_crud_with_go/terraform/) |
| 04 | [Invoke a Lambda function with API Gateway](https://docs.aws.amazon.com/lambda/latest/dg/services-apigateway-tutorial.html) | [Python](./04-invoke_a_lambda_function_with_api_gateway/python/) · [Node](./04-invoke_a_lambda_function_with_api_gateway/node/) · [Go](./04-invoke_a_lambda_function_with_api_gateway/golang/) · [Terraform](./04-invoke_a_lambda_function_with_api_gateway/terraform/) |
| 05 | [Multi-Lambda CRUD with API Gateway](./05-multi_lambda_crud_with_api_gateway/) | [Go](./05-multi_lambda_crud_with_api_gateway/golang/) · [Terraform](./05-multi_lambda_crud_with_api_gateway/terraform/) |
| 06 | [Online store's product catalog API](./06-online_store_product_catalog_api/) | [Go](./06-online_store_product_catalog_api/golang/) · [Terraform](./06-online_store_product_catalog_api/terraform/) |

## AWS Skill Builder

I'm working through the *AWS Developer* learning plan on [AWS Skill Builder](https://skillbuilder.aws/learn), which builds one online store over six phases. It lives in two places:

- [`aws-skill-builder/`](./aws-skill-builder/) — my notes and the course's own sample code (Python, CDK), one folder per course, kept to read.
- [`06-online_store_product_catalog_api/`](./06-online_store_product_catalog_api/) — my own implementation in Go and Terraform, growing lesson by lesson. Its [plan](./06-online_store_product_catalog_api/docs/plan.md) tracks where I am.

## Structure

Each tutorial lives in a numbered folder (`01-`, `02-`, …) and is self-contained — its own source code, deploy scripts, infrastructure, and notes.

Each tutorial's `docs/` directory records the learning path. Where the order matters, the walkthrough is numbered under `docs/steps/`; runnable scripts live in `scripts/`.

## CI/CD

Pipelines live in `.github/workflows/`, one file per tutorial.

The CI half runs on every push: Go vet, format check, tests and build, plus `terraform fmt`, `validate` and `plan`.

Tutorial 05's deploy is manual — a `workflow_dispatch` button on `main`. A push only builds, validates and plans; the apply job builds the Lambdas and runs `terraform apply` in the same job, authenticating with OIDC so there are no AWS keys stored in the repo. 02b and 06 reuse the same OIDC setup, and 06's apply job ends with end-to-end tests against the deployed API. Phase 5 of the course builds on 06's pipeline.
