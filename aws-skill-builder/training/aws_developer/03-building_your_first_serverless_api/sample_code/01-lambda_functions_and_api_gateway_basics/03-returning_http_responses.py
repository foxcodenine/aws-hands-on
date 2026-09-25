# Lambda must return a response object with statusCode, headers, and body. Create a utility function to standardize responses:

import json

# ----------------------------------------------------------------------

def create_response(status_code, body):
    return {
        'statusCode': status_code,
        'headers': {
            'Content-Type': 'application/json',
            'Access-Control-Allow-Origin': '*',
            'Access-Control-Allow-Methods': 'GET, POST, PUT, DELETE, OPTIONS',
            'Access-Control-Allow-Headers': 'Content-Type'
        },
        'body': json.dumps(body) if body else ''
    }

# ----------------------------------------------------------------------

def handler(event, context):
    product = {"id": "prod_123", "name": "Wireless Headphones"}
    return create_response(200, product)

# ----------------------------------------------------------------------