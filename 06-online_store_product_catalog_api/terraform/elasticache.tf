# --- Cache ----------------------------------------------------------------------------------------

# ElastiCache Serverless for Valkey: the real cache behind ValkeyCache. No servers
# to size - AWS grows and shrinks it, and bills for what it stores and does.
#
# Billed by the hour from the moment it exists, so destroy straight after each
# session.
resource "aws_elasticache_serverless_cache" "products" {
  # e.g. aws-hands-on-06-dev-cache
  name   = "${local.name}-cache"
  engine = "valkey"

  # The same major version as the Valkey container in the CI tests (valkey:8).
  major_engine_version = "8"

  # Inside the VPC: in both private subnets, behind the cache's security group,
  # which only lets the Lambdas in (vpc.tf).
  subnet_ids         = [for subnet in aws_subnet.private : subnet.id]
  security_group_ids = [aws_security_group.cache.id]

  # Ceilings, so nothing runaway can grow the bill. 06's cache holds a few
  # products, far below either one. Hitting one doesn't break the API: the
  # Lambdas ask DynamoDB instead (step 2c).
  cache_usage_limits {
    # At most 1 GB of data. When full, the cache throws out the least recently
    # used keys that have a TTL - all of 06's keys have one.
    data_storage {
      maximum = 1
      unit    = "GB"
    }

    # At most 1,000 ECPUs a second; above that, the cache slows requests down.
    # An ECPU is ElastiCache's unit of work: a GET or SET of a small value is
    # about one.
    ecpu_per_second {
      maximum = 1000
    }
  }
}

# The cache's address and port, e.g. aws-hands-on-06-dev-cache-xxxx.serverless
# .euw1.cache.amazonaws.com:6379. Written once here; the Lambdas get it as
# CACHE_ENDPOINT (lambda.tf), and the cache_endpoint output shows it.
locals {
  cache_endpoint = "${aws_elasticache_serverless_cache.products.endpoint[0].address}:${aws_elasticache_serverless_cache.products.endpoint[0].port}"
}
