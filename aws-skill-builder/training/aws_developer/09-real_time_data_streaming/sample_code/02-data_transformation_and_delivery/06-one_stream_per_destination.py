# Deliver the same events to two places: one stream into S3 (the data lake) and one into Redshift (staged through S3)
# (uses the firehose client from module 1; the app sends each event to both streams)
# Stream for Amazon S3 as a data lake
firehose.create_delivery_stream(
    DeliveryStreamName='activity-to-datalake',
    DeliveryStreamType='DirectPut',
    S3DestinationConfiguration={
        'RoleARN': 'arn:aws:iam::111122223333:role/firehose-delivery-role',
        'BucketARN': 'arn:aws:s3:::amzn-s3-demo-bucket',
        'Prefix': 'datalake/customer-activity/',
        'CompressionFormat': 'GZIP'
    }
)

# Stream for Redshift analytics
firehose.create_delivery_stream(
    DeliveryStreamName='activity-to-redshift',
    DeliveryStreamType='DirectPut',
    RedshiftDestinationConfiguration={
        'RoleARN': 'arn:aws:iam::111122223333:role/firehose-delivery-role',
        'ClusterJDBCURL': 'jdbc:redshift://cluster.region.redshift.amazonaws.com:5439/database',
        'CopyCommand': {
            'DataTableName': 'customer_activity',
            'CopyOptions': 'JSON \'auto\''
        },
        # Credentials come from AWS Secrets Manager, never hardcoded
        'SecretsManagerConfiguration': {
            'Enabled': True,
            'SecretARN': 'arn:aws:secretsmanager:us-east-1:111122223333:secret:firehose-redshift-credentials'
        },
        'S3Configuration': {
            'RoleARN': 'arn:aws:iam::111122223333:role/firehose-delivery-role',
            'BucketARN': 'arn:aws:s3:::amzn-s3-demo-bucket',
            'Prefix': 'redshift-staging/'
        }
    }
)
