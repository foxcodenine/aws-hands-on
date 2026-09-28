# Destinations (async invocations only): route successes to one queue and failures to another
def configure_lambda_destinations(function_name):
    # Configure Lambda Destinations for success and failure routing.
    lambda_client = boto3.client('lambda')
    
    # Configure destinations for asynchronous invocations
    lambda_client.put_function_event_invoke_config(
        FunctionName=function_name,
        DestinationConfig={
            'OnSuccess': {
                'Destination': 'arn:aws:sqs:us-east-1:123456789012:product-success-queue'
            },
            'OnFailure': {
                'Destination': 'arn:aws:sqs:us-east-1:123456789012:product-failure-queue'
            }
        },
        MaximumRetryAttempts=2,
        MaximumEventAge=3600  # 1 hour
    )

# Example: Processing successful product operations
def process_successful_operations():
    # Process successful product operations for analytics and notifications.
    sqs = boto3.client('sqs')
    success_queue_url = 'https://sqs.us-east-1.amazonaws.com/123456789012/product-success-queue'
    
    response = sqs.receive_message(
        QueueUrl=success_queue_url,
        MaxNumberOfMessages=10
    )
    
    for message in response.get('Messages', []):
        success_event = json.loads(message['Body'])
        
        # Extract operation details
        operation_type = success_event.get('requestContext', {}).get('functionName')
        response_payload = success_event.get('responsePayload', {})
        
        # Update analytics
        update_operation_metrics(operation_type, 'success')
        
        # Send notifications if needed
        if operation_type == 'insert-product':
            notify_inventory_team(response_payload)
        
        # Clean up processed message
        sqs.delete_message(
            QueueUrl=success_queue_url,
            ReceiptHandle=message['ReceiptHandle']
        )
