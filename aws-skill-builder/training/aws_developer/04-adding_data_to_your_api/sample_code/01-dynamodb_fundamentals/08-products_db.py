# products_db.py - Database operations
#
# Database layer: every DynamoDB call lives here, so the handlers never touch
# boto3. upsert_product is the one from 05-upsert_product.py.
import boto3
import boto3.dynamodb.conditions
import uuid
from decimal import Decimal

table = boto3.resource('dynamodb').Table('Products')


# Retrieve a single product by ID
def get_product(product_id):
    return table.get_item(Key={'id': product_id}).get('Item')


# Create a new product with generated UUID
def insert_product(item, user_arn='unknown'):
    return upsert_product(str(uuid.uuid4()), item, user_arn)


# Update an existing product
def update_product(product_id, item, user_arn='unknown'):
    return upsert_product(product_id, item, user_arn)


# Retrieve all products from the table
def get_all_products():
    return table.scan()['Items']


# Query products by category using GSI
def get_products_by_category(category):
    return table.query(
        IndexName='category-index',
        KeyConditionExpression=boto3.dynamodb.conditions.Key('category').eq(category)
    ).get('Items')
