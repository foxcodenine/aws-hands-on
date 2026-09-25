# Optimistic locking: the client sends the version it read, and the update only
# succeeds if the item is still at that version. The lesson presents this for
# production use; its own examples (14, 15) leave versioning out for clarity.


# Update product with optimistic locking using version number
def update_product_with_version(product_id, fields, user_arn, expected_version):
    from datetime import datetime, timezone

    timestamp = datetime.now(timezone.utc).isoformat()
    new_version = expected_version + 1

    update_expression = """SET category = :category,
        title = :title,
        description = :description,
        price = :price,
        updated_at = :updated_at,
        updated_by = :updated_by,
        version = :new_version"""

    expression_attribute_values = {
        ':category': fields['category'],
        ':title': fields['title'],
        ':description': fields['description'],
        ':price': fields['price'],
        ':updated_at': timestamp,
        ':updated_by': user_arn,
        ':new_version': new_version,
        ':expected_version': expected_version
    }

    try:
        response = table.update_item(
            Key={'id': product_id},
            UpdateExpression=update_expression,
            ExpressionAttributeValues=expression_attribute_values,
            ConditionExpression='attribute_exists(id) AND version = :expected_version',
            ReturnValues='ALL_NEW'
        )
        return response['Attributes']
    except ClientError as e:
        if e.response['Error']['Code'] == 'ConditionalCheckFailedException':
            raise ValueError(f"Product was modified by another user. Please refresh and try again.")
        raise
