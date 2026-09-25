import json

# Placeholder data-access functions - a later module fills these in against
# a real database (e.g. DynamoDB) instead of returning nothing.
# ------------------------------------------------------------------------------

def get_product(product_id):
    # Returns product from catalog
    pass

def get_all_products():
    # Returns all products in store
    pass

def get_products_by_category(category):
    # Returns products matching category (Electronics, Home Goods, etc.)
    pass

# The full handler: wraps the data-access call in error handling so a bad
# request or an unexpected failure still returns a proper HTTP response.
# ------------------------------------------------------------------------------

def handler(event, context):
    try:
        product_id = event.get('pathParameters', {}).get('id')
        
        if not product_id:
            return create_response(400, {"error": "Product ID required"})
        
        product = get_product(product_id)
        if not product:
            return create_response(404, {"error": "Product not found"})
        
        return create_response(200, product)
        
    except json.JSONDecodeError:
        return create_response(400, {"error": "Invalid JSON"})
    except Exception as e:
        print(f"Error: {str(e)}")  # Log for debugging
        return create_response(500, {"error": "Internal server error"})
    

# ------------------------------------------------------------------------------

def create_response(status_code, body):
    return {
        'statusCode': status_code,
        'headers': {
            'Content-Type': 'application/json',
            'Access-Control-Allow-Origin': '*',
            'Access-Control-Allow-Methods': 'GET, POST, PUT, DELETE, OPTIONS',
            'Access-Control-Allow-Headers': 'Content-Type'
        },
        'body': json.dumps(body) if body else ''
    }

# ------------------------------------------------------------------------------