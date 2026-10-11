# Lesson 1: patch.dict sets environment variables for one test only.
from unittest.mock import patch

@patch.dict('os.environ', {
    'STRIPE_API_KEY': 'test_key_123',
    'PAYMENT_TIMEOUT': '30'
})
def test_payment_configuration():
    from payment_service import get_payment_config

    config = get_payment_config()
    assert config['api_key'] == 'test_key_123'
