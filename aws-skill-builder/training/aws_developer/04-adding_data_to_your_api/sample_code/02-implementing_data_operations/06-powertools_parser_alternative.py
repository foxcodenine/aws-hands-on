# Alternative: AWS Lambda Powertools Parser - Pydantic validation plus
# AWS-specific extras. The course uses Pydantic directly instead. The lesson's
# snippet doesn't import uuid, products_db or the response helpers it uses.
from aws_lambda_powertools.utilities.parser import parse, BaseModel, Field
from aws_lambda_powertools.utilities.typing import LambdaContext
from typing import List
from decimal import Decimal


class ProductInput(BaseModel):
    title: str = Field(min_length=1, max_length=200)
    category: str = Field(min_length=1)
    description: str = Field(max_length=1000)
    price: Decimal = Field(gt=0)


def handler(event: dict, context: LambdaContext):
    try:
        # Parse and validate in one step
        product_input: ProductInput = parse(event=event['body'], model=ProductInput)

        # Convert validated model to dict for database storage
        validated_data = product_input.model_dump()

        # Note: the model ignores unknown fields, so a client-supplied id is dropped

        # Generate unique ID
        product_id = str(uuid.uuid4())
        validated_data['id'] = product_id

        # Extract user ARN from request context
        user_arn = event.get('requestContext', {}).get('identity', {}).get('userArn', 'unknown')

        # Store in DynamoDB
        inserted = products_db.insert_product(validated_data, user_arn)

        # Return created product
        return create_success_response(201, inserted)

    except Exception as e:
        return create_error_response(400, f'Validation failed: {str(e)}')
