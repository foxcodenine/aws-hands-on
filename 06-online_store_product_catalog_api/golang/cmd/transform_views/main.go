// This Lambda prepares product views for the activity log in S3.
// Firehose calls it with a batch of views before writing them to S3.
//
// The Lambda drops test views so test runs stay out of the activity log.
// It marks invalid records as failed. For each valid view, it looks up the
// product in DynamoDB and adds its name and category if it finds the product.
// It returns the results to Firehose, which writes the accepted views to S3.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"06-online_store_product_catalog_api/internal/activity"
	"06-online_store_product_catalog_api/internal/logging"
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

// main starts the transform Lambda and logs startup errors.
func main() {
	logging.Setup()
	err := run()

	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------

// run creates the product repository once and gives it to the Firehose handler.
func run() error {
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	// This handler reads directly from DynamoDB, so leave the cache settings empty.
	products, err := repository.NewStore(context.Background(), tableName, "", "")

	if err != nil {
		return err
	}

	transformer := viewTransformer{products: products}
	lambda.Start(transformer.transformViews)
	return nil
}

// ---------------------------------------------------------------------

// productReader is the single repository operation used to add product details.
type productReader interface {
	GetProduct(ctx context.Context, id string) (models.Product, bool, error)
}

type viewTransformer struct {
	products productReader
}

type productLookup struct {
	product models.Product
	found   bool
}

// ---------------------------------------------------------------------

// transformViews processes a batch of product views for Firehose.
// It returns one response with a slice of records, each with its original ID, status and data.
// response.Records = [
//
//	{ RecordID: "record-1", Result: "Ok",               Data: ... },
//	{ RecordID: "record-2", Result: "ProcessingFailed", Data: ... },
//
// ]
func (transformer viewTransformer) transformViews(ctx context.Context, event events.KinesisFirehoseEvent) (events.KinesisFirehoseResponse, error) {
	// Step 1: start the response.
	response := events.KinesisFirehoseResponse{
		Records: make([]events.KinesisFirehoseResponseRecord, 0, len(event.Records)),
	}

	// Remember each product lookup for this batch, including missing products.
	lookups := make(map[string]productLookup)

	// Step 2: process one record at a time and collect its result.
	for _, record := range event.Records {
		result, err := transformer.transformRecord(ctx, record, lookups)

		if err != nil {
			return events.KinesisFirehoseResponse{}, err
		}

		response.Records = append(response.Records, result)
	}

	// Step 3: return all the results to Firehose.
	return response, nil
}

// ---------------------------------------------------------------------

// transformRecord checks one view and adds product details when available.
func (transformer viewTransformer) transformRecord(
	ctx context.Context,
	record events.KinesisFirehoseEventRecord,
	lookups map[string]productLookup,
) (events.KinesisFirehoseResponseRecord, error) {
	// Step 1: keep the original ID and data ready in case the view fails a check.
	result := events.KinesisFirehoseResponseRecord{
		RecordID: record.RecordID,
		Data:     record.Data,
		Result:   events.KinesisFirehoseTransformedStateProcessingFailed,
	}

	// Step 2: put the JSON on one line and read the view fields.
	var line bytes.Buffer
	err := json.Compact(&line, record.Data)

	if err != nil {
		return result, nil
	}

	var view activity.View
	err = json.Unmarshal(line.Bytes(), &view)

	if err != nil {
		return result, nil
	}

	// Step 3: drop test views and reject views with missing fields.
	if view.Test {
		result.Result = events.KinesisFirehoseTransformedStateDropped
		return result, nil
	}

	if view.EventType == "" || view.ProductID == "" || view.EventTime.IsZero() {
		return result, nil
	}

	// Step 4: look up the product and add its details if it exists.
	lookup, err := transformer.lookupProductOnce(ctx, view.ProductID, lookups)

	if err != nil {
		return result, err
	}

	data := line.Bytes()
	if lookup.found {
		data, err = addProductDetails(data, lookup.product)

		if err != nil {
			return result, fmt.Errorf("add details for product %q: %w", view.ProductID, err)
		}
	}

	// Step 5: return one JSON line for Firehose to write to S3.
	result.Data = append(data, '\n')
	result.Result = events.KinesisFirehoseTransformedStateOk
	return result, nil
}

// ---------------------------------------------------------------------

// lookupProductOnce reads from DynamoDB the first time this batch needs a product ID.
func (transformer viewTransformer) lookupProductOnce(
	ctx context.Context,
	productID string,
	lookups map[string]productLookup,
) (productLookup, error) {
	previous, alreadyChecked := lookups[productID]
	if alreadyChecked {
		return previous, nil
	}

	product, productExists, err := transformer.products.GetProduct(ctx, productID)

	if err != nil {
		return productLookup{}, fmt.Errorf("look up product %q: %w", productID, err)
	}

	lookup := productLookup{product: product, found: productExists}
	lookups[productID] = lookup
	return lookup, nil
}

// ---------------------------------------------------------------------

// addProductDetails adds two fields while keeping the rest of the view data.
func addProductDetails(data []byte, product models.Product) ([]byte, error) {
	var fields map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	// Keep numbers from the existing record at their original precision.
	decoder.UseNumber()
	err := decoder.Decode(&fields)

	if err != nil {
		return nil, err
	}

	fields["product_name"] = product.Title
	fields["category"] = product.Category
	return json.Marshal(fields)
}
