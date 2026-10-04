# aws-skill-builder

My notes and the courses' own sample code from [AWS Skill Builder](https://skillbuilder.aws/learn), kept to read, not to run. My real implementation of the AWS Developer plan, in Go and Terraform, is [`06-online_store_product_catalog_api`](../06-online_store_product_catalog_api/).

## Layout

- `docs/notes/` — setup notes: AWS CLI, Python venv, and the SDK installs
- `training/<learning_plan>/` — one folder per learning plan, each holding its courses numbered in the order I started them

## Courses

| Learning plan | # | Course | What I built |
|---|---|--------|--------------|
| AWS Developer | 01 | [Introduction to AWS Developer Learning Plan](./training/aws_developer/01-introduction_to_aws_developer_learning_plan/) | Five DynamoDB tables and an S3 bucket, created with the CLI (`scripts/`) and then adopted into Terraform (`terraform/`). Table diagram in `docs/table-schemas.svg`. Destroyed on 2026-09-24; the code stays as notes, and 06 rebuilds each resource when a lesson needs it |
| AWS Developer | 02 | [Introduction to Being an AWS Developer](./training/aws_developer/02-introduction_to_being_an_aws_developer/) | A boto3 script (`sample_code/list_buckets.py`) that lists S3 buckets with error handling for missing/partial credentials and AWS client errors |
| AWS Developer | 03 | [Building Your First Serverless API](./training/aws_developer/03-building_your_first_serverless_api/) | Done. The course's code for its three modules in `sample_code/`: Lambda handlers (path, query and body data, responses, error handling), REST and CORS (the OPTIONS handler), and the CDK project it deploys. Built for real in [06](../06-online_store_product_catalog_api/) |
| AWS Developer | 04 | [Adding Data to Your API](./training/aws_developer/04-adding_data_to_your_api/) | Done. The course's code for its two modules in `sample_code/`: DynamoDB fundamentals (table design, boto3, the three layers) and data operations (Pydantic validation, create, read, update, optimistic locking, the CDK grants). Built for real in [06](../06-online_store_product_catalog_api/) |
| AWS Developer | 05 | [Testing and Error Handling](./training/aws_developer/05-testing_and_error_handling/) | Done on Skill Builder. The course's code for its two modules in `sample_code/`: unit testing (test events, pytest and unittest.mock handler tests, an event factory, moto for DynamoDB, SAM CLI) and error handling (structured error responses, dead-letter queues, Lambda Destinations, backoff with jitter, circuit breakers). Built in [06](../06-online_store_product_catalog_api/), lesson 5 |
| AWS Developer | 06 | [Scaling with Data Storage](./training/aws_developer/06-scaling_with_data_storage/) | In progress. Module 1's code in `sample_code/`: Amazon S3 for product images (the bucket with versioning and a public access block, the Lambda's S3 policy, presigned upload and download URLs, image URLs on the product, an S3 event trigger, a lifecycle policy). Module 2's code: caching with ElastiCache for Valkey (creating the cluster, cache-aside for products and searches, invalidation on update, TTLs per data type, hit rate and memory stats) |
| AWS Developer | 07 | [Advanced Lambda Patterns for Optimization and Resilience](./training/aws_developer/07-advanced_lambda_patterns_for_optimization_and_resilience/) | In progress. Module 1's code in `sample_code/`: Lambda layers (the layer's folder layout, packaging, publishing a version, rolling back) and configuration (Parameter Store, standard and secure parameters, cached with a TTL, settings with defaults). Module 2's code: resilience (a circuit breaker, retry with exponential backoff and jitter, three jitter styles, graceful degradation, both combined per service) |
| AWS Developer | 08 | [Adding Asynchronous Processing](./training/aws_developer/08-adding_asynchronous_processing/) | In progress. Module 1's code in `sample_code/`: SQS and SNS (an order queue with a dead-letter queue, a Lambda consumer, queue metrics, notification topics, publishing with per-protocol messages, filter policies, an order workflow with rollback, the SQS and SNS triggers). Module 2's code: EventBridge (custom event buses, publishing events, rules and targets with input transformers, event patterns, event handlers, retry policies and a dead-letter queue on a target) |
| AWS Developer | 09 | [Real-time Data Streaming](./training/aws_developer/09-real_time_data_streaming/) | In progress. Module 1's code in `sample_code/`: Amazon Data Firehose (a Direct PUT delivery stream into S3 with buffering and GZIP, sending one event as a JSON line, sending a batch and checking for failed records). Module 2's code: Lambda transformation (the record-in, record-out contract, enrichment from DynamoDB, filtering with Dropped and ProcessingFailed, CSV for Redshift), an error output prefix, one stream per destination (S3 and Redshift), and SNS fanout |

## Working in a lesson

Run `source scripts/00-env.sh` in each new terminal first. It sets the `developer` profile and the Region.
