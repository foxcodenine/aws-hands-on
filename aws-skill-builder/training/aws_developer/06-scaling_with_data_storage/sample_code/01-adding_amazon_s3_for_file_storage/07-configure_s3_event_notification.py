# Tell the bucket to invoke a Lambda for every new .jpg under products/
import boto3

def configure_s3_event_notification():
    s3_client = boto3.client('s3')
    product_image_bucket = os.environ['PRODUCT_IMAGE_BUCKET']
    lambda_function_arn = os.environ['LAMBDA_FUNCTION_ARN']
    
    try:
        # Configure S3 to trigger Lambda on object creation
        s3_client.put_bucket_notification_configuration(
            Bucket=product_image_bucket,
            NotificationConfiguration={
                'LambdaConfigurations': [
                    {
                        'Id': 'ProcessProductImageUpload',
                        'LambdaFunctionArn': lambda_function_arn,
                        'Events': ['s3:ObjectCreated:*'],
                        'Filter': {
                            'Key': {
                                'FilterRules': [
                                    {
                                        'Name': 'prefix',
                                        'Value': 'products/'
                                    },
                                    {
                                        'Name': 'suffix',
                                        'Value': '.jpg'
                                    }
                                ]
                            }
                        }
                    }
                ]
            }
        )
        
        print("S3 event notification configured successfully")
        
    except Exception as e:
        print(f"Error configuring S3 events: {e}")
