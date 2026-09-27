# One place that builds test events, so each test only says what's different
class APIGatewayEventFactory:
    # Factory for creating API Gateway events for testing.
    
    @staticmethod
    def create_get_product_event(product_id, query_params=None):
        # Create event for GET /products/{id} requests.
        return {
            'httpMethod': 'GET',
            'path': f'/products/{product_id}',
            'pathParameters': {'id': product_id},
            'queryStringParameters': query_params,
            'headers': {'Content-Type': 'application/json'},
            'body': None,
            'isBase64Encoded': False
        }
    
    @staticmethod
    def create_post_product_event(product_data):
        # Create event for POST /products requests.
        return {
            'httpMethod': 'POST',
            'path': '/products',
            'pathParameters': None,
            'queryStringParameters': None,
            'headers': {'Content-Type': 'application/json'},
            'body': json.dumps(product_data),
            'isBase64Encoded': False
        }
    
    @staticmethod
    def create_query_products_event(category=None, limit=None):
        # Create event for GET /products with query parameters.
        query_params = {}
        if category:
            query_params['category'] = category
        if limit:
            query_params['limit'] = str(limit)
            
        return {
            'httpMethod': 'GET',
            'path': '/products',
            'pathParameters': None,
            'queryStringParameters': query_params if query_params else None,
            'headers': {'Content-Type': 'application/json'},
            'body': None,
            'isBase64Encoded': False
        }

# Usage in tests
class TestProductAPI(unittest.TestCase):
    def test_get_product_with_factory(self):
        # Test using event factory for cleaner test code.
        event = APIGatewayEventFactory.create_get_product_event('prod_123')
        
        with patch('products_db.get_product') as mock_get:
            mock_get.return_value = {'id': 'prod_123', 'title': 'Test Product'}
            
            from get_product import handler
            response = handler(event, None)
            
            self.assertEqual(response['statusCode'], 200)
