# Filtering: drop test users (Dropped), fail records missing required fields (ProcessingFailed), pass the rest (Ok)
# (uses json and base64 as imported in 01)
def handler(event, context):
    output = []
    
    for record in event['records']:
        payload = json.loads(base64.b64decode(record['data']))
        
        # Filter test users
        if payload.get('user_id', '').startswith('test_'):
            output_record = {
                'recordId': record['recordId'],
                'result': 'Dropped',
                'data': record['data']
            }
            output.append(output_record)
            continue
        
        # Validate required fields
        if not all(key in payload for key in ['event_type', 'user_id', 'timestamp']):
            output_record = {
                'recordId': record['recordId'],
                'result': 'ProcessingFailed',
                'data': record['data']
            }
            output.append(output_record)
            continue
        
        # Record is valid
        output_record = {
            'recordId': record['recordId'],
            'result': 'Ok',
            'data': base64.b64encode(
                json.dumps(payload).encode('utf-8')
            ).decode('utf-8')
        }
        output.append(output_record)
    
    return {'records': output}
