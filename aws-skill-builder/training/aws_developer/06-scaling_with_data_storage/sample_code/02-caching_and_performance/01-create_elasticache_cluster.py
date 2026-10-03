# Create a one-node ElastiCache cluster (Valkey by default) in your own subnets and security group
import boto3

def create_elasticache_cluster(engine='valkey'):
    elasticache_client = boto3.client('elasticache')
    
    # Engine options: 'valkey', 'redis', 'memcached'
    port = 6379 if engine in ['valkey', 'redis'] else 11211
    
    # COST WARNING: ElastiCache instances incur costs while running.
    # If this is for testing only, remove the instance when not in use.
    
    try:
        response = elasticache_client.create_cache_cluster(
            CacheClusterId=f'online-store-{engine}-cache',
            CacheNodeType='cache.t3.micro',  # Start small - can scale up later
            Engine=engine,
            NumCacheNodes=1,
            Port=port,
            CacheSubnetGroupName='your-subnet-group',
            SecurityGroupIds=['your-security-group-id']
        )
        
        print(f"ElastiCache {engine} cluster created successfully")
        
        # Return appropriate endpoint based on engine
        if engine == 'memcached':
            return response['CacheCluster']['ConfigurationEndpoint']['Address']
        else:
            # Node endpoints populate once the cluster status is 'available'
            return response['CacheCluster']['CacheNodes'][0]['Endpoint']['Address']
        
    except Exception as e:
        print(f"Error creating {engine} cluster: {e}")
        return None
