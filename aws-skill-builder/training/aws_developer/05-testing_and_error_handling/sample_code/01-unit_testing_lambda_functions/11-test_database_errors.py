# Simulate AWS failures: a connection error, and an empty table
class TestDatabaseErrorHandling(unittest.TestCase):
    
    @patch('boto3.resource')
    def test_dynamodb_connection_error(self, mock_boto3):
        # Test handling of DynamoDB connection failures.
        # Simulate connection error
        mock_boto3.side_effect = Exception("Unable to connect to DynamoDB")
        
        from products_db import get_product
        
        with self.assertRaises(Exception) as context:
            get_product('prod_123')
        
        self.assertIn("Unable to connect", str(context.exception))
    
    @mock_aws
    def test_item_not_found_handling(self):
        # Test graceful handling of missing items.
        # Set up empty table
        dynamodb = boto3.resource('dynamodb', region_name='us-east-1')
        table = dynamodb.create_table(
            TableName='Products',
            KeySchema=[{'AttributeName': 'id', 'KeyType': 'HASH'}],
            AttributeDefinitions=[{'AttributeName': 'id', 'AttributeType': 'S'}],
            BillingMode='PAY_PER_REQUEST'
        )
        
        from products_db import get_product
        
        # Test that missing item returns None instead of raising exception
        result = get_product('nonexistent_product')
        self.assertIsNone(result)
