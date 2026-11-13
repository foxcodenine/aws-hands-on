# --- Products table -------------------------------------------------------------------------------

# Store products by id, with a separate index for category searches.
resource "aws_dynamodb_table" "products" {
  # e.g. aws-hands-on-06-dev-products
  name = "${local.name}-products"

  # Pay for reads and writes as used, without setting capacity in advance.
  billing_mode = "PAY_PER_REQUEST"

  # Use id as the partition key (this table's primary key).
  # It matches the dynamodbav:"id" tag on models.Product.
  hash_key = "id"

  # Record product changes with the values before and after each change.
  stream_enabled   = true
  stream_view_type = "NEW_AND_OLD_IMAGES"

  # Declare only the key fields: id for the table, category for the index.
  # Other fields, such as title and price, need no declaration here.
  # S means string.
  attribute {
    name = "id"
    type = "S"
  }

  attribute {
    name = "category"
    type = "S"
  }

  # Find products by category without reading the whole table.
  # Used by ProductRepository.GetProductsByCategory.
  global_secondary_index {
    # Must match categoryIndexName in golang/internal/repository/product_repo.go.
    name = "category-index"

    # Copy all product fields into the index so queries return whole products.
    projection_type = "ALL"

    # Use category as this index's partition key (HASH).
    key_schema {
      attribute_name = "category"
      key_type       = "HASH"
    }
  }
}
