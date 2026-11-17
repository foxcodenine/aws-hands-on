# Product-change events

I use one catalog event bus with two branches: one keeps events in CloudWatch Logs, and the other will send me an email.

**Status, 2026-11-17:** the stream, Pipe, bus and logging branch are deployed and checked in lesson 8, module 2, Part A. The email branch is planned in steps 4–6.

```mermaid
flowchart TD
    update["Product update<br/>saved in the Products table"]
    stream["DynamoDB stream<br/>Before and after values"]
    pipe["EventBridge Pipe<br/>Forwards the change record"]
    bus["Catalog event bus<br/>aws-hands-on-06-dev-catalog"]

    update --> stream
    stream --> pipe
    pipe --> bus

    subgraph logging["Deployed and checked"]
        log_rule["Catch-all rule"]
        logs["CloudWatch Logs<br/>/aws/events/aws-hands-on-06-dev-catalog"]
        log_rule --> logs
    end

    subgraph notification["Planned: email branch"]
        email_rule["Product-change rule"]
        topic["SNS topic"]
        email["My confirmed email subscription"]
        email_rule -.-> topic
        topic -.-> email
    end

    bus --> log_rule
    bus -.-> email_rule
```

Solid arrows show the deployed flow. Dashed arrows show the planned email flow. Both rules can receive the same event; the email branch extends the existing flow.

## How I read it

- Updating a product saves it in DynamoDB. The stream records the old and new values.
- The Pipe reads the stream record and sends it to the bus with `source = catalog.products` and `detail-type = Product Changed`.
- The catch-all rule sends events to CloudWatch Logs so I can inspect them.
- The planned product-change rule will match those labels and `INSERT` or `MODIFY` records, then send a readable message to SNS. After I confirm the email subscription, SNS can email me.

My Part A check updated `prod_001`: price 199.99 → 189.99 and version 1 → 2. The event in CloudWatch Logs contained the matching product ID and both sets of values.

## Source and plan

- Stream: [dynamodb.tf](../../terraform/dynamodb.tf).
- Connector: [pipes.tf](../../terraform/pipes.tf).
- Bus, catch-all rule and log target: [eventbridge.tf](../../terraform/eventbridge.tf).
- Planned email branch and check results: [lesson 8, module 2](../plan.md#module-2--event-driven-architecture).
- [Diagram index](./diagrams.md).
