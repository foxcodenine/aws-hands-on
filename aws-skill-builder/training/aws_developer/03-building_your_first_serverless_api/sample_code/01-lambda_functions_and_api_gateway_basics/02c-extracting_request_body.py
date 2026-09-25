import json

# The request body contains data for POST and PUT operations.
# Request: POST /products with JSON body

def handler(event, context):
    body = event.get('body')
    if body:
        product_data = json.loads(body)
        name = product_data.get('name')
        price = product_data.get('price')
