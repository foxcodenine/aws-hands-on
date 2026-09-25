# products_db.py - listing. scan reads every item in the table; query on the
# category-index GSI reads only the items in that category.
import boto3.dynamodb.conditions


# Retrieve all products from the table
def get_all_products():
    return table.scan()['Items']


# Retrieve products filtered by category using GSI
def get_products_by_category(category):
    # Use GSI query instead of scan for better performance
    return table.query(
        IndexName='category-index',
        KeyConditionExpression=boto3.dynamodb.conditions.Key('category').eq(category)
    ).get('Items')
