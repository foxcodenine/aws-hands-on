# Lesson 1: freezegun fixes the clock, then moves it 31 minutes on.
from freezegun import freeze_time

@freeze_time("2026-01-15 10:00:00")
def test_order_expiration():
    from order_service import create_order

    order = create_order({'id': 'prod_123', 'quantity': 1})

    with freeze_time("2026-01-15 10:31:00"):
        from order_service import check_order_expired
        assert check_order_expired(order['order_id']) is True
