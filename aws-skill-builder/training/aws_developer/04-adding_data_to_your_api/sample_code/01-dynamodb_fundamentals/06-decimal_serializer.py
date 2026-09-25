# Converting Decimal to float for JSON responses: Python's json module can't
# serialize the Decimals DynamoDB returns.
import json
from decimal import Decimal


# Handle Decimal objects in JSON serialization
def decimal_serializer(obj):
    if isinstance(obj, Decimal):
        return float(obj)
    raise TypeError(f"Object of type {type(obj)} is not JSON serializable")


# Use custom serializer when creating JSON responses
response_body = json.dumps(product_data, default=decimal_serializer)
