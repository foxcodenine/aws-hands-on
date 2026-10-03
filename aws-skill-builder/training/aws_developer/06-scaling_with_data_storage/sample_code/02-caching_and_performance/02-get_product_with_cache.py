# Cache-aside for one product: check Valkey, on a miss read DynamoDB and cache it for an hour
import redis
import json
import boto3
from botocore.exceptions import ClientError

# Initialize Valkey connection (Redis-compatible)
valkey_client = redis.Redis(
    host='your-elasticache-endpoint.cache.amazonaws.com',
    port=6379,
    decode_responses=True,
    socket_connect_timeout=5,
    socket_timeout=5
)

def get_product_with_cache(product_id):
    cache_key = f"product:{product_id}"
    
    try:
        # Try cache first
        cached_product = valkey_client.get(cache_key)
        if cached_product:
            print(f"Cache hit for product {product_id}")
            return json.loads(cached_product)
        
        # Cache miss - get from DynamoDB
        print(f"Cache miss for product {product_id}")
        product = get_product_from_dynamodb(product_id)
        
        if product:
            # Store in cache with 1 hour TTL
            valkey_client.setex(cache_key, 3600, json.dumps(product))
        
        return product
        
    except redis.RedisError as e:
        print(f"Valkey error: {e}")
        # Fallback to database if cache fails
        return get_product_from_dynamodb(product_id)

def get_product_from_dynamodb(product_id):
    dynamodb = boto3.resource('dynamodb')
    table = dynamodb.Table('Products')
    
    try:
        response = table.get_item(Key={'id': product_id})
        return response.get('Item')
    except ClientError as e:
        print(f"DynamoDB error: {e}")
        return None
