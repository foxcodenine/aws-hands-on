# Tutorial 06 diagram index

I start with **[01 · Overall application architecture](./01-architecture.md)** to see how the catalog fits together. For a closer look, I pick a topic below.

## Available diagrams

I have 14 diagrams. The numbers are stable so I can find the same diagram from my lesson notes. The gaps are [ideas for future diagrams](#ideas-for-future-diagrams).

### Catalog and AWS permissions

| Diagram | What I can trace |
| --- | --- |
| [01 · Overall application architecture](./01-architecture.md) | Catalog requests, photos, product changes and product views across nine Lambdas. Dotted arrows in the full map show the planned Fargate connections. |
| [02 · API routes](./02-api-routes.md) | Which Lambda handles each of the ten REST routes and why four routes share `options`. |
| [03 · Private networking](./03-private-networking.md) | How my Lambdas reach Valkey, DynamoDB, Parameter Store and Firehose without internet access. |
| [04 · Security groups](./04-security-groups.md) | Which requests pass or fail the Valkey and interface endpoint rules, and why replies are allowed. |
| [05 · Lambda roles and policies](./05-lambda-roles-and-policies.md) | How nine Lambdas share six execution roles, who can assume them and what my policies and AWS-managed policies allow. |
| [06 · Invocation permissions](./06-invocation-permissions.md) | Where I grant permission for API Gateway to invoke functions, Lambda to poll SQS for photo notifications and Firehose to call `transform_views`. |

### Go code, settings and events

| Diagram | What I can trace |
| --- | --- |
| [15 · Go package relationships](./15-go-package-relationships.md) | How nine Lambdas and the recommendations server use twelve internal packages. |
| [16 · Lambda startup and reuse](./16-lambda-startup-and-reuse.md) | What `get_product` prepares once per execution environment and what it repeats for each request. |
| [32 · Cache settings refresh](./32-cache-settings-refresh.md) | When a read triggers a Parameter Store call, why a failed refresh starts another five-minute wait and how that differs from product expiry. |
| [33 · Product-change events](./33-product-change-events.md) | How a DynamoDB change reaches the EventBridge catalog bus through a Pipe. I verified both branches by matching SNS emails to CloudWatch log events. |

### Recommendations networking and permissions

| Diagram | What I can trace |
| --- | --- |
| [34 · Public and private networking](./34-public-and-private-networking.md) | How Terraform routes traffic across four subnets. Selecting `fargate` or `ec2` adds a NAT gateway and a default route for both private subnets. |
| [35 · Load balancing, traffic routing and security groups](./35-load-balancer-and-fargate-security-groups.md) | **Planned Fargate setup.** How the HTTP listener, target group and health checks route a request to one task, and which security group rules allow ports 80 and 8000. |
| [36 · ECS roles, trust and permissions](./36-ecs-roles-and-permissions.md) | Why ECS uses the execution role for image pulls and logs while my Go server uses the task role for DynamoDB reads. |
| [37 · ECS cluster, service, task definition and tasks](./37-ecs-cluster-service-and-tasks.md) | How Terraform connects the resources, Fargate starts my containers, ECS replaces a stopped task and Go handles a request. |

I use the [build plan](../plan.md#current-step) for implementation progress and deployment checks.

## Ideas for future diagrams

These 23 ideas have reserved numbers. I can pick one when I need a closer look at that part of the project.

### Catalog Lambda handlers

| No. | Handler | What I want to show |
| --- | --- | --- |
| 07 | `get_product` | Check the ID, look up the product, handle missing products and errors, and send a view to Firehose after a successful read. |
| 08 | `query_products` | Choose between scanning all products and querying the category index. |
| 09 | `insert_product` | Validate input, reject a supplied ID, generate server fields, save conditionally and invalidate cached lists. |
| 10 | `update_product` | Validate the version, distinguish a missing product from a conflict and clear cached copies after a successful update. |
| 11 | `options` | Follow a browser preflight through API Gateway to the CORS response without a product lookup. |
| 12 | `upload_url` | Check that the product exists, build its S3 key and sign an upload link with the required `Content-Type`. |
| 13 | `image_url` | Find the product and photo key, then return a signed download link or a 404. |
| 14 | `process_image` | Read S3 notifications from an SQS batch, check photo keys, save metadata, clear cached copies and report failed message IDs for retry. |

### Shared Go code and behavior

| No. | Topic | What I want to show |
| --- | --- | --- |
| 17 | Terraform to Go | Follow resource names and addresses through environment variables into Go clients and repositories. |
| 18 | Cache-aside reads | Compare a disabled cache, a hit, a miss, unreadable JSON and a cache error. Show when DynamoDB supplies a fresh copy. |
| 19 | Cache invalidation | Identify which keys each write removes and what happens if a stale copy survives until expiry. |
| 20 | Concurrent updates | Follow two clients editing the same product version and see why only one update succeeds. |
| 21 | Product fields | Distinguish client input, server-generated ID, version and audit fields, and photo details from S3. |
| 22 | Errors and logs | Trace validation failures, missing products, conflicts and throttling to HTTP responses and JSON logs with request IDs. |

### Product data and photos

| No. | Topic | What I want to show |
| --- | --- | --- |
| 23 | Complete photo journey | Follow a signed upload to S3, the notification through SQS, the DynamoDB and cache updates, and a signed download. |
| 24 | Product storage | Connect the DynamoDB key `id`, the `category-index` and the `image_key` pointing to the photo in S3. |
| 25 | Photo versioning and lifecycle | Track a replacement photo, storage transitions, expiry and cleanup of older versions. |
| 26 | Signing the content type | Show how `addContentTypeStage` and `setContentType` restore the header before signing and why the upload must match it. |

### Building, deploying and testing

| No. | Topic | What I want to show |
| --- | --- | --- |
| 27 | Go build and Lambda deployment | Follow the Linux `bootstrap` binaries from `build.sh` through Terraform ZIP packaging, code hashes and Lambda updates. Docker builds the recommendations server separately. |
| 28 | Terraform dependencies | Trace how roles, permissions, networking, functions, integrations and notifications determine creation order. |
| 29 | Terraform state and locking | Show how local Terraform and GitHub Actions share S3 state and lock files, with separate state for the catalog and ECR registry. Distinguish the state bucket from photo and activity storage. |
| 30 | GitHub Actions | Follow push checks, manual apply, seeding, end-to-end tests, destroy and separate registry actions. Show which OIDC role each job uses. |
| 31 | Test environments | Compare unit tests with fakes, integration tests with DynamoDB Local and Valkey, and end-to-end tests against the deployed API. |
