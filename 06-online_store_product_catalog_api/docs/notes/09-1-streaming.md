# Lesson 9 — Real-time data streaming

## Module 1 — Collect and deliver product views

I use Amazon Data Firehose to turn successful product reads into a log in S3. Firehose collects events into batches and writes the files for me. I can check activity shortly after it happens, with a delay while Firehose fills its buffer. I'd consider Kinesis Data Streams if I needed replay, several independent consumers, or custom processing of individual events. The course also compares Managed Service for Apache Flink and Amazon MSK. One Firehose stream covers the collection and delivery I need here. [Course samples](../../../aws-skill-builder/training/aws_developer/09-real_time_data_streaming/sample_code/01-streaming_concepts_and_data_firehose/)

### A product read sends one view

A successful `GET /products/{id}` sends a `product_view` with `event_time`, `event_type`, `product_id`, `request_id`, and `test`. I use the Lambda request ID to match the view to the invocation in CloudWatch. The course tracks users and sessions. My tests mark their API requests with `X-Traffic-Source: e2e`, which becomes `test: true` in the view. [View type](../../golang/internal/activity/activity.go) · [Product handler](../../golang/internal/api/product_handler.go)

My Go handler uses a small `Sender` interface so I can test it with a fake. The Firehose sender marshals one view to JSON, adds a newline, and calls `PutRecord`. The AWS SDK encodes the bytes for me. The course also shows `PutRecordBatch` for a producer that already has several events. A batch request can succeed with individual failures, so I'd check `FailedPutCount` and retry the failed records. My handler has one view at a time. [Go sender](../../golang/internal/activity/firehose.go)

`ACTIVITY_STREAM` enables sending in `get_product`. I give the send up to 500 ms within the existing request deadline. If it fails, I log `product view send failed` and still return the product. I saw why this matters when five sends timed out in the first module 1 end-to-end run. The API tests passed, and a later check found three marked views in S3. The cause of those initial timeouts is still unconfirmed. [Module 1 checks](../plan.md)

### Firehose needs permission and a network route

The `get_product` Lambda can call `firehose:PutRecord` on this stream. I use `lambda:SourceFunctionArn` to limit the permission because other Lambdas share its IAM role. My private subnets also need a Firehose interface endpoint. Private DNS lets the normal SDK endpoint name resolve to the private addresses. [IAM roles](../../terraform/iam.tf) · [VPC endpoints](../../terraform/vpc.tf)

Firehose accepts records directly from the app using **Direct PUT**. It assumes its own delivery role, which can use the private activity bucket and write delivery errors to the `DestinationDelivery` log stream. The CloudWatch log group holds those logs for seven days. The stream encrypts buffered data with an AWS-owned key. I keep this activity bucket separate from the photo bucket so each can have its own access and cleanup rules. [Firehose stream](../../terraform/firehose.tf) · [S3 buckets](../../terraform/s3.tf)

### Reading the files in S3

