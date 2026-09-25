# API Gateway routes, continuing the stack in 17:
#
#   GET  /products       -> query_products
#   POST /products       -> insert_product
#   GET  /products/{id}  -> get_product
#   PUT  /products/{id}  -> update_product
products_resource = api.root.add_resource("products")
products_resource.add_method("GET", apigw.LambdaIntegration(self.query_products))
products_resource.add_method("POST", apigw.LambdaIntegration(self.insert_product))

get_product_resource = products_resource.add_resource("{id}")
get_product_resource.add_method("GET", apigw.LambdaIntegration(self.get_product))
get_product_resource.add_method("PUT", apigw.LambdaIntegration(self.update_product))
