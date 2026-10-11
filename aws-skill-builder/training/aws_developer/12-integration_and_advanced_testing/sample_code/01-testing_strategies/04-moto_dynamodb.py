# Lesson 1, moto tab: inside @mock_aws every boto3 call is handled locally.
# The code under test uses ordinary boto3 and doesn't know it's a mock.
# moto 5 replaced the per-service decorators with this single mock_aws.
import boto3
from moto import mock_aws
import pytest

@mock_aws
def test_create_product():
    dynamodb = boto3.resource('dynamodb', region_name='us-west-2')
    table = dynamodb.create_table(
        TableName='Products',
        KeySchema=[{'AttributeName': 'id', 'KeyType': 'HASH'}],
        AttributeDefinitions=[{'AttributeName': 'id', 'AttributeType': 'S'}],
        BillingMode='PAY_PER_REQUEST'
    )

    from product_service import create_product

    result = create_product({
        'id': 'prod_123',
        'title': 'Wireless Headphones',
        'price': 199.99
    })

    response = table.get_item(Key={'id': 'prod_123'})
    assert response['Item']['title'] == 'Wireless Headphones'

# Supported services: DynamoDB, Amazon S3, Amazon SQS, Amazon SNS, Lambda, EventBridge, and more
