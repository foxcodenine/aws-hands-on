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
	"github.com/aws/smithy-go"
)

// The GSI that lets products be queried by category without a scan.
const categoryIndex = "category-index"

// ErrProductExists means an insert found a product with that id already there.
// The handler turns it into 409 Conflict.
var ErrProductExists = errors.New("product already exists")

// ErrProductNotFound means an update found no product with that id. The handler
// turns it into 404 Not Found.
var ErrProductNotFound = errors.New("product not found")

// ErrVersionConflict means someone else updated the product since the client
// read it. The handler turns it into 409 Conflict.
var ErrVersionConflict = errors.New("product was modified by another user")

// ErrUnavailable means DynamoDB is busy (throttling us) even after the SDK's
// own retries. It clears up on its own, so the handler turns it into 503
// Service Unavailable - "try again later" - instead of 500.
var ErrUnavailable = errors.New("service temporarily unavailable")

// This line only checks, when the code compiles, that *ProductRepository has
// all of Store's methods (Store is in cached_product_repo.go).
var _ Store = (*ProductRepository)(nil)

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

	if isThrottled(err) {
		return models.Product{}, false, fmt.Errorf("%w: get product %s: %v", ErrUnavailable, id, err)
	}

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

	if isThrottled(err) {
		return nil, fmt.Errorf("%w: scan products: %v", ErrUnavailable, err)
	}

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

	if isThrottled(err) {
		return nil, fmt.Errorf("%w: query products in %s: %v", ErrUnavailable, category, err)
	}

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

	if isThrottled(err) {
		return fmt.Errorf("%w: insert product %s: %v", ErrUnavailable, product.ID, err)
	}

	if err != nil {
		return fmt.Errorf("insert product %s: %w", product.ID, err)
	}

	return nil
}

// ---------------------------------------------------------------------

// UpdateProduct changes an existing product - the course's
// update_product_with_version. product holds the id, the new values,
// updated_at/updated_by, and the version the client read. It returns the
// product as stored after the update.
func (r *ProductRepository) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {

	// Step 1: the new values. Each :name in the expressions below is a
	// placeholder, filled in from this map.
	values, err := attributevalue.MarshalMap(map[string]any{
		":title":            product.Title,
		":category":         product.Category,
		":description":      product.Description,
		":price":            product.Price,
		":updated_at":       product.UpdatedAt,
		":updated_by":       product.UpdatedBy,
		":expected_version": product.Version,
		":new_version":      product.Version + 1,
	})

	if err != nil {
		return models.Product{}, fmt.Errorf("prepare product %s: %w", product.ID, err)
	}

	// Step 2: the update. SET changes only the attributes it names, so
	// created_at and created_by stay as they were. The condition only lets it
	// through if the product exists AND is still at the version the client read.
	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: product.ID},
		},
		UpdateExpression: aws.String("SET title = :title, category = :category, " +
			"description = :description, price = :price, " +
			"updated_at = :updated_at, updated_by = :updated_by, " +
			"version = :new_version"),
		ConditionExpression:       aws.String("attribute_exists(id) AND version = :expected_version"),
		ExpressionAttributeValues: values,

		// Return the whole product as it is after the update.
		ReturnValues: types.ReturnValueAllNew,
	}

	out, err := r.client.UpdateItem(ctx, input)

	// Step 3: a refused condition means one of two things - no such product,
	// or a different version. One lookup tells them apart.
	var conditionFailed *types.ConditionalCheckFailedException

	if errors.As(err, &conditionFailed) {
		_, exists, _ := r.GetProduct(ctx, product.ID)

		if !exists {
			return models.Product{}, ErrProductNotFound
		}

		return models.Product{}, ErrVersionConflict
	}

	if isThrottled(err) {
		return models.Product{}, fmt.Errorf("%w: update product %s: %v", ErrUnavailable, product.ID, err)
	}

	if err != nil {
		return models.Product{}, fmt.Errorf("update product %s: %w", product.ID, err)
	}

	// Step 4: DynamoDB item -> Go struct.
	var updated models.Product
	err = attributevalue.UnmarshalMap(out.Attributes, &updated)

	if err != nil {
		return models.Product{}, fmt.Errorf("read product %s: %w", product.ID, err)
	}

	return updated, nil
}

// ---------------------------------------------------------------------

// SetImage saves a product's photo details - called by the S3 trigger once a
// photo really lands. It only touches the three image fields, never version or
// the rest, so it can't overwrite a PUT (and a PUT never touches these).
func (r *ProductRepository) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {

	// Step 1: the new values. Each :name below is a placeholder, filled in
	// from this map.
	values, err := attributevalue.MarshalMap(map[string]any{
		":key":         key,
		":size":        size,
		":uploaded_at": uploadedAt,
	})

	if err != nil {
		return fmt.Errorf("prepare image for product %s: %w", id, err)
	}

	// Step 2: the update. attribute_exists(id) means a photo for a product
	// that doesn't exist fails, instead of creating a product that has nothing
	// but a photo.
	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
		UpdateExpression:          aws.String("SET image_key = :key, image_size = :size, image_uploaded_at = :uploaded_at"),
		ConditionExpression:       aws.String("attribute_exists(id)"),
		ExpressionAttributeValues: values,
	}

	_, err = r.client.UpdateItem(ctx, input)

	// Step 3: a refused condition here can only mean there's no such product.
	var conditionFailed *types.ConditionalCheckFailedException

	if errors.As(err, &conditionFailed) {
		return ErrProductNotFound
	}

	if isThrottled(err) {
		return fmt.Errorf("%w: set image for product %s: %v", ErrUnavailable, id, err)
	}

	if err != nil {
		return fmt.Errorf("set image for product %s: %w", id, err)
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

// ---------------------------------------------------------------------

// isThrottled says whether err means DynamoDB is busy. By the time an error
// gets here, the SDK has already retried it a few times (with backoff and
// jitter), so there is no retry here - just a label, so the handler can
// answer 503 "try again later" instead of 500.
func isThrottled(err error) bool {

	// Step 1: find the AWS error. The SDK wraps it in layers, and only the
	// innermost has the code. errors.As opens them one by one and stops at the
	// first with an ErrorCode() method, which every AWS error has. None found
	// means not an AWS error (or nil), so not throttling.
	var apiErr smithy.APIError

	if !errors.As(err, &apiErr) {
		return false
	}

	// Step 2: check the code. An interface, not one exact type like
	// ConditionalCheckFailedException, because two of these codes have no Go type.
	switch apiErr.ErrorCode() {
	case "ProvisionedThroughputExceededException", "ThrottlingException", "RequestLimitExceeded":
		return true
	}

	return false
}
