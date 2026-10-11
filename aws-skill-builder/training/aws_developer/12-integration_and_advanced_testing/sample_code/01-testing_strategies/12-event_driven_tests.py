# Lesson 1: EventBridge and SQS under moto - an order event routed to a queue,
# batch processing of queued messages, and two rules with different patterns.
import boto3
from moto import mock_aws
import json
import pytest

# Test complete order processing workflow triggered by EventBridge.
@mock_aws
def test_order_placed_event_workflow():

    # Setup mock AWS services
    events_client = boto3.client('events', region_name='us-west-2')
    sqs_client = boto3.client('sqs', region_name='us-west-2')
    lambda_client = boto3.client('lambda', region_name='us-west-2')

    # Create event bus
    events_client.create_event_bus(Name='order-events')

    # Create SQS queues for different processors
    inventory_queue = sqs_client.create_queue(QueueName='inventory-updates')
    email_queue = sqs_client.create_queue(QueueName='email-notifications')

    # Create EventBridge rules
    events_client.put_rule(
        Name='route-to-inventory',
        EventBusName='order-events',
        EventPattern=json.dumps({
            'detail-type': ['OrderPlaced'],
            'detail': {'status': ['confirmed']}
        }),
        State='ENABLED'
    )

    # Add SQS target to rule (targets take the queue ARN, not its URL)
    queue_arn = sqs_client.get_queue_attributes(
        QueueUrl=inventory_queue['QueueUrl'],
        AttributeNames=['QueueArn']
    )['Attributes']['QueueArn']

    events_client.put_targets(
        Rule='route-to-inventory',
        EventBusName='order-events',
        Targets=[{
            'Id': '1',
            'Arn': queue_arn
        }]
    )

    # Publish order placed event
    from order_service import place_order

    order_result = place_order({
        'customer_id': 'cust_123',
        'items': [
            {'id': 'prod_123', 'quantity': 2, 'price': 199.99}
        ],
        'payment_method': 'pm_card_visa'
    })

    # Verify event was published
    assert order_result['status'] == 'confirmed'
    assert order_result['order_id'] is not None

    # Wait for event processing (in real tests, use polling with timeout)
    import time
    time.sleep(0.1)

    # Verify inventory queue received message
    messages = sqs_client.receive_message(
        QueueUrl=inventory_queue['QueueUrl'],
        MaxNumberOfMessages=10
    )

    assert 'Messages' in messages
    assert len(messages['Messages']) > 0

    # Verify message content
    message_body = json.loads(messages['Messages'][0]['Body'])
    assert message_body['detail']['order_id'] == order_result['order_id']
    assert message_body['detail']['status'] == 'confirmed'

# Test SQS message processing with batch handling.
@mock_aws
def test_sqs_message_processing():

    sqs_client = boto3.client('sqs', region_name='us-west-2')

    # Create queue
    queue = sqs_client.create_queue(QueueName='order-processing')
    queue_url = queue['QueueUrl']

    # Send test messages
    for i in range(5):
        sqs_client.send_message(
            QueueUrl=queue_url,
            MessageBody=json.dumps({
                'order_id': f'order_{i}',
                'items': [{'id': 'prod_123', 'quantity': 1}]
            })
        )

    # Test batch message processing
    from order_processor import process_order_batch

    result = process_order_batch(queue_url, batch_size=5)

    # Verify all messages processed
    assert result['processed'] == 5
    assert result['failed'] == 0

    # Verify queue is empty
    messages = sqs_client.receive_message(QueueUrl=queue_url)
    assert 'Messages' not in messages

# Test EventBridge event pattern matching.
@mock_aws
def test_event_pattern_matching():

    events_client = boto3.client('events', region_name='us-west-2')

    # Create rules for different order statuses
    events_client.put_rule(
        Name='confirmed-orders',
        EventPattern=json.dumps({
            'detail-type': ['OrderPlaced'],
            'detail': {'status': ['confirmed']}
        }),
        State='ENABLED'
    )

    events_client.put_rule(
        Name='failed-orders',
        EventPattern=json.dumps({
            'detail-type': ['OrderPlaced'],
            'detail': {'status': ['failed']}
        }),
        State='ENABLED'
    )

    # Test event routing
    from event_service import publish_order_event

    # Publish confirmed order event
    publish_order_event({
        'order_id': 'order_123',
        'status': 'confirmed',
        'amount': 199.99
    })

    # Verify correct rule matched (in real tests, check targets were invoked)
    rules = events_client.list_rules()
    assert len(rules['Rules']) == 2

# The course's table of event-driven test strategies:
#   EventBridge rules  - verify events match patterns and trigger targets (order events route to the right queues)
#   SQS processing     - test batch processing and error handling (the processor handles 10 messages)
#   SNS fan-out        - verify all subscribers receive notifications (confirmation sent to email and SMS)
#   Dead-letter queues - test failed messages move to the DLQ (a malformed order goes to the DLQ)
#   Event replay       - test the system handles duplicate events (idempotent order processing)
