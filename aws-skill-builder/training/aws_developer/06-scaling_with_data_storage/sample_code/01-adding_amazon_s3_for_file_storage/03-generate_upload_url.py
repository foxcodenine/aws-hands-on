# Handler for POST /products/{id}/upload-url: a presigned PUT URL for one product image
import boto3
import json
import os
from botocore.exceptions import ClientError
from botocore.config import Config

# Initialize S3 client outside handler for reuse. The Config below signs presigned
# URLs with your Region's endpoint, which every Region except us-east-1 requires.
s3_client = boto3.client('s3', config=Config(signature_version='s3v4', s3={'addressing_style': 'virtual'}))

def handler(event, context):
    product_image_bucket = os.environ['PRODUCT_IMAGE_BUCKET']  # Use environment variable
    
    # Extract product ID from the request
    product_id = event['pathParameters']['id']
    image_type = event['queryStringParameters'].get('type', 'main')
    
    # Generate unique object key
    object_key = f"products/{product_id}/{image_type}.jpg"
    
    try:
        # Generate presigned URL for PUT operation
        presigned_url = s3_client.generate_presigned_url(
            'put_object',
            Params={
                'Bucket': product_image_bucket,
                'Key': object_key,
                'ContentType': 'image/jpeg'
            },
            ExpiresIn=3600  # URL expires in 1 hour
        )
        
        return {
            'statusCode': 200,
            'headers': {
                'Content-Type': 'application/json',
                'Access-Control-Allow-Origin': '*'
            },
            'body': json.dumps({
                'upload_url': presigned_url,
                'object_key': object_key,
                'expires_in': 3600
            })
        }
        
    except ClientError as e:
        return {
            'statusCode': 500,
            'body': json.dumps({
                'error': 'Failed to generate upload URL',
                'details': str(e)
            })
        }
