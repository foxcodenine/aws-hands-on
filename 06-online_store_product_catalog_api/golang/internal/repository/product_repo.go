package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/smithy-go"
)

// categoryIndexName is the name of the DynamoDB global secondary index (GSI).
// It uses the category field to find products without scanning the whole table.
const categoryIndexName = "category-index"

// ErrProductExists means a product with this ID already exists.
// The API handler returns 409 Conflict.
var ErrProductExists = errors.New("product already exists")

// ErrProductNotFound means the product being updated does not exist.
// The API handler returns 404 Not Found.
var ErrProductNotFound = errors.New("product not found")

// ErrVersionConflict means the update uses an old product version.
// The product has changed since the client read it, so the API returns 409 Conflict.
var ErrVersionConflict = errors.New("product was modified by another user")

// ErrUnavailable means a DynamoDB call was throttled or timed out.
// The API returns 503 Service Unavailable: the client can try again later.
var ErrUnavailable = errors.New("service temporarily unavailable")

// ProductRepository reads and saves products in DynamoDB.
type ProductRepository struct {
	client    *dynamodb.Client // sends requests to DynamoDB
	tableName string           // name of the products table
}

// Check at build time that *ProductRepository has all methods required by Store.
// The build fails if a method is missing or its signature does not match.
var _ Store = (*ProductRepository)(nil)

// ---------------------------------------------------------------------

// NewProductRepository creates a repository using the given client and table name.
// It does not contact AWS or create the table.
func NewProductRepository(client *dynamodb.Client, tableName string) *ProductRepository {
	return &ProductRepository{client: client, tableName: tableName}
}

// ---------------------------------------------------------------------

// GetProduct reads one product from DynamoDB using its ID.
// A missing product returns found = false and no error.
func (r *ProductRepository) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {

	// Step 1: prepare the request with the table name and product ID.
	// AttributeValueMemberS tells DynamoDB the ID is a string.
	input := &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	}

	// Step 2: send the request and check for errors.
	response, err := r.client.GetItem(ctx, input)

	// Return ErrUnavailable if the call was throttled or timed out.
	if isTemporary(err) {
		return models.Product{}, false, fmt.Errorf("%w: get product %s: %v", ErrUnavailable, id, err)
	}

	if err != nil {
		return models.Product{}, false, fmt.Errorf("get product %s: %w", id, err)
	}

	// Step 3: return found = false if DynamoDB returned no item.
	if response.Item == nil {
		return models.Product{}, false, nil
	}

	// Step 4: convert the DynamoDB item into a Product using its dynamodbav tags.
	var product models.Product
	err = attributevalue.UnmarshalMap(response.Item, &product)

	if err != nil {
		return models.Product{}, false, fmt.Errorf("read product %s: %w", id, err)
	}

	// Step 5: return the product with found = true.
	return product, true, nil
}

// ---------------------------------------------------------------------

// GetAllProducts reads products using one DynamoDB Scan call.
// It returns only the first page (up to 1 MB); pagination is not implemented.
func (r *ProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {

	// Step 1: prepare a Scan request for the products table.
	input := &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	}

	// Step 2: send the request and check for errors.
	response, err := r.client.Scan(ctx, input)

	if isTemporary(err) {
		return nil, fmt.Errorf("%w: scan products: %v", ErrUnavailable, err)
	}

	if err != nil {
		return nil, fmt.Errorf("scan products: %w", err)
	}

	// Step 3: convert the returned DynamoDB items into products.
	return decodeProducts(response.Items)
}

// ---------------------------------------------------------------------

// GetProductsByCategory reads products using the category-index GSI.
// Category names must match exactly: "electronics" does not match "Electronics".
// It returns only the first page (up to 1 MB); pagination is not implemented.
func (r *ProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {

	// Step 1: prepare a Query request using the category index.
	// In "category = :category", category is the field and :category is a
	// placeholder filled from ExpressionAttributeValues below.
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(categoryIndexName),
		KeyConditionExpression: aws.String("category = :category"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":category": &types.AttributeValueMemberS{Value: category},
		},
	}

	// Step 2: send the request and check for errors.
	response, err := r.client.Query(ctx, input)

	if isTemporary(err) {
		return nil, fmt.Errorf("%w: query products in %s: %v", ErrUnavailable, category, err)
	}

	if err != nil {
		return nil, fmt.Errorf("query products in %s: %w", category, err)
	}

	// Step 3: convert the returned DynamoDB items into products.
	return decodeProducts(response.Items)
}

// ---------------------------------------------------------------------

// InsertProduct saves a new product in DynamoDB.
// If the ID already exists, it returns ErrProductExists instead of overwriting it.
func (r *ProductRepository) InsertProduct(ctx context.Context, product models.Product) error {

	// Step 1: convert the Product into a DynamoDB item using its dynamodbav tags.
	item, err := attributevalue.MarshalMap(product)

	if err != nil {
		return fmt.Errorf("prepare product %s: %w", product.ID, err)
	}

	// Step 2: prepare the write. The condition allows it only if this ID is unused.
	// Without the condition, PutItem would replace an existing product.
	input := &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	}

	// Step 3: send the request to DynamoDB.
	_, err = r.client.PutItem(ctx, input)

	// Step 4: return ErrProductExists if DynamoDB rejected the duplicate ID.
	// errors.As checks for DynamoDB's ConditionalCheckFailedException error.
	var conditionFailed *types.ConditionalCheckFailedException

	if errors.As(err, &conditionFailed) {
		return ErrProductExists
	}

	// Step 5: handle throttling, timeouts or any other write error.
	if isTemporary(err) {
		return fmt.Errorf("%w: insert product %s: %v", ErrUnavailable, product.ID, err)
	}

	if err != nil {
		return fmt.Errorf("insert product %s: %w", product.ID, err)
	}

	return nil
}

