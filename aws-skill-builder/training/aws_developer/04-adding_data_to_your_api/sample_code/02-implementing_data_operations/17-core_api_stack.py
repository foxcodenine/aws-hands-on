# core_api_stack.py - excerpt from inside the CDK stack's __init__: the
# Products table, and the Lambdas with the DynamoDB access each one needs.
#
#   grant_read_data       - get_item, query, scan
#   grant_read_write_data - also put_item, update_item, delete_item

# DynamoDB table for the product catalog
products_table = aws_dynamodb.Table(self, "ProductsTable",
    table_name="Products",
    partition_key=aws_dynamodb.Attribute(name="id", type=aws_dynamodb.AttributeType.STRING),
    billing_mode=aws_dynamodb.BillingMode.PAY_PER_REQUEST
)

# Secondary index for the category queries in products_db.py
products_table.add_global_secondary_index(
    index_name="category-index",
    partition_key=aws_dynamodb.Attribute(name="category", type=aws_dynamodb.AttributeType.STRING)
)

# Define Lambda configuration
lambda_runtime = aws_lambda.Runtime.PYTHON_3_13
code_location = "lambda_code"  # Directory containing Lambda handler files

# Create Lambda function for product retrieval
self.get_product = aws_lambda.Function(self, "GetProduct",
    runtime=lambda_runtime,
    handler="get_product.handler",
    code=aws_lambda.Code.from_asset(code_location)
)
products_table.grant_read_data(self.get_product)

# Create Lambda function for product creation
self.insert_product = aws_lambda.Function(self, "InsertProduct",
    runtime=lambda_runtime,
    handler="insert_product.handler",
    code=aws_lambda.Code.from_asset(code_location)
)
products_table.grant_read_write_data(self.insert_product)

# Create Lambda function for product updates
self.update_product = aws_lambda.Function(self, "UpdateProduct",
    runtime=lambda_runtime,
    handler="update_product.handler",
    code=aws_lambda.Code.from_asset(code_location)
)
products_table.grant_read_write_data(self.update_product)
