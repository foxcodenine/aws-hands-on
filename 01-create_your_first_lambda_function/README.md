# 01 — Create Your First Lambda Function

In this tutorial I built a simple rectangle area calculator and deployed it to
AWS Lambda.

The function receives:

```json
{"length": 5, "width": 3}
```

It calculates `length × width` and returns an area of `15`. The calculation is
intentionally simple because the purpose of the tutorial is to learn how a
Lambda function is packaged, given permission, deployed, and invoked.

I followed the
[AWS Lambda getting started tutorial](https://docs.aws.amazon.com/lambda/latest/dg/getting-started.html),
which covers Python and Node.js, and then recreated the function in Go.

## The three runtime examples

The same calculation is implemented in three languages so I can compare them:

| Folder | Runtime | What is different? |
|---|---|---|
| `python/` | Python 3.x | AWS runs the source file in a managed runtime |
| `node/` | Node.js | AWS runs the source file; it uses ES module `export` syntax |
| `golang/` | Go with `provided.al2023` | I must compile and package the program myself |

The deployment walkthroughs below use the **Go** version.

## Choose one deployment path

There are two alternative ways to deploy the Go function:

```text
Path A: AWS console    Click through the AWS website
Path B: AWS CLI        Run AWS commands from a terminal
```

Both paths create the same Lambda function, named `myLambdaFunctionGo`. I only
need to follow **one** path. If I complete one path and then try the other, AWS
will report that the function already exists unless I delete it first.

### Path A: deploy through the AWS console

This is the simpler path for a first deployment. The AWS console creates the
Lambda execution role and attaches the basic logging permission for me.

Follow this walkthrough from beginning to end:

1. [`docs/steps/01-deploy-lambda-from-aws-dashboard.md`](./docs/steps/01-deploy-lambda-from-aws-dashboard.md)

That walkthrough covers:

```text
Build the Go program
  → create the Lambda function in the console
  → upload the ZIP file
  → set the handler
  → test the function
```

I do **not** need to run the CLI setup or deployment scripts after completing
this path.

### Path B: deploy through the AWS CLI

This path performs the deployment from a terminal. It exposes the IAM work that
the AWS console handled automatically in Path A.

#### 1. Set up the CLI user

Follow this walkthrough once to create the `developer` IAM user, add it to the
`developers` group, create its access key, and give it the permissions needed
by these tutorials:

1. [`docs/steps/02-create-a-new-user.md`](./docs/steps/02-create-a-new-user.md)

If the IAM words in that walkthrough are confusing, read the unnumbered
reference note:

- [`docs/iam-basics.md`](./docs/iam-basics.md) — users, groups, roles, policies,
  trust policies, and `iam:PassRole` explained using this tutorial

The IAM note is a reference, not another required deployment step.

#### 2. Run the deployment scripts

The scripts use `--profile developer` for their AWS commands. Run them in order
while the current directory is `golang/`, because the build script expects
`main.go` to be in the current directory:

```bash
cd 01-create_your_first_lambda_function/golang

../scripts/01-create-execution-role.sh
../scripts/02-create-lambda-function.sh
../scripts/03-invoke-lambda.sh
```

Each script has one job:

1. [`scripts/01-create-execution-role.sh`](./scripts/01-create-execution-role.sh)
   creates the `lambda-basic-execution` IAM role. Its trust policy allows
   Lambda to assume the role, and `AWSLambdaBasicExecutionRole` allows the
   function to write CloudWatch logs.
2. [`scripts/02-create-lambda-function.sh`](./scripts/02-create-lambda-function.sh)
   compiles the Go program, creates the ZIP file, reads the role ARN, and
   creates the Lambda function.
3. [`scripts/03-invoke-lambda.sh`](./scripts/03-invoke-lambda.sh) sends the test
   JSON payload to the deployed function and prints the result.

## What I learnt

### A Lambda function needs an execution role

Before Lambda can run my function, it needs an IAM execution role. For this
tutorial the role has `AWSLambdaBasicExecutionRole`, which allows the function
to write logs to CloudWatch.

The console path creates this role behind the scenes. The CLI path shows the
individual operations: write the trust policy, create the role, attach the
permissions policy, read the role ARN, and pass that ARN to `create-function`.

### Go needs a custom Lambda package

Python and Node.js can be uploaded as source files because AWS provides managed
runtimes for them. For Go, I compile a Linux executable named `bootstrap`:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap main.go
```

I then place `bootstrap` inside a ZIP file and use the `provided.al2023`
runtime. The architecture is `x86_64`, which matches `GOARCH=amd64`, and the
handler is set to `bootstrap`.

### Runtime context is different in each language

The context object contains information about the Lambda invocation, but each
runtime exposes it differently:

- Python uses `context.log_group_name`.
- Node.js uses `context.logGroupName`.
- Go uses `lambdacontext.FromContext(ctx)`. The Go SDK does not expose the log
  group name there, so this example logs the invoked function ARN instead.

### CLI invocation needs an extra flag

When I pass raw JSON to `aws lambda invoke`, I need:

```bash
--cli-binary-format raw-in-base64-out
```

Without that option, AWS CLI version 2 expects the payload to be base64 encoded.
