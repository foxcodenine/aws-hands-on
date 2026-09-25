package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// The GSI that lets products be queried by category without a scan.
const categoryIndex = "category-index"

// ProductRepository reads the catalog from the Products table - the Go version
// of the course's products_db.py.
type ProductRepository struct {
	client    *dynamodb.Client
	tableName string
}

// ---------------------------------------------------------------------

func NewProductRepository(client *dynamodb.Client, tableName string) *ProductRepository {
	return &ProductRepository{client: client, tableName: tableName}
}

// ---------------------------------------------------------------------

// GetProduct looks one product up by its partition key - the fastest, cheapest
// read DynamoDB has.
func (r *ProductRepository) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {

	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),

		// The key's value is typed: S means a string attribute.
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return models.Product{}, false, fmt.Errorf("get product %s: %w", id, err)
	}

	// A missing product isn't an error in DynamoDB: the item just comes back empty.
	if out.Item == nil {
		return models.Product{}, false, nil
	}

	// DynamoDB item -> Go struct, using the dynamodbav tags on models.Product.
	var product models.Product
	if err := attributevalue.UnmarshalMap(out.Item, &product); err != nil {
		return models.Product{}, false, fmt.Errorf("read product %s: %w", id, err)
	}

	return product, true, nil
}

// ---------------------------------------------------------------------

// GetAllProducts reads every item with a Scan, as the course does. Fine for a
// handful of products; on a real catalog a Scan is slow and expensive, and one
// call returns at most 1 MB, so it would also need pagination.
func (r *ProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {

	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	})
	if err != nil {
		return nil, fmt.Errorf("scan products: %w", err)
	}

	return toProducts(out.Items)
}

// ---------------------------------------------------------------------

// GetProductsByCategory queries the category-index GSI, so it reads only the
// products in that category. The match is exact: "electronics" won't find
// "Electronics".
func (r *ProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {

	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName: aws.String(r.tableName),
		IndexName: aws.String(categoryIndex),

		// :category is a placeholder, filled in from ExpressionAttributeValues.
		KeyConditionExpression: aws.String("category = :category"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":category": &types.AttributeValueMemberS{Value: category},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("query products in %s: %w", category, err)
	}

	return toProducts(out.Items)
}

// ---------------------------------------------------------------------

// toProducts turns a list of DynamoDB items into products. It always returns a
// slice, never nil, so an empty result answers [] rather than null.
func toProducts(items []map[string]types.AttributeValue) ([]models.Product, error) {
	products := []models.Product{}

	for _, item := range items {
		var product models.Product
		if err := attributevalue.UnmarshalMap(item, &product); err != nil {
			return nil, fmt.Errorf("read product: %w", err)
		}
		products = append(products, product)
	}

	return products, nil
}
