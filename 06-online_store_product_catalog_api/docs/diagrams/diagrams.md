# Diagram ideas for 06

I want diagrams to help me understand the Go code, AWS resources and how they work together.
This list is based on the eight Lambda entrypoints, shared Go packages, eleven Terraform files,
build script, tests and GitHub Actions workflow reviewed on 2026-10-20.

This is a catalog of ideas, not a requirement to create everything at once.
I will keep the diagrams in Markdown files using Mermaid under `docs/diagrams/`, with a short
explanation for each. SVG exports can be added if I need standalone images.

## Overall architecture and AWS resources

1. **Overall application architecture — resource map.** Client, API Gateway, eight Lambdas,
   DynamoDB, Valkey, S3 and CloudWatch, with arrows showing their connections.

2. **API routes — route tree.** URL paths, HTTP methods and their Lambdas, including the four
   routes sharing `options`.

3. **Private networking — network diagram.** VPC, two private subnets, Lambda network interfaces,
   Valkey and the DynamoDB gateway endpoint.

4. **Security-group traffic — connection diagram.** Lambda outgoing rules, cache incoming rules,
   ports 6379–6380 and automatically allowed replies.

5. **Lambda roles and policies — relationship diagram.** Which functions use each of the five
   roles, their trust policy and their attached permission policies.

6. **Invocation versus resource access — permission diagram.** API Gateway/S3 calling Lambda,
   compared with Lambda accessing DynamoDB/S3. These require different permissions.

## One diagram for each Lambda

I want these to show each handler's own decisions, linking to shared cache and error diagrams
where needed rather than repeating those details in every diagram.

7. **`get_product` — flowchart.** Check the ID, look up the product, then return the product,
   not-found response or an error.

8. **`query_products` — flowchart.** Choose all products or a category; show the difference
   between the table scan and category-index query.

9. **`insert_product` — flowchart.** Decode and validate input, reject a supplied ID, generate
   server fields, save conditionally and invalidate cached lists.

10. **`update_product` — flowchart.** Validate input and version, attempt the update, distinguish
    missing products from version conflicts, then invalidate cached copies.

11. **`options` — sequence diagram.** Browser preflight → API Gateway → Lambda → CORS headers.
    No product lookup is needed.

12. **`upload_url` — flowchart.** Check that the product exists, build its S3 key and return a
    signed upload link with the required Content-Type.

13. **`image_url` — flowchart.** Find the product and saved photo key, then return a signed
    download link or a not-found response.

14. **`process_image` — flowchart.** Read S3 event records, decode and check keys, save photo
    details, invalidate cached copies and return processing errors.

## Shared Go code and behavior

15. **Go package relationships — component diagram.** How `cmd`, `api`, `models`, `repository`,
    `cache`, `storage`, `db` and `logging` fit together. Settings will be added again during lesson 7's rebuild.

16. **[Lambda startup and reuse](./16-lambda-startup-and-reuse.md) — lifecycle diagram.** Environment variables → clients →
    repository/signer → handler → request loop. Separate startup work from work repeated per
    invocation.

17. **Terraform-to-Go configuration — mapping diagram.** Resource names and addresses → Lambda
    environment variables → Go entrypoints → clients and repositories.

18. **Cache-aside reads — flowchart.** Caching disabled, cache hit, miss, unreadable JSON or
    cache error; DynamoDB fallback and saving a temporary copy.

19. **Cache invalidation — sequence diagram.** Which keys inserts, updates and photo updates
    remove. Include what happens when deletion fails and old copies remain until expiry.

20. **Two clients updating one product — sequence diagram.** Both read the same version; one
    update succeeds, while the other gets a conflict instead of overwriting it.

21. **Who sets each product field — data-flow diagram.** Client-supplied fields, server-generated
    ID/version/audit fields, and photo details supplied by the S3 event.

22. **Errors, responses and logs — flowchart.** Validation, missing products, conflicts,
    throttling and other failures becoming HTTP responses and JSON logs, including the request ID.

## Product data and photos

23. **Complete photo journey — sequence diagram.** Request an upload link → upload directly to
    S3 → process the event → update DynamoDB and invalidate cache → request a download link →
    download directly from S3.

24. **Product storage and category index — data relationship diagram.** The product table keyed
    by `id`, its `category-index`, and `image_key` pointing to photo bytes stored separately in S3.

25. **Photo versioning and lifecycle — timeline.** Re-uploading a photo, retaining older
    versions, eligible storage transitions, current-version expiry and old-version cleanup.

26. **Signing the Content-Type header — processing pipeline.** How `addContentTypeStage` and
    `setContentType` restore the header before signing, and why the upload must send the matching
    header.

## Building, deploying and testing

27. **Go source to deployed Lambda — build pipeline.** `cmd/` → Linux `bootstrap` binaries →
    Terraform ZIP files → code hashes → Lambda updates. Clearly show that Terraform packages but
    never compiles.

28. **Terraform resource dependencies — dependency diagram.** Why roles, permissions,
    networking, functions, integrations and notifications depend on one another—not on file order.

29. **Terraform state and locking — sequence diagram.** Local Terraform and GitHub Actions
    sharing the existing S3 state backend and lock file. Distinguish this bucket from the
    product-images bucket.

30. **GitHub Actions workflow — flowchart.** Push → test and plan; manual apply → build, deploy,
    seed and e2e tests; manual destroy. Include the separate OIDC deployment roles.

31. **Three test environments — comparison diagram.** Unit tests with memory implementations
    and fakes, integration tests with DynamoDB Local and Valkey, and e2e tests against the deployed
    API.

## Runtime settings

32. **[Cache-settings refresh](./32-cache-settings-refresh.md) — flowchart and timeline.** First read, five-minute reuse, refresh,
    one-second read limit, defaults and keeping previous settings after failure.

    Loading, refresh, repository support and startup wiring are implemented. The diagram shows the refresher itself; the local build script check and AWS infrastructure remain pending.

## Product-change events

33. **[Product-change events](./33-product-change-events.md) — flowchart.** DynamoDB stream → Pipe → catalog bus, branching to the catch-all rule and CloudWatch Logs, and the planned product-change rule → SNS → email. The logging branch is deployed and checked; the email branch is planned.

## Recommendations networking

34. **[Public and private networking](./34-public-and-private-networking.md) — route tables and subnets.** My Step 11a design shows which subnets use the internet gateway and which keep the VPC’s main route table. The Step 11c example follows a private Fargate task’s request and reply through the NAT gateway and internet gateway.

## Where I want to start

Start with **1 → 5 → 3 → 15**, then work through the eight Lambda diagrams, **7–14**.
The remaining diagrams provide focused explanations when I need them.
