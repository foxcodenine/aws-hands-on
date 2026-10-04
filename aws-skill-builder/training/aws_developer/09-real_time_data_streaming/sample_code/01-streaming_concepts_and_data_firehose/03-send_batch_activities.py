# Send many events in one call (up to 500 records per request) and report the ones that failed
# (uses json and the firehose client from 02)
def send_batch_activities(events):
    records = []
    
    for event in events:
        record_data = {
            'timestamp': event['timestamp'],
            'event_type': event['event_type'],
            'user_id': event['user_id']
        }
        
        records.append({
            'Data': json.dumps(record_data) + '\n'
        })
    
    response = firehose.put_record_batch(
        DeliveryStreamName='customer-activity-stream',
        Records=records
    )
    
    # Check for failed records
    # (the batch call itself succeeds even when some records fail, so FailedPutCount has to be checked)
    if response['FailedPutCount'] > 0:
        print(f"Failed to send {response['FailedPutCount']} records")
        for idx, result in enumerate(response['RequestResponses']):
            if 'ErrorCode' in result:
                print(f"Record {idx} failed: {result['ErrorMessage']}")
    
    return response
