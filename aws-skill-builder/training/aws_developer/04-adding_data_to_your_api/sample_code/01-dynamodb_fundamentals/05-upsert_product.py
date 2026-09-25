# Converting prices to Decimal for storage. `table` is the Products table from
# 04-dynamodb_connection.py.
from decimal import Decimal


# Create or update a product using UpdateExpression
def upsert_product(product_id, fields, user_arn):
    from datetime import datetime, timezone

    category = fields.get('category') or []
    title = fields.get('title') or ''
    description = fields.get('description') or ''
    # Convert through str: Decimal(0.1) keeps the full binary expansion, which
    # exceeds DynamoDB's 38 significant digit limit for values parsed from JSON
    price = Decimal(str(fields.get('price') or 0))
    timestamp = datetime.now(timezone.utc).isoformat()

    update_expression = """
        SET category = :category,
        title = :title,
        description = :description,
        price = :price,
        updated_at = :updated_at,
        updated_by = :updated_by
    """
    expression_attribute_values = {
        ':category': category,
        ':title': title,
        ':description': description,
        ':price': price,
        ':updated_at': timestamp,
        ':updated_by': user_arn
    }

    # Add created_at and created_by only for new items
    if not table.get_item(Key={'id': product_id}).get('Item'):
        update_expression += ", created_at = :created_at, created_by = :created_by"
        expression_attribute_values[':created_at'] = timestamp
        expression_attribute_values[':created_by'] = user_arn

    # ReturnValues="ALL_NEW" returns the whole item after the update, so the API
    # answers with exactly what DynamoDB stored.
    result = table.update_item(
        Key={'id': product_id},
        UpdateExpression=update_expression,
        ExpressionAttributeValues=expression_attribute_values,
        ReturnValues="ALL_NEW"
    )
    return result['Attributes']
