# Product-change events

When I change a product’s price, I want a short email telling me **which product changed** and a record showing **exactly what changed**. Both come from the same DynamoDB write. My API saves the product, and AWS handles logging and email in the background.

## How one change reaches two destinations

I follow the arrows from left to right to the catalog event bus. From there, I follow **both branches** for a price change. Each rule decides independently whether the event matches.

```mermaid
flowchart LR
    update["DynamoDB<br/>Product saved"]
    stream["DynamoDB<br/>Streams"]
    pipe["EventBridge<br/>Pipe"]
    bus["EventBridge<br/>Catalog bus"]

    update --> stream
    stream --> pipe
    pipe --> bus

    subgraph logging["Logging branch"]
        log_rule["Match all<br/>events"]
        log_target["Send the<br/>full event"]
        logs["CloudWatch<br/>Logs"]
        log_rule --> log_target
        log_target --> logs
    end

    subgraph notification["Email branch"]
        email_rule["Match creates<br/>and updates"]
        sns_target["Build a short<br/>message"]
        topic["SNS topic"]
        email["My inbox"]
        email_rule --> sns_target
        sns_target --> topic
        topic --> email
    end

    bus --> log_rule
    bus --> email_rule
```

**DynamoDB Streams** records changes to the products table. For an update, the record includes the product before and after the write. For a new product, there’s only a new version.

The **EventBridge Pipe** reads one stream record at a time and forwards it to the **catalog event bus**. The Pipe labels the event with `source = catalog.products` and `detail-type = Product Changed`. The bus checks the event against each rule.

| What happens in DynamoDB | Full event in CloudWatch Logs | Email through Amazon SNS |
| --- | --- | --- |
| I create a product (`INSERT`) | Yes | Yes |
| I change its price or title (`MODIFY`) | Yes | Yes |
| The photo worker saves new photo details (`MODIFY`) | Yes | Yes |
| A product is deleted (`REMOVE`) | Yes | No |

The logging rule accepts every event on the bus. The email rule requires both labels from the Pipe and an `eventName` of `INSERT` or `MODIFY`. A photo upload triggers an email when the worker updates the DynamoDB record.

## What can I learn from the email and the log?

Suppose I change the price of Wireless Headphones. The email rule’s target uses an **input transformer** to take the title from `NewImage.title.S` and the ID from `Keys.id.S`. Amazon Simple Notification Service (SNS) sends the resulting message to my confirmed email subscription.

> Product Wireless Headphones (prod_001) was changed.

A photo update could produce the same message. To see the difference, I look for `prod_001` in the full event in CloudWatch Logs and compare the old and new values.

| Field | Before (`OldImage`) | After (`NewImage`) |
| --- | --- | --- |
| Price | 199.99 | 189.99 |
| Version | 1 | 2 |

In dev, the bus is `aws-hands-on-06-dev-catalog`. CloudWatch Logs keeps the events for seven days in `/aws/events/aws-hands-on-06-dev-catalog`.

## Where do I look if an email is missing?

If I find the event in CloudWatch Logs, I know it reached the bus. I can check whether it matched the email rule, whether EventBridge delivered the message to SNS and whether I confirmed the email subscription.

There are two separate SQS dead-letter queues (DLQs). Each holds failures from a different part of the path.

| Where delivery failed | Queue I check | What it tells me |
| --- | --- | --- |
| Pipe → catalog bus | `catalog_pipe_dlq` | The Pipe couldn’t forward the stream record to the bus. |
| Email rule → SNS topic | `product_changes_dlq` | EventBridge couldn’t publish to SNS. This queue doesn’t track delivery from SNS to my inbox. |

I configured each connection with up to three retries and a one-hour age limit. For the Pipe, AWS handles internal service failures separately from the retry limit for configuration errors.

## Where I can follow the Terraform

A **rule** selects events. Its **target** specifies where to send them. The destination ARN identifies the AWS resource, and `target_id` identifies the connection within the rule. I use `catalog-log` for the log group and `product-changes-sns` for the SNS topic.

- [DynamoDB stream](../../terraform/dynamodb.tf) and [EventBridge Pipe](../../terraform/pipes.tf)
- [Catalog bus, rules, targets and email template](../../terraform/eventbridge.tf)
- [SNS topic, publish permission and subscription](../../terraform/sns.tf) and [SQS dead-letter queues](../../terraform/sqs.tf). Terraform creates the permissions to publish to SNS and send failed events to SQS before it connects the email target.
- [Diagram index](./diagrams.md)
