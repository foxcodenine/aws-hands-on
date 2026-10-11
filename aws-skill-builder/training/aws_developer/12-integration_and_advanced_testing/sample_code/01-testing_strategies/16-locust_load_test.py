# Lesson 2: a Locust user that browses, searches, adds to the cart and checks
# out, weighted 3:2:1:1 like real shoppers.
# The course's four kinds: load (normal traffic, Locust or JMeter), stress
# (raise the load until it fails, Artillery or k6), spike (a sudden 10x,
# Gatling), endurance (24 hours of steady traffic, Locust).
from locust import HttpUser, task, between

# Simulate customer behavior for load testing.
class OnlineStoreUser(HttpUser):

    wait_time = between(1, 3)  # Wait 1-3 seconds between requests

    # Browse products (most common action).
    @task(3)
    def browse_products(self):
        self.client.get("/products")
        self.client.get("/products/prod_123")

    # Search for products.
    @task(2)
    def search_products(self):
        self.client.get("/products/search?q=headphones")

    # Add product to cart.
    @task(1)
    def add_to_cart(self):
        self.client.post("/cart/add", json={
            "id": "prod_123",
            "quantity": 1
        })

    # Complete checkout (least common, most important).
    @task(1)
    def checkout(self):
        self.client.post("/orders", json={
            "items": [{"id": "prod_123", "quantity": 1}],
            "payment_method": "pm_card_visa"
        })

# Run: locust -f load_test.py --host=https://api.example.com
