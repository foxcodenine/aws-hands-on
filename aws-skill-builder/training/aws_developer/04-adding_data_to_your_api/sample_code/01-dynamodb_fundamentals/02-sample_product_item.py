# One product as stored in DynamoDB. Price is a Decimal, not a float: DynamoDB
# numbers are high-precision decimals.
from decimal import Decimal

{
    'id': 'a1b2c3d4-e5f6-7890-abcd-ef1234567890',
    'title': 'Wireless Headphones',
    'category': 'Electronics',
    'description': 'High-quality wireless headphones with noise cancellation',
    'price': Decimal('199.99'),
    'created_at': '2024-01-15T10:30:00Z',
    'updated_at': '2024-01-15T10:30:00Z',
    'created_by': 'arn:aws:iam::123456789012:user/admin',
    'updated_by': 'arn:aws:iam::123456789012:user/admin'
}
