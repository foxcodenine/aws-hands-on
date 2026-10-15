# db

I use this package to create the DynamoDB client for the product repository.

## File

[client.go](./client.go) contains `NewClient`:

1. Load the AWS Region and credentials.
2. Create a DynamoDB client using those settings.

If loading the settings fails, it returns an error. AWS gives Lambda temporary credentials automatically.

## Where it fits

`repository.NewStore` calls `db.NewClient` when a Lambda starts, then passes the client to `NewProductRepository`. That repository uses it to read and save products.
