# 01 — AWS CLI and Python setup

<!-- --------------------------------------------------------------- -->
## Check the CLI version

Check the AWS CLI is installed and which version.

```bash
aws --version
```
<!-- --------------------------------------------------------------- -->

## Show profile settings

Show the settings and credential source the `developer` profile resolves to.

```bash
aws configure list --profile developer
```
<!-- --------------------------------------------------------------- -->

## Log in

Sign in and get temporary credentials for the `developer` profile.

```bash
aws login --profile developer
export AWS_PROFILE="developer"
```
<!-- --------------------------------------------------------------- -->

## Log out

Sign out and discard those cached credentials.

```bash
aws logout --profile developer
```
<!-- --------------------------------------------------------------- -->

## Check who I am

Show which account and identity the profile is actually using.

```bash
aws sts get-caller-identity --profile developer
```
<!-- --------------------------------------------------------------- -->

## Install python3-venv

One-time system package needed before `venv` works (Ubuntu ships Python without it).

```bash
sudo apt install python3.14-venv
```
<!-- --------------------------------------------------------------- -->

## Create a virtual environment

Create a virtual environment in `.venv` so packages stay out of the system Python.

```bash
python3 -m venv .venv
```
<!-- --------------------------------------------------------------- -->

## Activate the virtual environment

Activate the venv so `pip` installs into it, not the system Python (needed in each new terminal).

```bash
source .venv/bin/activate
```
<!-- --------------------------------------------------------------- -->

## Install boto3

Install boto3, the AWS SDK for Python (run with the venv active).

```bash
pip install boto3
```
<!-- --------------------------------------------------------------- -->

## Install the CRT dependency for boto3

Needed for boto3 to read `aws login` credentials (the `developer` profile); without it, `boto3.client(...)` fails with `MissingDependencyException`.

```bash
pip install "botocore[crt]"
```
<!-- --------------------------------------------------------------- -->

## Install the AWS CDK

Install the AWS CDK globally with npm, which handles Node.js packages and AWS development tools.

```bash
npm install -g aws-cdk
```
<!-- --------------------------------------------------------------- -->

## Check the CDK version

Check the AWS CDK is installed and which version.

```bash
cdk --version
```
<!-- --------------------------------------------------------------- -->

## Install the AWS SDK for JavaScript

Add the SDK for JavaScript v3 to a Node.js project, one package per service (here DynamoDB).

```bash
npm install @aws-sdk/client-dynamodb
```
<!-- --------------------------------------------------------------- -->

## Install the AWS SDK for Go

Add the SDK for Go v2 to a Go module, one module per service (plus `config` to load credentials).

```bash
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/dynamodb
```
<!-- --------------------------------------------------------------- -->

## List your buckets

List the S3 buckets in the current account.

```bash
aws s3 ls
```
<!-- --------------------------------------------------------------- -->

## Save the bucket list to a file

Same listing, saved to `buckets.txt` instead of printed.

```bash
aws s3 ls > buckets.txt
```