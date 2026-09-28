# Different operations get different retry rules: few retries for payments, more for search
class RetryPolicyManager:
    # Manage retry policies for different operation types.
    
    def __init__(self):
        self.policies = {
            'product_lookup': {
                'max_retries': 2,
                'base_delay': 0.5,
                'max_delay': 5,
                'retryable_errors': [DatabaseTimeoutError, ConnectionError]
            },
            'inventory_update': {
                'max_retries': 3,
                'base_delay': 1,
                'max_delay': 30,
                'retryable_errors': [DatabaseTimeoutError, RateLimitError]
            },
            'payment_processing': {
                'max_retries': 1,  # Limited retries for financial operations
                'base_delay': 2,
                'max_delay': 10,
                'retryable_errors': [NetworkTimeoutError]
            },
            'search_index_update': {
                'max_retries': 5,  # Search can tolerate more retries
                'base_delay': 1,
                'max_delay': 60,
                'retryable_errors': [SearchServiceUnavailableError, RateLimitError]
            }
        }
    
    def get_policy(self, operation_type):
        # Get retry policy for specific operation type.
        return self.policies.get(operation_type, self.policies['product_lookup'])
    
    def should_retry(self, operation_type, error, attempt_count):
        # Determine if operation should be retried.
        policy = self.get_policy(operation_type)
        
        if attempt_count >= policy['max_retries']:
            return False
        
        return any(isinstance(error, error_type) for error_type in policy['retryable_errors'])

# Usage in Lambda functions
retry_manager = RetryPolicyManager()

def handler(event, context):
    # Lambda handler with operation-specific retry logic.
    operation_type = event.get('operation_type', 'product_lookup')
    
    for attempt in range(retry_manager.get_policy(operation_type)['max_retries'] + 1):
        try:
            return process_operation(event, operation_type)
            
        except Exception as e:
            if not retry_manager.should_retry(operation_type, e, attempt):
                raise e
            
            # Calculate delay and retry
            policy = retry_manager.get_policy(operation_type)
            delay = min(policy['base_delay'] * (2 ** attempt), policy['max_delay'])
            time.sleep(delay)
