# Read Valkey's INFO for hit rate, memory, evictions and connections, then judge them against the lesson's targets.
# Uses valkey_client from 02-get_product_with_cache.py.

def get_comprehensive_cache_stats():
    try:
        info = valkey_client.info()
        
        stats = {
            # Performance metrics
            'hits': info.get('keyspace_hits', 0),
            'misses': info.get('keyspace_misses', 0),
            'hit_rate': 0,
            
            # Memory metrics
            'memory_used': info.get('used_memory', 0),
            'memory_used_human': info.get('used_memory_human', '0B'),
            'memory_max': info.get('maxmemory', 0),
            'memory_utilization': 0,
            
            # Eviction metrics
            'evicted_keys': info.get('evicted_keys', 0),
            'expired_keys': info.get('expired_keys', 0),
            
            # Connection metrics
            'connected_clients': info.get('connected_clients', 0),
            'total_connections_received': info.get('total_connections_received', 0),
            
            # Performance metrics
            'instantaneous_ops_per_sec': info.get('instantaneous_ops_per_sec', 0),
            'total_commands_processed': info.get('total_commands_processed', 0)
        }
        
        # Calculate derived metrics
        total_requests = stats['hits'] + stats['misses']
        if total_requests > 0:
            stats['hit_rate'] = (stats['hits'] / total_requests) * 100
        
        if stats['memory_max'] > 0:
            stats['memory_utilization'] = (stats['memory_used'] / stats['memory_max']) * 100
        
        return stats
        
    except redis.RedisError as e:
        print(f"Error getting cache stats: {e}")
        return None

def analyze_cache_performance():
    stats = get_comprehensive_cache_stats()
    if not stats:
        return
    
    print("=== Cache Performance Analysis ===")
    
    # Hit rate analysis
    hit_rate = stats['hit_rate']
    if hit_rate >= 90:
        print(f"Excellent hit rate: {hit_rate:.2f}%")
    elif hit_rate >= 70:
        print(f"Good hit rate: {hit_rate:.2f}% (consider optimizing TTL)")
    else:
        print(f"Poor hit rate: {hit_rate:.2f}% (review caching strategy)")
    
    # Memory utilization analysis
    memory_util = stats['memory_utilization']
    if memory_util >= 80:
        print(f"High memory usage: {memory_util:.1f}% (risk of evictions)")
    elif memory_util >= 60:
        print(f"Moderate memory usage: {memory_util:.1f}%")
    else:
        print(f"Low memory usage: {memory_util:.1f}% (good headroom)")
    
    # Operations analysis
    ops_per_sec = stats['instantaneous_ops_per_sec']
    print(f"Current operations: {ops_per_sec} ops/sec")
    print(f"Total commands: {stats['total_commands_processed']:,}")
    print(f"Connected clients: {stats['connected_clients']}")
    
    # Eviction analysis
    evicted = stats['evicted_keys']
    if evicted > 0:
        print(f"Evicted keys: {evicted:,} (consider increasing memory)")
    
    return stats
