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
| [Lesson 7 — Runtime settings and resilience](./07-runtime-settings.md) | Runtime settings, SDK retries, time limits and temporary-error responses | Module 2 complete; cleanup explicitly deferred to reuse the stack |

Each summary describes the implementation at that stage. Lesson 4 replaced lesson 3's in-memory catalog and placeholder writes in the deployed API. The in-memory repository remains available for tests.

## Current architecture

- **API Gateway** matches an HTTP method and path to a Lambda.
- **The Lambda entrypoint** prepares the dependencies and starts the handler.
- **The API handler** validates input, calls the repository or photo signer, and builds a response.
- **The repository** reads or writes product data. Its cache wrapper can reuse a copy from Valkey.
- **DynamoDB** stores the products. **S3** stores the photo files.
- **GitHub Actions** checks the code and provides manual deployment and cleanup.

Lesson 7, module 1 is implemented and checked through step 5; its configuration notes are reviewed. Its fuller README wrap-up remains to be reconciled. Module 2's retries, HTTP timeout, request deadlines and timeout-to-503 mapping are built and checked. The user confirmed the deliberate live 503 and recovery HTTP 200/e2e pass. Step 6's README decision table and resilience notes are now written. The current stack remains deployed; cleanup is explicitly deferred for continuation. Lessons 8–12 remain planned work.

## Next implementation step

Explain and agree lesson 8's proposed queue steps. Lesson 7, module 2, step 6 is checked with cleanup explicitly deferred; reuse the current deployed stack. Do not repeat the completed trial or recovery checks. Progress is recorded in [plan.md](../plan.md).

For a new session, read the [session handover](../handover.md) for the implementation history, current APIs and checks still awaiting confirmation.

Completion status reflects the checks recorded in the plan. The default is to destroy the dev stack after a session; the user explicitly chose on 2026-11-10 to keep the current stack for the next lesson, with idle charges continuing.
