# Read failed events from the DLQ, retry the ones worth retrying, log the rest for investigation
def process_dead_letter_queue_messages():
    # Process and analyze messages from dead-letter queue.
    sqs = boto3.client('sqs')
    dlq_url = 'https://sqs.us-east-1.amazonaws.com/123456789012/product-api-dlq'
    
    while True:
        # Receive messages from DLQ
        response = sqs.receive_message(
            QueueUrl=dlq_url,
            MaxNumberOfMessages=10,
            WaitTimeSeconds=20,
            MessageAttributeNames=['All']
        )
        
        messages = response.get('Messages', [])
        if not messages:
            break
        
        for message in messages:
            try:
                # Parse failed Lambda invocation
                failed_event = json.loads(message['Body'])
                
                # Analyze failure reason
                failure_analysis = analyze_failure(failed_event)
                
                # Attempt reprocessing if appropriate
                if failure_analysis['retryable']:
                    success = retry_failed_operation(failed_event)
                    if success:
                        # Delete message from DLQ after successful retry
                        sqs.delete_message(
                            QueueUrl=dlq_url,
                            ReceiptHandle=message['ReceiptHandle']
                        )
                        continue
                
                # Log failure for investigation
                log_failure_for_investigation(failed_event, failure_analysis)
                
                # Move to permanent failure queue or delete based on policy
                handle_permanent_failure(message, failed_event)
                
            except Exception as e:
                logger.error(f"Error processing DLQ message: {str(e)}")
                # Leave message in DLQ for manual investigation

def analyze_failure(failed_event):
    # Analyze failed event to determine if retry is appropriate.
    error_message = failed_event.get('errorMessage', '')
    
    # Classify error types
    if 'timeout' in error_message.lower():
        return {'retryable': True, 'reason': 'timeout', 'delay': 300}
    
    elif 'rate limit' in error_message.lower():
        return {'retryable': True, 'reason': 'rate_limit', 'delay': 600}
    
    elif 'validation' in error_message.lower():
        return {'retryable': False, 'reason': 'validation_error'}
    
    elif 'not found' in error_message.lower():
        return {'retryable': False, 'reason': 'resource_not_found'}
    
    else:
        return {'retryable': True, 'reason': 'unknown', 'delay': 900}
