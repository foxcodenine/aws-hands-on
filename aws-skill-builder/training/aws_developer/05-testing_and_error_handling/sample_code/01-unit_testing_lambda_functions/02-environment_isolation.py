# Control environment variables in tests, so every run sees the same table name
import os
import unittest
from unittest.mock import patch

class TestProductAPI(unittest.TestCase):
    @patch.dict(os.environ, {'PRODUCTS_TABLE': 'test-products'})
    def test_get_product_with_table_name(self):
        # Test uses mocked environment variable
        pass
