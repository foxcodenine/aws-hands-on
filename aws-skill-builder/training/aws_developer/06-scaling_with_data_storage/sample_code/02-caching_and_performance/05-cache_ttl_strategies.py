# A different TTL for each kind of data. Uses valkey_client from 02-get_product_with_cache.py.

# TTL strategies for different data types
CACHE_TTL = {
    'product_details': 3600,      # 1 hour - products change infrequently
    'search_results': 1800,       # 30 minutes - balance freshness and performance
    'category_lists': 7200,       # 2 hours - categories change rarely
    'inventory_counts': 300,      # 5 minutes - inventory changes frequently
    'user_sessions': 86400,       # 24 hours - maintain user state
    'popular_products': 3600      # 1 hour - trending items change moderately
}

def cache_with_appropriate_ttl(key, data, data_type):
    ttl = CACHE_TTL.get(data_type, 3600)  # Default to 1 hour
    
    try:
        valkey_client.setex(key, ttl, json.dumps(data))
        print(f"Cached {key} with TTL {ttl} seconds")
    except redis.RedisError as e:
        print(f"Caching error: {e}")
