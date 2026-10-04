# Powertools caches a parameter for max_age seconds in a warm execution environment
from aws_lambda_powertools.utilities import parameters

def get_database_host():
    # Cached in memory for 5 minutes (max_age), reducing Parameter Store calls
    return parameters.get_parameter('/store/database/host', max_age=300)
