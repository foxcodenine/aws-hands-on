# Lesson 2: a test Kiro generated from "checkout validates the cart, charges
# payment, updates inventory". The course: review every generated assertion
# against the real requirements; a passing suite is evidence, not proof.
# Generated with Kiro
import pytest
from unittest.mock import Mock, patch

# Integration tests for checkout workflow.
class TestCheckoutWorkflow:

    # Test successful checkout with payment and inventory update.
    @patch('payment_service.stripe_client')
    @patch('inventory_service.update_stock')
    def test_successful_checkout(self, mock_inventory, mock_stripe):
        # Setup mocks
        mock_stripe.payment_intent.create.return_value = Mock(
            id='pi_123',
            status='succeeded'
        )
        mock_inventory.return_value = {'success': True}

        # Execute checkout
        from checkout_service import process_checkout

        result = process_checkout({
            'user_id': 'user_123',
            'items': [{'id': 'prod_123', 'quantity': 2}],
            'payment_method': 'pm_card_visa'
        })

        # Verify results
        assert result['status'] == 'success'
        assert result['order_id'] is not None

        # Verify payment processed with correct parameters
        mock_stripe.payment_intent.create.assert_called_once_with(
            amount=19999,  # PaymentIntent uses cents
            currency='usd',
            payment_method='pm_card_visa'
        )

        # Verify inventory updated
        mock_inventory.assert_called_once_with('prod_123', -2)
