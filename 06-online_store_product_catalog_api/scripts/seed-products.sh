#!/usr/bin/env bash
#
# Puts the course's three products into the products table - the same three as
# the in-memory catalog in golang/internal/repository/memory_product_repo.go.
#
# The table goes with every terraform destroy, so run this after every apply.
# Safe to re-run: put-item overwrites a product that's already there.
#
# Usage: ./scripts/seed-products.sh

set -euo pipefail

cd "$(dirname "$0")"

# export AWS_PROFILE=developer
export AWS_REGION=eu-west-1
export AWS_PAGER=""

# The table name comes from Terraform, so it's never typed in twice.
TABLE=$(terraform -chdir=../terraform output -raw products_table)

put_product() {
	aws dynamodb put-item --table-name "$TABLE" --item "$1"
}

# Every value is typed: S is a string, N a number. DynamoDB sends numbers as
# strings, so the price is "199.99" in quotes.
put_product '{
  "id":          {"S": "prod_001"},
  "title":       {"S": "Wireless Headphones"},
  "category":    {"S": "Electronics"},
  "price":       {"N": "199.99"},
  "version":     {"N": "1"},
  "description": {"S": "Over-ear headphones with active noise cancellation"}
}'

put_product '{
  "id":          {"S": "prod_002"},
  "title":       {"S": "USB-C Cable"},
  "category":    {"S": "Electronics"},
  "price":       {"N": "12.99"},
  "version":     {"N": "1"},
  "description": {"S": "Two meter braided charging cable"}
}'

put_product '{
  "id":          {"S": "prod_003"},
  "title":       {"S": "Ceramic Mug"},
  "category":    {"S": "Home"},
  "price":       {"N": "8.49"},
  "version":     {"N": "1"},
  "description": {"S": "Twelve ounce stoneware mug"}
}'

echo "seeded 3 products into $TABLE"
