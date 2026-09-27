# Example API Gateway event structure for product lookup
test_event = {
    'httpMethod': 'GET',
    'pathParameters': {
        'id': 'prod_123'
    },
    'queryStringParameters': None,
    'body': None,
    'headers': {
        'Content-Type': 'application/json'
    }
}
