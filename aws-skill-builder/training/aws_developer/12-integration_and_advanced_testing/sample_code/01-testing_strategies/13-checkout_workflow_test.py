# Lesson 1: the whole checkout under moto, with the payment provider mocked.
# setup_mock_tables and get_queue_url are helpers the course never defines.
import pytest
import boto3
from moto import mock_aws
from unittest.mock import Mock, patch

# Test complete customer checkout workflow end-to-end.
@mock_aws
@patch('stripe.PaymentIntent.create')
def test_complete_checkout_workflow(mock_stripe):

    # Setup mock AWS services
    setup_mock_tables()

    # Mock payment service
    mock_stripe.return_value = Mock(id='pi_123456', status='succeeded')

    # Execute checkout workflow
    from checkout_service import process_checkout

    result = process_checkout({
        'user_id': 'user_123',
        'items': [{'id': 'prod_123', 'quantity': 2}],
        'payment_method': 'pm_card_visa'
    })

    # Verify order created
    assert result['status'] == 'confirmed'
    assert result['order_id'] is not None

    # Verify inventory updated
    from inventory_service import get_stock
    assert get_stock('prod_123')['quantity'] == 48  # Started at 50

    # Verify confirmation email queued
    sqs = boto3.client('sqs', region_name='us-west-2')
    messages = sqs.receive_message(QueueUrl=get_queue_url('notifications'))
    assert messages.get('Messages') is not None
