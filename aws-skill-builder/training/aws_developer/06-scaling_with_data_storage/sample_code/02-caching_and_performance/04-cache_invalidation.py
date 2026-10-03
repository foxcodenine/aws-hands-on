# On every product update: write DynamoDB, then delete the product's cache key and the cached searches.
# Uses valkey_client from 02-get_product_with_cache.py.

def update_product_with_cache_invalidation(product_id, updates):
    dynamodb = boto3.resource('dynamodb')
    table = dynamodb.Table('Products')
    
    try:
        # Update product in DynamoDB
        response = table.update_item(
            Key={'id': product_id},
            UpdateExpression='SET #title = :title, #price = :price, #description = :description',
            ExpressionAttributeNames={
                '#title': 'title',
                '#price': 'price',
                '#description': 'description'
            },
            ExpressionAttributeValues={
                ':title': updates['title'],
                ':price': updates['price'],
                ':description': updates['description']
            },
            ReturnValues='ALL_NEW'
        )
        
        # Invalidate related cache entries
        invalidate_product_cache(product_id, updates.get('category'))
        
        return response['Attributes']
        
    except ClientError as e:
        print(f"Update error: {e}")
        return None

def invalidate_product_cache(product_id, category=None):
    try:
        # Remove specific product from cache
        product_cache_key = f"product:{product_id}"
        valkey_client.delete(product_cache_key)
        
        # Invalidate search results that might include this product
        if category:
            # Remove category-specific searches
            pattern = f"search:*:{category}:*"
            for key in valkey_client.scan_iter(match=pattern):
                valkey_client.delete(key)
        
        # Remove general search results
        pattern = "search:*"
        for key in valkey_client.scan_iter(match=pattern):
            valkey_client.delete(key)
            
        print(f"Cache invalidated for product {product_id}")
        
    except redis.RedisError as e:
        print(f"Cache invalidation error: {e}")
