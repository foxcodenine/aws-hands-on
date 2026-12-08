// This handler prepares each batch of product views Firehose delivers to S3.
// It drops test views, marks invalid records as failed, and adds product details when available.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"06-online_store_product_catalog_api/internal/activity"
	"06-online_store_product_catalog_api/internal/models"

	"github.com/aws/aws-lambda-go/events"
)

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

// ----

// transformViews collects one result per record so Firehose can match it to the input by ID.
func (transformer viewTransformer) transformViews(ctx context.Context, event events.KinesisFirehoseEvent) (events.KinesisFirehoseResponse, error) {
	// Step 1. Prepare the response and start fresh product lookups for the batch.
	response := events.KinesisFirehoseResponse{
		Records: make([]events.KinesisFirehoseResponseRecord, 0, len(event.Records)),
	}
	lookups := make(map[string]productLookup)

	// Step 2. Process each record in order and collect its result.
	for _, record := range event.Records {
		result, err := transformer.transformRecord(ctx, record, lookups)

		if err != nil {
			// Firehose can retry the batch when the handler returns an error.
			return events.KinesisFirehoseResponse{}, err
		}

		response.Records = append(response.Records, result)
	}

	return response, nil
}

// ----

// transformRecord checks one view and adds product details when available.
func (transformer viewTransformer) transformRecord(
	ctx context.Context,
	record events.KinesisFirehoseEventRecord,
	lookups map[string]productLookup,
) (events.KinesisFirehoseResponseRecord, error) {
	// Step 1. Start with a failed result that keeps the original ID and data.
	result := events.KinesisFirehoseResponseRecord{
		RecordID: record.RecordID,
		Data:     record.Data,
		Result:   events.KinesisFirehoseTransformedStateProcessingFailed,
	}

	// Step 2. Put the JSON on one line and read the view fields.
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

	// Step 3. Drop test views first, then check the required fields.
	if view.Test {
		result.Result = events.KinesisFirehoseTransformedStateDropped
		return result, nil
	}

	if view.EventType == "" || view.ProductID == "" || view.EventTime.IsZero() {
		return result, nil
	}

	// Step 4. Add product details if found. Keep the view if the product is missing.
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

	// Step 5. End with a newline so each view gets its own line in S3.
	result.Data = append(data, '\n')
	result.Result = events.KinesisFirehoseTransformedStateOk
	return result, nil
}

// ----

// lookupProductOnce remembers both found and missing products for this batch.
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

// ----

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
