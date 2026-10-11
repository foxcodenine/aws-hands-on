# Lesson 2: after a stack update, wait for CloudFormation, then check the
# critical paths still work. A pattern: can_authenticate_user,
# database_schema_valid and existing_data_accessible are never defined.
# The course's three gates: 1 unit tests (mocked dependencies), 2 integration
# tests (real AWS services), 3 production deploy (rollback on failure).
import boto3
import pytest
from time import sleep

# Test infrastructure deployment doesn't break functionality.
def test_stack_deployment():

    # Deploy stack to test environment
    cfn_client = boto3.client('cloudformation', region_name='us-west-2')

    # Wait for stack deployment to complete
    waiter = cfn_client.get_waiter('stack_create_complete')
    waiter.wait(StackName='online-store-test')

    # Test critical paths
    assert can_create_product(), "Product creation failed after deployment"
    assert can_process_order(), "Order processing failed after deployment"
    assert can_authenticate_user(), "Authentication failed after deployment"

    # Test database migrations
    assert database_schema_valid(), "Database schema invalid after deployment"
    assert existing_data_accessible(), "Existing data not accessible after deployment"

# Test product creation still works.
def can_create_product():
    from product_service import create_product

    try:
        result = create_product({
            'title': 'Test Product',
            'price': 99.99,
            'category': 'Test'
        })
        return result['status'] == 'success'
    except Exception as e:
        print(f"Product creation failed: {e}")
        return False

# Test order processing still works.
def can_process_order():
    from order_service import create_order

    try:
        result = create_order({
            'user_id': 'test_user',
            'items': [{'id': 'test_prod', 'quantity': 1}]
        })
        return result['status'] == 'confirmed'
    except Exception as e:
        print(f"Order processing failed: {e}")
        return False
