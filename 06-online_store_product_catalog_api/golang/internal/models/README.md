# models

I keep the product data types and input rules here. The API handlers use them to check requests and return products.

## Files

- [product.go](./product.go) — `Product`, the complete product stored in DynamoDB and returned by the API.
- [product_input.go](./product_input.go) — `ProductInput`, the fields a client sends; `Validate`, the input checks; and `Categories`, a copy of the allowed categories.
- [product_input_test.go](./product_input_test.go) — unit tests for valid inputs, invalid fields and validation limits.

## Validation rules

- Title: 1 to 200 characters.
- Category: `Electronics`, `Audio`, `Computers`, `Accessories` or `Home`.
- Description: 1 to 1000 characters.
- Price: greater than zero.

`Validate` returns one message per invalid field, or `nil` when all checks pass. The API handler checks the version separately for updates.

I don't enforce a two-decimal price limit with the current `float64` field.

## Run the tests

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/models
```
