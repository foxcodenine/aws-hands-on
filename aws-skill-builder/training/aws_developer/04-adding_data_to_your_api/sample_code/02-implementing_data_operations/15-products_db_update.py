# products_db.py - the update operation. Insert (08) fails if the id exists;
# update fails if it doesn't - so neither can do the other's job by accident.


# Update an existing product. Fails if product doesn't exist.
def update_product(product_id, fields, user_arn):
    from datetime import datetime, timezone

    # Fields are already validated by Pydantic before reaching this function
    timestamp = datetime.now(timezone.utc).isoformat()

    update_expression = """SET category = :category,
        title = :title,
        description = :description,
        price = :price,
        updated_at = :updated_at,
        updated_by = :updated_by"""

    expression_attribute_values = {
        ':category': fields['category'],
        ':title': fields['title'],
        ':description': fields['description'],
        ':price': fields['price'],
        ':updated_at': timestamp,
        ':updated_by': user_arn
    }

    try:
        # Use condition to ensure product exists before updating
        response = table.update_item(
            Key={'id': product_id},
            UpdateExpression=update_expression,
            ExpressionAttributeValues=expression_attribute_values,
            ConditionExpression='attribute_exists(id)',
            ReturnValues='ALL_NEW'
        )
        return response['Attributes']
    except ClientError as e:
        if e.response['Error']['Code'] == 'ConditionalCheckFailedException':
            raise ValueError(f"Product with id {product_id} does not exist")
        raise
