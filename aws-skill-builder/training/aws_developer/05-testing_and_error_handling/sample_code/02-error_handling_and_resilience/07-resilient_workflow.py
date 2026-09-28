# Chain steps with Destinations: each step says where to go on success and on failure
def create_resilient_product_workflow():
    # Create workflow that handles product operations with automatic recovery.
    
    # Step 1: Validate product data
    # On success: Route to inventory update
    # On failure: Route to validation error handler
    
    # Step 2: Update inventory
    # On success: Route to search index update
    # On failure: Route to inventory rollback
    
    # Step 3: Update search index
    # On success: Route to completion notification
    # On failure: Route to search reindex queue
    
    workflow_config = {
        'validate_product': {
            'on_success': 'update_inventory_function',
            'on_failure': 'validation_error_handler',
            'retry_attempts': 0  # Validation errors shouldn't be retried
        },
        'update_inventory': {
            'on_success': 'update_search_index_function',
            'on_failure': 'inventory_rollback_function',
            'retry_attempts': 2
        },
        'update_search_index': {
            'on_success': 'completion_notification_function',
            'on_failure': 'search_reindex_queue',
            'retry_attempts': 3
        }
    }
    
    return workflow_config

# Example: Inventory rollback handler
def inventory_rollback_handler(event, context):
    # Handle inventory update failures by rolling back changes.
    try:
        # Extract original operation details
        original_event = event['requestPayload']
        product_id = original_event['id']
        original_quantity = original_event['original_quantity']
        
        # Rollback inventory change
        rollback_inventory_update(product_id, original_quantity)
        
        # Log rollback for audit trail
        logger.info(f"Rolled back inventory for product {product_id}")
        
        # Notify operations team
        send_rollback_notification(product_id, event['errorMessage'])
        
        return {'statusCode': 200, 'message': 'Rollback completed successfully'}
        
    except Exception as e:
        logger.error(f"Rollback failed for product operation: {str(e)}")
        # Send to manual intervention queue
        raise e
