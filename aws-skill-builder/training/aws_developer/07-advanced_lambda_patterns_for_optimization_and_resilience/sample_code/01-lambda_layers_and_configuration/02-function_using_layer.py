# A function importing shared helpers from a layer, as if they were local files
import json
from product_validator import validate_product_data
from database_helper import get_db_connection
from response_formatter import format_api_response

def handler(event, context):
    # Use shared utilities from layers
    if not validate_product_data(event['body']):
        return format_api_response(400, "Invalid product data")
    
    db = get_db_connection()
    # Function-specific logic here
    return format_api_response(200, result)
