# Lesson 1, LocalStack tab: the test's own client points at LocalStack's port
# with dummy credentials.
import boto3

def test_upload_product_image():
    s3_client = boto3.client(
        's3',
        endpoint_url='http://localhost:4566',
        aws_access_key_id='test',
        aws_secret_access_key='test'
    )

    s3_client.create_bucket(Bucket='product-images')

    from image_service import upload_product_image

    result = upload_product_image(
        product_id='prod_123',
        image_data=b'fake_image_data',
        filename='headphones.jpg'
    )

    response = s3_client.get_object(
        Bucket='product-images',
        Key='prod_123/headphones.jpg'
    )
    assert response['Body'].read() == b'fake_image_data'
