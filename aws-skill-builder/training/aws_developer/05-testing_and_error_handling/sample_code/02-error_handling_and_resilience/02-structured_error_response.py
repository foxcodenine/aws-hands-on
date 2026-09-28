# One error shape for every failure: type, message, timestamp, request id, plus optional details and suggestions
from datetime import datetime, timezone

def create_structured_error_response(error_type, message, details=None, suggestions=None):
    # Create comprehensive error response for API consumers.
    error_response = {
        'error': {
            'type': error_type,
            'message': message,
            'timestamp': datetime.now(timezone.utc).isoformat(),
            'request_id': context.aws_request_id if 'context' in globals() else None
        }
    }
    
    if details:
        error_response['error']['details'] = details
    
    if suggestions:
        error_response['error']['suggestions'] = suggestions
    
    return error_response

# Usage examples for different error scenarios
def handle_product_validation_error(validation_errors):
    # Handle product validation failures with detailed feedback.
    return create_structured_error_response(
        error_type='validation_error',
        message='Product data validation failed',
        details=validation_errors,
        suggestions=[
            'Check that all required fields are provided',
            'Ensure price is a positive number',
            'Verify category is from the allowed list'
        ]
    )

def handle_inventory_insufficient_error(product_id, requested, available):
    # Handle insufficient inventory with helpful guidance.
    return create_structured_error_response(
        error_type='insufficient_inventory',
        message=f'Not enough inventory for product {product_id}',
        details={
            'requested_quantity': requested,
            'available_quantity': available
        },
        suggestions=[
            f'Reduce quantity to {available} or less',
            'Check back later for restocked inventory',
            'Consider similar products in the same category'
        ]
    )
