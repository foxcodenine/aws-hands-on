# Lesson 1: Mock records how it's used and returns controlled values;
# patch swaps a real object for a mock during the test.
from unittest.mock import Mock, patch

# Mock objects record calls and return controlled values
mock_payment = Mock()
mock_payment.charge.return_value = {'status': 'success', 'id': 'ch_123'}

# patch replaces real objects during the test
@patch('stripe.PaymentIntent.create')
def test_payment(mock_stripe):
    mock_stripe.return_value = Mock(id='pi_123', status='succeeded')
    # Your code calls stripe.PaymentIntent.create but gets the mock instead
