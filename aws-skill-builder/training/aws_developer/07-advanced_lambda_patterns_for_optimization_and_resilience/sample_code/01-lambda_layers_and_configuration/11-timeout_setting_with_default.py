# Read a setting from an environment variable, with a default and limits
import os

def get_timeout_setting():
    timeout = os.environ.get('API_TIMEOUT', '30')  # Default 30 seconds
    try:
        return max(1, min(int(timeout), 300))  # Between 1-300 seconds
    except ValueError:
        return 30  # Fallback to default
