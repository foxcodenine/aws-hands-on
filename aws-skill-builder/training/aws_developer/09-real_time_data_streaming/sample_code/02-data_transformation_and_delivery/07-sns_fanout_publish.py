# Fanout: publish each event once to an SNS topic, and let several Firehose streams subscribe to it
# (json isn't imported in the course's snippet)
import boto3

sns = boto3.client('sns')
firehose = boto3.client('firehose')

# Publish to SNS topic
def send_customer_activity(event_data):
    response = sns.publish(
        TopicArn='arn:aws:sns:us-east-1:111122223333:customer-activity',
        Message=json.dumps(event_data)
    )
    return response
