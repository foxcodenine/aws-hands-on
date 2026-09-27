# Happy path: patch the database functions, call the handler, check the response
import unittest
import json
from unittest.mock import patch, MagicMock

class TestGetProduct(unittest.TestCase):
    def setUp(self):
        # Set up test fixtures before each test method.
        self.sample_product = {
            'id': 'prod_123',
            'title': 'Wireless Headphones',
            'price': 199.99,
            'category': 'Electronics',
            'inventory_count': 50
        }
        
        self.valid_event = {
            'httpMethod': 'GET',
            'pathParameters': {'id': 'prod_123'},
            'queryStringParameters': None,
            'body': None
        }

    @patch('products_db.get_product')
    def test_get_product_success(self, mock_get_product):
        # Test successful product retrieval.
        # Arrange
        mock_get_product.return_value = self.sample_product
        
        # Act
        from get_product import handler
        response = handler(self.valid_event, None)
        
        # Assert
        self.assertEqual(response['statusCode'], 200)
        
        body = json.loads(response['body'])
        self.assertEqual(body['id'], 'prod_123')
        self.assertEqual(body['title'], 'Wireless Headphones')
        
        # Verify database was called correctly
        mock_get_product.assert_called_once_with('prod_123')

    @patch('products_db.insert_product')
    def test_insert_product_success(self, mock_insert_product):
        # Test successful product creation.
        # Arrange
        new_product_data = {
            'title': 'Gaming Mouse',
            'price': 79.99,
            'category': 'Electronics'
        }
        
        mock_insert_product.return_value = {
            'id': 'prod_456',
            **new_product_data
        }
        
        create_event = {
            'httpMethod': 'POST',
            'body': json.dumps(new_product_data)
        }
        
        # Act
        from insert_product import handler
        response = handler(create_event, None)
        
        # Assert
        self.assertEqual(response['statusCode'], 201)
        
        body = json.loads(response['body'])
        self.assertEqual(body['title'], 'Gaming Mouse')
        self.assertIn('id', body)
