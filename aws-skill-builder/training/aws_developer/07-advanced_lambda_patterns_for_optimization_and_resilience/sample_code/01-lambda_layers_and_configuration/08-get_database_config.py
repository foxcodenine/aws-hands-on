# Read several standard parameters from Parameter Store in one call
import boto3

def get_database_config():
    ssm = boto3.client('ssm')
    
    # Get multiple parameters at once
    response = ssm.get_parameters(
        Names=[
            '/store/database/host',
            '/store/database/port',
            '/store/database/name'
        ]
    )
    
    config = {}
    for param in response['Parameters']:
        key = param['Name'].split('/')[-1]  # Extract parameter name
        config[key] = param['Value']
    
    return config
