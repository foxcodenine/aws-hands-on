# Path parameters capture values from the URL. Use them for resource identifiers.
# Request: GET /products/prod_123

def handler(event, context):
    path_params = event.get('pathParameters') or {}
    product_id = path_params.get('id')  # Returns "prod_123"
