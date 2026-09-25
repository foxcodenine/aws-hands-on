import json

# In-memory stand-in for a real data source, such as the DynamoDB Products table.
products = {
    "prod_123": {"id": "prod_123", "name": "Wireless Headphones", "price": 199.99},
    "prod_456": {"id": "prod_456", "name": "USB-C Cable", "price": 12.99}
}

# Look up a single product by the "id" path parameter.
# Request: GET /products/prod_123

def handler(event, context):
    product_id = event.get('pathParameters', {}).get('id')
    
    if not product_id:
        return {"statusCode": 400, "body": json.dumps({"error": "Product ID required"})}
    
    product = products.get(product_id)
    if not product:
        return {"statusCode": 404, "body": json.dumps({"error": "Product not found"})}
    
    return {"statusCode": 200, "body": json.dumps(product)}