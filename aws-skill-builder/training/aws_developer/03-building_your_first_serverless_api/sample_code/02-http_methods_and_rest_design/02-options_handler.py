# Answers the browser's CORS preflight check (an OPTIONS request) before it
# sends the real GET/POST/PUT/DELETE. API Gateway routes OPTIONS here.
def handler(event, context):
    return {
        "statusCode": 200,
        "headers": {
            "Access-Control-Allow-Origin": "*",
            "Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
            "Access-Control-Allow-Headers": "Content-Type, Authorization"
        },
        "body": ""
    }
