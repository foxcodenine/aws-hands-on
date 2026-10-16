# --- Products table -------------------------------------------------------------------------------

# The course's Products table: id as the partition key, plus a category-index
# GSI so GET /products?category= can Query instead of Scan the whole table.
resource "aws_dynamodb_table" "products" {
  # e.g. aws-hands-on-06-dev-products
  name = "${local.name}-products"

  # on-demand pricing - no read/write capacity to configure
  billing_mode = "PAY_PER_REQUEST"

  # the partition key, matching `dynamodbav:"id"` on models.Product
  hash_key = "id"

  # Only key attributes get declared: id for the table, category for the index.
  # title, price and the rest need no declaring - DynamoDB has no schema beyond
  # its keys.
  attribute {
    name = "id"
    type = "S"
  }

  attribute {
    name = "category"
    type = "S"
  }

  # Used by ProductRepository.GetProductsByCategory. The name must match the
  # categoryIndexName constant in golang/internal/repository/product_repo.go.
  global_secondary_index {
    name = "category-index"

    # ALL copies every attribute into the index, so a query on it returns whole
    # products, not just their keys.
    projection_type = "ALL"

    key_schema {
      attribute_name = "category"
      key_type       = "HASH"
    }
  }
}
