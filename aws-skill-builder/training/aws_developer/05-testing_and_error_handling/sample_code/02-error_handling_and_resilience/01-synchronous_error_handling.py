# Synchronous (API Gateway): catch each kind of error and turn it into the right HTTP response
import json
import logging

logger = logging.getLogger()
logger.setLevel(logging.INFO)

def handler(event, context):
    try:
        # Extract product ID from request
        product_id = event.get('pathParameters', {}).get('id')
        if not product_id:
            return create_error_response(400, 'Product ID required')
        
        # Attempt to retrieve product
        product = get_product_from_database(product_id)
        if not product:
            return create_error_response(404, f'Product {product_id} not found')
        
        return create_success_response(200, product)
        
    except DatabaseConnectionError as e:
        logger.error(f"Database connection failed: {str(e)}")
        return create_error_response(503, 'Service temporarily unavailable. Please try again later.')
        
    except ValidationError as e:
        logger.warning(f"Validation error for product {product_id}: {str(e)}")
        return create_error_response(400, f'Invalid request: {str(e)}')
        
    except Exception as e:
        logger.error(f"Unexpected error processing product {product_id}: {str(e)}")
        return create_error_response(500, 'Internal server error')

def create_error_response(status_code, message):
    # Create standardized error response.
    return {
        'statusCode': status_code,
        'headers': {
            'Content-Type': 'application/json',
            'Access-Control-Allow-Origin': '*'
        },
        'body': json.dumps({
            'error': message,
            'timestamp': context.aws_request_id if 'context' in globals() else None
        })
    }
