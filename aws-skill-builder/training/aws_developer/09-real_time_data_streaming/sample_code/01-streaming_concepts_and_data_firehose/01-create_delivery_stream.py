# Create the customer activity delivery stream: Direct PUT into S3, buffered (5 MB or 300 s, whichever first), GZIP compressed
import boto3

firehose = boto3.client('firehose')

response = firehose.create_delivery_stream(
    DeliveryStreamName='customer-activity-stream',
    DeliveryStreamType='DirectPut',
    S3DestinationConfiguration={
        'RoleARN': 'arn:aws:iam::111122223333:role/firehose-delivery-role',
        'BucketARN': 'arn:aws:s3:::amzn-s3-demo-bucket',
        'Prefix': 'customer-activity/',
        'BufferingHints': {
            'SizeInMBs': 5,
            'IntervalInSeconds': 300
        },
        'CompressionFormat': 'GZIP'
    }
)
