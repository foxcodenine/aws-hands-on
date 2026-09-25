# products_db.py - the create operation.
import boto3
from datetime import datetime, timezone
from botocore.exceptions import ClientError

table = boto3.resource('dynamodb').Table('Products')


# Insert a new product into DynamoDB. Fails if product ID already exists.
def insert_product(item, user_arn):
    timestamp = datetime.now(timezone.utc).isoformat()

    # Add audit fields
    item['created_at'] = timestamp
    item['created_by'] = user_arn
    item['updated_at'] = timestamp
    item['updated_by'] = user_arn

    try:
        # Use condition to prevent overwriting existing products
        table.put_item(
            Item=item,
            ConditionExpression='attribute_not_exists(id)'
        )
        return item
    except ClientError as e:
        if e.response['Error']['Code'] == 'ConditionalCheckFailedException':
            raise ValueError(f"Product with id {item['id']} already exists")
        raise
