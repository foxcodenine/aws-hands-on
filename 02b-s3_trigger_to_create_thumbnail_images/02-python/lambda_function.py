import boto3
import os
import sys
import uuid
from urllib.parse import unquote_plus
from PIL import Image
import PIL.Image

# ------------------------------------------------------------------------------
            
s3_client = boto3.client('s3')

# ------------------------------------------------------------------------------
        
# Step: shrink the image in place and write the copy to resized_path.
def resize_image(image_path, resized_path):
  with Image.open(image_path) as image:
    image.thumbnail(tuple(x / 2 for x in image.size))
    image.save(resized_path)

# ------------------------------------------------------------------------------

# Runs once per object in the S3 event.
def lambda_handler(event, context):
  for record in event['Records']:
    # Step 1: read which bucket/key was just uploaded.
    bucket = record['s3']['bucket']['name']
    key = unquote_plus(record['s3']['object']['key'])
    tmpkey = key.replace('/', '')
    download_path = '/tmp/{}{}'.format(uuid.uuid4(), tmpkey)
    upload_path = '/tmp/resized-{}'.format(tmpkey)

    # Step 2: pull the original down to /tmp — Lambda can only write files here.
    s3_client.download_file(bucket, key, download_path)

    # Step 3: resize the local copy.
    resize_image(download_path, upload_path)

    # Step 4: push the resized copy to the paired "-resized" bucket (main.tf's thumbnail bucket).
    s3_client.upload_file(upload_path, '{}-resized'.format(bucket), 'resized-{}'.format(key))


# ------------------------------------------------------------------------------


# cd package && zip -r ../lambda_function.zip . && cd .. && zip lambda_function.zip lambda_function.py