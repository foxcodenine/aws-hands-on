# Runs once when the Lambda function cold-starts, then gets reused across
# invocations - in a Lambda, these lines sit outside the handler.
import boto3

# Initialize DynamoDB resource
dynamodb = boto3.resource('dynamodb')

# Get reference to Products table
table = dynamodb.Table('Products')
