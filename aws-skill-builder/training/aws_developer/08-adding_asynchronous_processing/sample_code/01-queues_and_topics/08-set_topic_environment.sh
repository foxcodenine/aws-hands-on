# Set the topic ARNs the handlers read from environment variables
aws lambda update-function-configuration \
    --function-name <your-function-name> \
    --environment "Variables={CUSTOMER_NOTIFICATION_TOPIC=<topic-arn>,SYSTEM_ALERT_TOPIC=<topic-arn>}"
