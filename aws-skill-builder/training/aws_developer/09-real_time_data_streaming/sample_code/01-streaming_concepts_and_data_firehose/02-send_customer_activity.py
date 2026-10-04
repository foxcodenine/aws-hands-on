# Send one customer activity event to the delivery stream as a JSON line
import json
import boto3
from datetime import datetime, timezone

firehose = boto3.client('firehose')

def send_customer_activity(event_type, user_id, product_id=None):
    record = {
        'timestamp': datetime.now(timezone.utc).isoformat(),
        'event_type': event_type,
        'user_id': user_id,
        'session_id': 'session_123'
    }
    
    if product_id:
        record['id'] = product_id
    
    response = firehose.put_record(
        DeliveryStreamName='customer-activity-stream',
        Record={
            # Add newline to help with processing after delivery to S3
            'Data': json.dumps(record) + '\n'
        }
    )
    
    return response

# Send product view event
send_customer_activity('product_view', 'user_456', 'prod_123')

# Send cart addition event
send_customer_activity('cart_add', 'user_456', 'prod_123')
