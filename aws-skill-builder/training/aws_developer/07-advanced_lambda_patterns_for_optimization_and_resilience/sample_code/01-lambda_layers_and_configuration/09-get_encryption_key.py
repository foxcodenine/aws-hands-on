# Read a SecureString parameter, decrypted
import boto3

def get_encryption_key():
    ssm = boto3.client('ssm')
    
    # Decrypt secure parameter automatically
    response = ssm.get_parameter(
        Name='/store/encryption/data-key',
        WithDecryption=True
    )
    
    return response['Parameter']['Value']
