# Error paths: a missing product, a missing id, and invalid input
class TestProductErrorHandling(unittest.TestCase):
    
    @patch('products_db.get_product')
    def test_get_product_not_found(self, mock_get_product):
        # Test handling of non-existent product requests.
        # Arrange
        mock_get_product.return_value = None
        
        event = {
            'httpMethod': 'GET',
            'pathParameters': {'id': 'nonexistent_product'}
        }
        
        # Act
        from get_product import handler
        response = handler(event, None)
        
        # Assert
        self.assertEqual(response['statusCode'], 404)
        
        body = json.loads(response['body'])
        self.assertIn('error', body)
        self.assertIn('Product not found', body['error'])

    def test_missing_path_parameters(self):
        # Test handling of malformed requests.
        # Arrange
        invalid_event = {
            'httpMethod': 'GET',
            'pathParameters': None  # Missing required parameters
        }
        
        # Act
        from get_product import handler
        response = handler(invalid_event, None)
        
        # Assert
        self.assertEqual(response['statusCode'], 400)
        
        body = json.loads(response['body'])
        self.assertIn('error', body)
        self.assertIn('Product ID required', body['error'])

    @patch('products_db.insert_product')
    def test_insert_product_validation_error(self, mock_insert_product):
        # Test product creation with invalid data.
        # Arrange
        invalid_product = {
            'title': '',  # Empty name should fail validation
            'price': -10,  # Negative price should fail
            'category': 'InvalidCategory'
        }
        
        create_event = {
            'httpMethod': 'POST',
            'body': json.dumps(invalid_product)
        }
        
        # Act
        from insert_product import handler
        response = handler(create_event, None)
        
        # Assert
        self.assertEqual(response['statusCode'], 400)
        
        body = json.loads(response['body'])
        self.assertIn('validation_errors', body)
        
        # Verify database was not called with invalid data
        mock_insert_product.assert_not_called()
