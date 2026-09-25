# Query parameters pass filters and options. Use them for search and listing operations.
# Request: GET /products?category=electronics&limit=10

def handler(event, context):
    query_params = event.get('queryStringParameters') or {}
    category = query_params.get('category')  # Returns "electronics"
    limit = int(query_params.get('limit', '20'))  # Returns 10
