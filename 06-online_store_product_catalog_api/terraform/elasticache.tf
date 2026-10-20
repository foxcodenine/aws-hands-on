# --- Cache ----------------------------------------------------------------------------------------

# Shared Valkey cache used by the Lambdas.
# AWS manages the servers and adjusts capacity automatically.
# Destroy after each dev session: storage is billed even when the cache is idle.
resource "aws_elasticache_serverless_cache" "products" {
  # e.g. aws-hands-on-06-dev-cache
  name   = "${local.name}-cache"
  engine = "valkey"

  # The same major version as the Valkey container in the CI tests (valkey:8).
  major_engine_version = "8"

  # Use both private subnets created in vpc.tf.
  subnet_ids = [for subnet in aws_subnet.private : subnet.id]

  # Attach the cache security group, whose rules allow only Lambda connections.
  security_group_ids = [aws_security_group.cache.id]

  # Limit storage and processing usage to help control cache costs.
  cache_usage_limits {
    # Store up to 1 GB. When full, remove the least recently used entries
    # that have an expiry time (TTL).
    data_storage {
      maximum = 1
      unit    = "GB"
    }

    # ECPUs measure the work needed to process cache requests.
    # Limit usage to 1,000 per second; extra requests may be delayed or rejected.
    ecpu_per_second {
      maximum = 1000
    }
  }
}

# Build the cache connection address as "hostname:port".
# lambda.tf passes it to the Lambdas as CACHE_ENDPOINT; outputs.tf displays it.
locals {
  cache_endpoint = "${aws_elasticache_serverless_cache.products.endpoint[0].address}:${aws_elasticache_serverless_cache.products.endpoint[0].port}"
}
