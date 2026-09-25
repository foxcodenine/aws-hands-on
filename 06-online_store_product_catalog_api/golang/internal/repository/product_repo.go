package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// The GSI that lets products be queried by category without a scan.
const categoryIndex = "category-index"

// ErrProductExists means an insert found a product with that id already there.
// The handler turns it into 409 Conflict.
var ErrProductExists = errors.New("product already exists")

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

	// Step 1: ask for the item with this id. The key's value is typed: S means
	// a string attribute.
	input := &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	}

	out, err := r.client.GetItem(ctx, input)

	if err != nil {
		return models.Product{}, false, fmt.Errorf("get product %s: %w", id, err)
	}

	// Step 2: a missing product isn't an error in DynamoDB - the item just
	// comes back empty.
	if out.Item == nil {
		return models.Product{}, false, nil
	}

	// Step 3: DynamoDB item -> Go struct, using the dynamodbav tags.
	var product models.Product
	err = attributevalue.UnmarshalMap(out.Item, &product)

	if err != nil {
		return models.Product{}, false, fmt.Errorf("read product %s: %w", id, err)
	}

	return product, true, nil
}

// ---------------------------------------------------------------------

// GetAllProducts reads every item with a Scan, as the course does. Fine for a
// handful of products; on a real catalog a Scan is slow and expensive, and one
// call returns at most 1 MB, so it would also need pagination.
func (r *ProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {

	// Step 1: read the whole table.
	input := &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	}

	out, err := r.client.Scan(ctx, input)

	if err != nil {
		return nil, fmt.Errorf("scan products: %w", err)
	}

	// Step 2: DynamoDB items -> products.
	return toProducts(out.Items)
}

// ---------------------------------------------------------------------

// GetProductsByCategory queries the category-index GSI, so it reads only the
// products in that category. The match is exact: "electronics" won't find
// "Electronics".
func (r *ProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {

	// Step 1: query the index for this category. :category is a placeholder,
	// filled in from ExpressionAttributeValues.
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(categoryIndex),
		KeyConditionExpression: aws.String("category = :category"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":category": &types.AttributeValueMemberS{Value: category},
		},
	}

	out, err := r.client.Query(ctx, input)

	if err != nil {
		return nil, fmt.Errorf("query products in %s: %w", category, err)
	}

	// Step 2: DynamoDB items -> products.
	return toProducts(out.Items)
}

// ---------------------------------------------------------------------

// InsertProduct stores a new product - the course's insert_product.
func (r *ProductRepository) InsertProduct(ctx context.Context, product models.Product) error {

	// Step 1: turn the Go struct into a DynamoDB item, using the dynamodbav tags
	// on models.Product.
	item, err := attributevalue.MarshalMap(product)

	if err != nil {
		return fmt.Errorf("prepare product %s: %w", product.ID, err)
	}

	// Step 2: the write. On its own, PutItem would silently replace a product
	// with the same id; the condition makes DynamoDB refuse instead, so this
	// only ever creates.
	input := &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	}

	_, err = r.client.PutItem(ctx, input)

	// Step 3: a refused condition comes back as its own error type.
	// errors.As checks whether err is that type, so the handler can answer
	// 409 Conflict for it rather than 500.
	var conditionFailed *types.ConditionalCheckFailedException

	if errors.As(err, &conditionFailed) {
		return ErrProductExists
	}

	if err != nil {
		return fmt.Errorf("insert product %s: %w", product.ID, err)
	}

	return nil
}

// ---------------------------------------------------------------------

// toProducts turns a list of DynamoDB items into products. It always returns a
// slice, never nil, so an empty result answers [] rather than null.
func toProducts(items []map[string]types.AttributeValue) ([]models.Product, error) {
	products := []models.Product{}

	for _, item := range items {
		var product models.Product
		err := attributevalue.UnmarshalMap(item, &product)

		if err != nil {
			return nil, fmt.Errorf("read product: %w", err)
		}

		products = append(products, product)
	}

	return products, nil
}