My `extended_s3` destination writes GZIP-compressed JSON lines under `product-views/YYYY/MM/DD/HH/` in UTC. I chose it in module 1 so I could add a Lambda processor to the same stream in module 2. The S3 delivery hints are 1 MB and 60 seconds. Firehose gives me a record ID when it accepts a CLI test record, then writes files when it delivers a batch. I check multiple files around the request time when looking for several views. [AWS object names](https://docs.aws.amazon.com/firehose/latest/dev/s3-object-name.html)

Firehose adds `.gz` to the compressed object in S3. One browser download had the same suffix and already contained readable JSON. I opened it in a text editor. For a local copy with one JSON record per line, `.jsonl` describes the contents. When I send a raw payload from the CLI, I use `--cli-binary-format raw-in-base64-out`. [CLI delivery check](../plan.md) · [AWS CLI reference](https://docs.aws.amazon.com/cli/latest/reference/firehose/put-record.html)

## Module 2 — Transform records before delivery

Firehose calls `transform_views` synchronously with a batch. In Go, I use `events.KinesisFirehoseEvent` and `events.KinesisFirehoseResponse`. The event types give me each record's data as `[]byte` and handle base64 at the JSON boundary. I return one result with the original record ID for every input in a successful invocation. Firehose uses those IDs to match results to inputs. [Go transform](../../golang/cmd/transform_views/transform.go) · [AWS response contract](https://docs.aws.amazon.com/firehose/latest/dev/data-transformation-status-model.html)

| Result | When I return it | Where the record goes |
|---|---|---|
| `Ok` | A valid product view. I add the product name and category when I find the product. | Firehose delivers a JSON line under `product-views/`. |
| `Dropped` | A view marked `test: true`. The course uses a `test_` user prefix for this. | Firehose counts the record as successfully processed and leaves it out of delivery. |
| `ProcessingFailed` | Invalid JSON or a view missing its event type, product ID, or event time. | Firehose keeps the original bytes with error details under `errors/processing-failed/`. |

I reuse the repository to look up each product ID once per batch, including missing products. A missing product still counts as a view. An actual repository error fails the invocation and lets Firehose handle retries for the batch. The stream uses the default retry count of three. When I add fields, I keep the original fields and use `json.Decoder.UseNumber` to preserve the precision of existing numbers. I tested the result statuses and batch lookups with the in-memory repository and small test doubles. [Transform unit tests](../../golang/cmd/transform_views/transform_test.go) · [AWS failure handling](https://docs.aws.amazon.com/firehose/latest/dev/data-transformation-failure-handling.html)

### The two buffers and the two roles

Firehose first buffers incoming views for the transform. I use the default hints of **1 MB and 60 seconds**. The Terraform provider stores overrides for these hints, so the plan shows `LambdaArn` as the processor parameter. Firehose then buffers the accepted results for S3, using the separate 1 MB and 60-second values in `extended_s3_configuration`. A view can wait through both buffers. The transform buffer size hint can be at most 3 MB, and the synchronous Lambda request and response each have a 6 MB limit. [AWS transformation buffering](https://docs.aws.amazon.com/firehose/latest/dev/data-transformation.html) · [Terraform processor parameters](https://github.com/hashicorp/terraform-provider-aws/blob/v6.66.0/website/docs/r/kinesis_firehose_delivery_stream.html.markdown#parameters-block)

The Firehose delivery role can invoke `transform_views:$LATEST` and read its configuration. The Lambda's own execution role can write CloudWatch logs and call `dynamodb:GetItem` on the products table. I set `PRODUCTS_TABLE` and give the transform a 60-second timeout. It reads directly from DynamoDB and uses Lambda's default networking. Keeping startup in `main.go` and the handler in `transform.go` lets me follow each part on its own. [IAM roles](../../terraform/iam.tf) · [Lambda definition](../../terraform/lambda.tf) · [Go startup](../../golang/cmd/transform_views/main.go)

### One stream per destination

The course shows a separate stream for Redshift, a Lambda that changes purchase records to CSV, and SNS fanout when several streams need the same events. My Go app has product views and one S3 destination, so I keep its JSON-lines format and one Firehose stream. A warehouse or an OpenSearch consumer would give me a reason to revisit the format and routing. [Course samples](../../../aws-skill-builder/training/aws_developer/09-real_time_data_streaming/sample_code/02-data_transformation_and_delivery/)

### My live checks

- **A normal view arrived with product details.** I found `prod_001` with `test: false`, `product_name: Wireless Headphones`, and `category: Electronics`.
- **Test views were left out.** The apply workflow passed both end-to-end tests. I matched five test views to the API logs and Firehose metrics. Their request IDs were absent from the normal S3 files. I used the new stream version because module 1's test views were still in older files.
- **A broken record reached the error prefix.** A missing product URL returns 404 before it sends a view. I used `aws firehose put-record` to send `step-11-broken-record` directly. S3 showed `Lambda.ProcessingFailedStatus`, and decoding `rawData` gave me back the exact text. Firehose fills in the failure type in `errors/!{firehose:error-output-type}/`. [AWS error prefixes](https://docs.aws.amazon.com/firehose/latest/dev/s3-prefixes.html)
- **CloudWatch showed delivery and processing.** I checked successful S3 writes, data freshness, and Lambda invocations during the test window. The oldest-record age reached 125 seconds. I saw five transform invocations with zero invocation errors. A delivery alarm is planned for phase 6. [Full check results](../plan.md) · [AWS Firehose metrics](https://docs.aws.amazon.com/firehose/latest/dev/monitoring-with-cloudwatch-metrics.html)

### Dev cleanup

Direct PUT ingestion rounds each record up to a 5 KB billing increment. The interface endpoint bills per hour in each Availability Zone and for the data processed. I use the **destroy** workflow on `main` when I finish the dev lesson. The activity bucket uses `force_destroy`, so that run removes its delivered objects too. [Firehose pricing](https://aws.amazon.com/firehose/pricing/) · [PrivateLink pricing](https://aws.amazon.com/privatelink/pricing/)