// ---------------------------------------------------------------------

// UpdateProduct updates an existing product using the version the client read.
// It increases the version by one and returns the updated product.
func (r *ProductRepository) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {

	// Step 1: prepare the new values and the expected and next version numbers.
	// They fill placeholders such as :title and :expected_version below.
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

	// Step 2: prepare the update with an existence and version check.
	// SET leaves created_at, created_by and the image fields unchanged.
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

		// Ask DynamoDB to return the whole product after updating it.
		ReturnValues: types.ReturnValueAllNew,
	}

	// Step 3: send the request to DynamoDB.
	response, err := r.client.UpdateItem(ctx, input)

	// Step 4: handle a missing product or an old version.
	// errors.As recognises DynamoDB's failed-condition error.
	var conditionFailed *types.ConditionalCheckFailedException

	if errors.As(err, &conditionFailed) {
		// Check whether the product exists with this ID.
		_, exists, lookupErr := r.GetProduct(ctx, product.ID)

		// The lookup failed: return its error, not "product not found".
		if lookupErr != nil {
			return models.Product{}, lookupErr
		}

		// The lookup worked, but no product was found.
		if !exists {
			return models.Product{}, ErrProductNotFound
		}

		// Product found: report a version conflict.
		return models.Product{}, ErrVersionConflict
	}

	// Step 5: handle throttling, timeouts or any other update error.
	if isTemporary(err) {
		return models.Product{}, fmt.Errorf("%w: update product %s: %v", ErrUnavailable, product.ID, err)
	}

	if err != nil {
		return models.Product{}, fmt.Errorf("update product %s: %w", product.ID, err)
	}

	// Step 6: convert the returned item into a Product and return it.
	var updated models.Product
	err = attributevalue.UnmarshalMap(response.Attributes, &updated)

	if err != nil {
		return models.Product{}, fmt.Errorf("read product %s: %w", product.ID, err)
	}

	return updated, nil
}

// ---------------------------------------------------------------------

// SetImage saves a product photo's S3 key, size and upload time.
// The S3-triggered Lambda calls it after an upload. Other product fields,
// including version, stay unchanged.
func (r *ProductRepository) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {

	// Step 1: prepare values for the :key, :size and :uploaded_at placeholders.
	values, err := attributevalue.MarshalMap(map[string]any{
		":key":         key,
		":size":        size,
		":uploaded_at": uploadedAt,
	})

	if err != nil {
		return fmt.Errorf("prepare image for product %s: %w", id, err)
	}

	// Step 2: prepare an update that requires the product to exist.
	// The condition prevents creating a product with only photo details.
	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
		UpdateExpression:          aws.String("SET image_key = :key, image_size = :size, image_uploaded_at = :uploaded_at"),
		ConditionExpression:       aws.String("attribute_exists(id)"),
		ExpressionAttributeValues: values,
	}

	// Step 3: send the request to DynamoDB.
	_, err = r.client.UpdateItem(ctx, input)

	// Step 4: a failed existence check means the product is missing.
	var conditionFailed *types.ConditionalCheckFailedException

	if errors.As(err, &conditionFailed) {
		return ErrProductNotFound
	}

	// Step 5: handle throttling, timeouts or any other update error.
	if isTemporary(err) {
		return fmt.Errorf("%w: set image for product %s: %v", ErrUnavailable, id, err)
	}

	if err != nil {
		return fmt.Errorf("set image for product %s: %w", id, err)
	}

	return nil
}

// ---------------------------------------------------------------------

// decodeProducts converts DynamoDB items into a slice of products.
func decodeProducts(items []map[string]types.AttributeValue) ([]models.Product, error) {
	// Step 1: use an empty slice so an empty result encodes as JSON [], not null.
	products := []models.Product{}

	// Step 2: convert each item into a Product and add it to the slice.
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

// isTemporary checks whether a call was throttled or timed out.
// The SDK handles retries; callers use this result to return ErrUnavailable.
func isTemporary(err error) bool {

	// Step 1: check whether the request's context deadline expired.
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	// Step 2: check for an HTTP or network timeout, including wrapped errors.
	var networkErr net.Error

	if errors.As(err, &networkErr) && networkErr.Timeout() {
		return true
	}

	// Step 3: find an AWS API error. No match includes nil.
	var apiErr smithy.APIError

	if !errors.As(err, &apiErr) {
		return false
	}

	// Step 4: check AWS's throttling and timeout error codes.
	switch apiErr.ErrorCode() {
	case "ProvisionedThroughputExceededException", "ThrottlingException", "RequestLimitExceeded":
		return true
	case "RequestTimeout", "RequestTimeoutException":
		return true
	}

	return false
}
