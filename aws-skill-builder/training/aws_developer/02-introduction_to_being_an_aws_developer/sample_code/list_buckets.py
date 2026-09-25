import boto3
from botocore.exceptions import ClientError, NoCredentialsError, PartialCredentialsError

def list_buckets():
    try:
        s3 = boto3.client("s3")
        paginator = s3.get_paginator("list_buckets")
        for page in paginator.paginate():
            for bucket in page["Buckets"]:
                print(bucket["Name"])
    except NoCredentialsError:
        print("Error: AWS credentials not found. Configure them via environment "
              "variables, ~/.aws/credentials, or an IAM role.")
    except PartialCredentialsError:
        print("Error: Incomplete AWS credentials. Ensure both aws_access_key_id "
              "and aws_secret_access_key are set.")
    except ClientError as e:
        print(f"Error: AWS request failed - {e.response['Error']['Code']}: {e.response['Error']['Message']}")

if __name__ == "__main__":
    list_buckets()