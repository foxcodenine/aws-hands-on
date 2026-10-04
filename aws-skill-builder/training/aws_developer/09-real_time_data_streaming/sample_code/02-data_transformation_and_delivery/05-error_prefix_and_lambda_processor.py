# Keys to add to a delivery stream's S3 destination: an S3 prefix for failed records, and the Lambda that transforms records
# (a fragment, not a full script; ProcessingConfiguration only exists on ExtendedS3DestinationConfiguration,
#  not on the S3DestinationConfiguration used in module 1)
# Add error handling to ExtendedS3DestinationConfiguration
'ErrorOutputPrefix': 'errors/',
'ProcessingConfiguration': {
    'Enabled': True,
    'Processors': [
        {
            'Type': 'Lambda',
            'Parameters': [
                {
                    'ParameterName': 'LambdaArn',
                    'ParameterValue': 'arn:aws:lambda:us-east-1:111122223333:function:transform-activity'
                }
            ]
        }
    ]
}
