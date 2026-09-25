# response_utils.py - Response formatting
#
# Utility layer: shared by every handler. The lesson shows only the success
# helper; create_error_response, imported in 07-get_product.py, isn't shown.
import json
from decimal import Decimal


# Create standardized success response for API Gateway
def create_success_response(status_code, data):
    return {
        'statusCode': status_code,
        'headers': {
            'Content-Type': 'application/json',
            'Access-Control-Allow-Origin': '*'
        },
        'body': json.dumps(data, default=decimal_serializer)
    }


# Handle Decimal objects in JSON serialization
def decimal_serializer(obj):
    if isinstance(obj, Decimal):
        return float(obj)
    raise TypeError(f"Object of type {type(obj)} is not JSON serializable")
