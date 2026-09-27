# Test single function with event file
sam local invoke GetProductFunction --event events/get-product-event.json

# Start local API Gateway for interactive testing
sam local start-api --port 3000

# Test with curl against local API
curl http://localhost:3000/products/prod_123
