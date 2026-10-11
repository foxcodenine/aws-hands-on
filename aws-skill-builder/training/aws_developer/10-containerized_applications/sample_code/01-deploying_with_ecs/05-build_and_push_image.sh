ACCOUNT="" # enter your account
REGION="us-east-1"

# Get login token
aws ecr get-login-password --region $REGION | finch login --username AWS --password-stdin $ACCOUNT.dkr.ecr.$REGION.amazonaws.com

# Build image
finch build -t sampleapp:latest .

# Tag image
finch tag sampleapp:latest $ACCOUNT.dkr.ecr.$REGION.amazonaws.com/sampleapp-repo:latest

# Push image
finch push $ACCOUNT.dkr.ecr.$REGION.amazonaws.com/sampleapp-repo:latest
