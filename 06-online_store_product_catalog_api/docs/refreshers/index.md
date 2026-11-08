# 06 — Lesson summaries

Technical summaries of the product catalog API, organized by lesson. Each summary covers the architecture, implementation, design decisions and validation, with examples and links to the relevant code and detailed notes.

The summaries cover lessons 3–6, the CI/CD interlude, and the current progress in lesson 7. Lesson numbers follow the course sequence.

| Summary | Scope | Implementation status |
|---|---|---|
| [Lesson 3 — First serverless API](./03-first-serverless-api.md) | HTTP routes and Go Lambdas using an in-memory catalog | Complete |
| [Lesson 4 — DynamoDB and writes](./04-dynamodb-and-writes.md) | Persistent products, category queries, validation and version checks | Complete |
| [Interlude — The CI/CD pipeline](./ci-pipeline.md) | Automated checks, manual deployment and cleanup | Complete; extended by later lessons |
| [Lesson 5 — Testing and errors](./05-testing-and-errors.md) | Three test tiers, consistent error responses and useful logs | Complete |
| [Lesson 6 — Photos and caching](./06-photos-and-caching.md) | S3 photos, a Valkey cache and private networking | Complete |
| [Lesson 7 — Runtime settings and resilience](./07-runtime-settings.md) | Runtime settings, SDK retries, time limits and temporary-error responses | Module 1 runtime checks complete; module 2 built through step 4, live 503 confirmed and recovery pending |

Each summary describes the implementation at that stage. Lesson 4 replaced lesson 3's in-memory catalog and placeholder writes in the deployed API. The in-memory repository remains available for tests.

## Current architecture

- **API Gateway** matches an HTTP method and path to a Lambda.
- **The Lambda entrypoint** prepares the dependencies and starts the handler.
- **The API handler** validates input, calls the repository or photo signer, and builds a response.
- **The repository** reads or writes product data. Its cache wrapper can reuse a copy from Valkey.
- **DynamoDB** stores the products. **S3** stores the photo files.
- **GitHub Actions** checks the code and provides manual deployment and cleanup.

Lesson 7, module 1 is implemented and checked through step 5; its configuration notes are reviewed. Its fuller README wrap-up remains to be reconciled. The user confirmed an earlier destroy, then recreated the stack for module 2. Module 2's retries, HTTP timeout, request deadlines and timeout-to-503 mapping are built and unit checked. The deliberate one-millisecond trial returned the expected live 503. Two seconds is restored locally; recovery deployment, HTTP 200 and green e2e tests remain in step 5. Lessons 8–12 remain planned work.

## Next implementation step

Continue lesson 7, module 2, step 5's recovery: the user commits/pushes the two-second source/test restoration, runs apply on the existing stack and confirms HTTP 200 plus green e2e tests. The deployed trial still uses one millisecond until then. Do not destroy between these test deployments or repeat the successful failure check. Progress is recorded in [plan.md](../plan.md); the decision table, notes and user-run cleanup follow in step 6.

For a new session, read the [session handover](../handover.md) for the implementation history, current APIs and checks still awaiting confirmation.

Completion status reflects the checks recorded in the plan. The dev stack is recreated for deployment sessions and destroyed afterward.
