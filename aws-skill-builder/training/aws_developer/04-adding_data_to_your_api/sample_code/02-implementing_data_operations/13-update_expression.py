# An update expression names only the attributes to change; every other
# attribute on the item stays as it is.
UpdateExpression = "SET title = :title, price = :price"
ExpressionAttributeValues = {
    ':title': 'New Product Title',
    ':price': Decimal('299.99')
}
