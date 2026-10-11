# A private repository in ECR for the image. The response includes the
# repository URI, used to push and in the task definition.
aws ecr create-repository --repository-name sampleapp-repo --region us-east-1
