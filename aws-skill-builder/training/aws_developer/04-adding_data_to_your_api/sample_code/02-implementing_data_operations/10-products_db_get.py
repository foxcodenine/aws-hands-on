# products_db.py - single retrieval. get_item looks the product up by its
# partition key directly, so it stays fast however big the table gets.


# Retrieve a single product by ID
def get_product(product_id):
    return table.get_item(Key={'id': product_id}).get('Item')
