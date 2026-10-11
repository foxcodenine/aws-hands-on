# Lesson 1: the responses library answers HTTP calls to a given URL.
import responses

@responses.activate
def test_inventory_check():
    responses.add(
        responses.GET,
        'https://api.inventory.example.com/stock/prod_123',
        json={'id': 'prod_123', 'quantity': 50, 'available': True},
        status=200
    )

    from inventory_service import check_stock

    result = check_stock('prod_123')
    assert result['available'] is True
