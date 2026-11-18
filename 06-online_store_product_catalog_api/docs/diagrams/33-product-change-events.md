# Product-change events

I use one catalog event bus with two branches: one keeps events in CloudWatch Logs, and the other will send me an email.

**Status, 2026-11-18:** the stream, Pipe, bus and logging branch are deployed and checked in lesson 8, module 2, Part A. The email branch, including the SNS topic, subscription, product-change rule, delivery DLQ, target and input transformer, is written and plan-checked through 5d. Email-branch deployment, subscription confirmation and live delivery checks remain in step 6.

```mermaid
flowchart TD
    update["Product update<br/>saved in the Products table"]
    stream["DynamoDB stream<br/>Before and after values"]
    pipe["EventBridge Pipe<br/>Forwards the change record"]
    bus["EventBridge event bus — catalog<br/>aws-hands-on-06-dev-catalog"]

    update --> stream
    stream --> pipe
    pipe --> bus

    subgraph logging["Deployed and checked"]
        log_rule["Catch-all rule"]
        log_target["Logging target<br/>target_id: catalog-log"]
        logs["CloudWatch Logs<br/>/aws/events/aws-hands-on-06-dev-catalog"]
        log_rule --> log_target
        log_target --> logs
    end

    subgraph notification["Email branch: not yet deployed"]
        email_rule["Product-change rule"]
        sns_target["SNS target<br/>target_id: product-changes-sns<br/>Retries and delivery DLQ configured"]
        topic["SNS topic"]
        email["My email subscription<br/>Confirmation required after deployment"]
        email_rule -.-> sns_target
        sns_target -.-> topic
        topic -.-> email
    end

    bus --> log_rule
    bus -.-> email_rule
```

Solid arrows show the deployed flow. Dashed arrows show the email flow awaiting deployment. Both rules can receive the same event; the email branch extends the existing flow.

## How I read it

- Updating a product saves it in DynamoDB. The stream records the old and new values.
- The Pipe reads the stream record and sends it to the bus with `source = catalog.products` and `detail-type = Product Changed`.
- The Pipe and event bus are separate resources within Amazon EventBridge. The Pipe forwards records from the stream; the bus checks its rules to route the resulting events.
- Each rule selects events. Its target identifies the destination using an ARN. The target's `target_id` identifies that connection within the rule.
- The catch-all rule's logging target sends the full events to CloudWatch Logs so I can inspect them.
- The product-change rule matches those labels and `INSERT` or `MODIFY` records. Its SNS target connects the rule to the topic and configures three retries, a one-hour event-age limit and the separate delivery DLQ. The target waits for the SNS publish and DLQ send policies.
- Step 5d's input transformer extracts the product title and ID to build a message such as "Product Wireless Headphones (prod_001) was changed." After deployment in step 6 and confirmation of the subscription, SNS can email me. The logging target continues receiving the full event.

My Part A check updated `prod_001`: price 199.99 → 189.99 and version 1 → 2. The event in CloudWatch Logs contained the matching product ID and both sets of values.

## Source and plan

- Stream: [dynamodb.tf](../../terraform/dynamodb.tf).
- Connector: [pipes.tf](../../terraform/pipes.tf).
- Bus, rules and targets: [eventbridge.tf](../../terraform/eventbridge.tf).
- SNS topic, publish permission and email subscription: [sns.tf](../../terraform/sns.tf).
- Pipe and SNS delivery DLQs: [sqs.tf](../../terraform/sqs.tf).
- Email-branch steps and check results: [lesson 8, module 2](../plan.md#module-2--event-driven-architecture).
- [Diagram index](./diagrams.md).
