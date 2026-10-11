# Lesson 1: the payment gateway and the shipping API mocked, so an outage or a
# rate limit on their side can't fail the tests, and no call is charged.
import pytest
from unittest.mock import Mock, patch

# Test payment gateway integration with mocked responses.
class TestPaymentIntegration:

    @patch('stripe.PaymentIntent.create')
    def test_successful_payment(self, mock_stripe_payment):
        mock_stripe_payment.return_value = Mock(
            id='pi_123456',
            status='succeeded',
            amount=19999  # PaymentIntent returns cents
        )

        from payment_service import process_payment

        result = process_payment(
            amount=199.99,
            currency='usd',
            payment_method='pm_card_visa'
        )

        assert result['status'] == 'success'
        assert result['transaction_id'] == 'pi_123456'

# Test shipping API integration with mocked responses.
class TestShippingIntegration:

    @patch('requests.post')
    def test_calculate_shipping_rate(self, mock_post):
        mock_post.return_value = Mock(
            status_code=200,
            json=lambda: {
                'RateResponse': {
                    'RatedShipment': {
                        'TotalCharges': {'MonetaryValue': '12.50'}
                    }
                }
            }
        )

        from shipping_service import calculate_shipping_rate

        result = calculate_shipping_rate(
            origin_zip='98101',
            destination_zip='10001',
            weight_lbs=2.5
        )

        assert result['rate'] == 12.50
