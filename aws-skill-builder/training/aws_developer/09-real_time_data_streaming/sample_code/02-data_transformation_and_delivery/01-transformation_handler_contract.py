# The Firehose transformation contract: decode each record, transform it, and return it with the same recordId, a result and base64 data
import json
import base64

def handler(event, context):
    output = []
    
    for record in event['records']:
        # Decode the data
        payload = json.loads(base64.b64decode(record['data']))
        
        # Transform the data
        transformed_data = transform_record(payload)
        
        # Encode and return
        output_record = {
            'recordId': record['recordId'],
            'result': 'Ok',
            'data': base64.b64encode(
                json.dumps(transformed_data).encode('utf-8')
            ).decode('utf-8')
        }
        output.append(output_record)
    
    return {'records': output}

def transform_record(payload):
    # Your transformation logic here
    return payload
