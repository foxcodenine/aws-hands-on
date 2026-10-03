# A presigned GET URL, so a customer can view an image in the private bucket.
# Uses the s3_client from 03-generate_upload_url.py.

def generate_download_url(event, context):
    product_image_bucket = os.environ['PRODUCT_IMAGE_BUCKET']  # Use environment variable
    
    product_id = event['pathParameters']['id']
    image_type = event['queryStringParameters'].get('type', 'main')
    object_key = f"products/{product_id}/{image_type}.jpg"
    
    try:
        # Generate presigned URL for GET operation
        download_url = s3_client.generate_presigned_url(
            'get_object',
            Params={
                'Bucket': product_image_bucket,
                'Key': object_key
            },
            ExpiresIn=3600  # URL expires in 1 hour
        )
        
        return {
            'statusCode': 200,
            'body': json.dumps({
                'download_url': download_url,
                'expires_in': 3600
            })
        }
        
    except ClientError as e:
        return {
            'statusCode': 404,
            'body': json.dumps({
                'error': 'Image not found',
                'details': str(e)
            })
        }
