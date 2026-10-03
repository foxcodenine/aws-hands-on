# Cache-aside for searches: the search parameters are the cache key, kept for 30 minutes.
# Uses valkey_client from 02-get_product_with_cache.py.

def search_products_with_cache(query, category=None, page=1, limit=20):
    # Create cache key from search parameters
    cache_key = f"search:{query}:{category}:{page}:{limit}"
    
    try:
        # Check cache first
        cached_results = valkey_client.get(cache_key)
        if cached_results:
            print(f"Cache hit for search: {query}")
            return json.loads(cached_results)
        
        # Cache miss - perform search
        print(f"Cache miss for search: {query}")
        results = perform_product_search(query, category, page, limit)
        
        if results:
            # Cache search results for 30 minutes
            valkey_client.setex(cache_key, 1800, json.dumps(results))
        
        return results
        
    except redis.RedisError as e:
        print(f"Valkey error during search: {e}")
        # Fallback to direct search
        return perform_product_search(query, category, page, limit)

def perform_product_search(query, category, page, limit):
    dynamodb = boto3.resource('dynamodb')
    table = dynamodb.Table('Products')
    
    try:
        # Query using the category-index GSI for efficient category-based searches
        response = table.query(
            IndexName='category-index',
            KeyConditionExpression='category = :category',
            FilterExpression='contains(#title, :query)',
            ExpressionAttributeNames={'#title': 'title'},
            ExpressionAttributeValues={
                ':category': category,
                ':query': query
            },
            Limit=limit
        )
        
        return response.get('Items', [])
        
    except ClientError as e:
        print(f"Search error: {e}")
        print("WARNING: Ensure GSI indexes are properly configured")
        return []
