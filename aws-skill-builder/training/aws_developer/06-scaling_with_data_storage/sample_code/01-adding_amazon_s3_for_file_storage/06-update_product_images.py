# After the upload: add the image's URL to the product's image_urls list in DynamoDB
import boto3
import json
import os

# Initialize clients outside handler for reuse
dynamodb = boto3.resource('dynamodb')

def update_product_images(event, context):
    product_table = dynamodb.Table(os.environ['PRODUCT_TABLE'])  # Use environment variable
    
    product_id = event['pathParameters']['id']
    image_key = event['body']['image_key']  # From the upload confirmation
    
    # Construct the public URL for the image
    bucket_name = os.environ['PRODUCT_IMAGE_BUCKET']
    # Use Region-specific endpoint, replace with your preferred Region
    region = boto3.session.Session().region_name
    image_url = f"https://{bucket_name}.s3.{region}.amazonaws.com/{image_key}"
    
    try:
        # Update the product with the new image URL
        response = product_table.update_item(
            Key={'id': product_id},
            UpdateExpression='SET image_urls = list_append(if_not_exists(image_urls, :empty_list), :new_image)',
            ExpressionAttributeValues={
                ':empty_list': [],
                ':new_image': [image_url]
            },
            ReturnValues='UPDATED_NEW'
        )
        
        return {
            'statusCode': 200,
            'body': json.dumps({
                'message': 'Product image updated successfully',
                'image_url': image_url
            })
        }
        
    except Exception as e:
        return {
            'statusCode': 500,
            'body': json.dumps({
                'error': 'Failed to update product',
                'details': str(e)
            })
        }
