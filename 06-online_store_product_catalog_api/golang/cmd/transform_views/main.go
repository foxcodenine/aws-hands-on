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

// ----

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

// ----

// productReader is the single repository operation used to add product details.
type productReader interface {
	GetProduct(ctx context.Context, id string) (models.Product, bool, error)
}

type viewTransformer struct {
	products productReader
}

// ----

// transformViews processes a batch of product views for Firehose.
// 1. Receive a batch. Each record has an ID and raw data.
// 2. Drop test views, check required fields and add product details to valid views.
// 3. Return one response with a slice of records, each with its original ID, status and data.
// response.Records = [
//
//	{ RecordID: "record-1", Result: "Ok",               Data: ... },
//	{ RecordID: "record-2", Result: "ProcessingFailed", Data: ... },
//
// ]
func (transformer viewTransformer) transformViews(ctx context.Context, event events.KinesisFirehoseEvent) (events.KinesisFirehoseResponse, error) {
	// Step 1: start with an empty list that has room for every result.
	response := events.KinesisFirehoseResponse{
		Records: make([]events.KinesisFirehoseResponseRecord, 0, len(event.Records)),
	}

	for _, record := range event.Records {
		// Step 2: keep the ID so Firehose can match this result to its input.
		result := events.KinesisFirehoseResponseRecord{
			RecordID: record.RecordID,
			Data:     record.Data,
		}

		// Step 3: check the JSON and write it on one line in a temporary buffer.
		var line bytes.Buffer
		err := json.Compact(&line, record.Data)

		// Step 4: read the product-view fields if the JSON is valid.
		var view activity.View
		if err == nil {
			err = json.Unmarshal(line.Bytes(), &view)
		}

		// Step 5: drop test views before checking the required fields.
		switch {
		case err != nil:
			result.Result = events.KinesisFirehoseTransformedStateProcessingFailed
		case view.Test:
			result.Result = events.KinesisFirehoseTransformedStateDropped
		case view.EventType == "" || view.ProductID == "" || view.EventTime.IsZero():
			result.Result = events.KinesisFirehoseTransformedStateProcessingFailed
		default:
			// Look up products only for views that will be delivered.
			product, found, err := transformer.products.GetProduct(ctx, view.ProductID)

			if err != nil {
				return events.KinesisFirehoseResponse{}, fmt.Errorf("look up product %q: %w", view.ProductID, err)
			}

			data := line.Bytes()
			if found {
				data, err = addProductDetails(data, product)

				if err != nil {
					return events.KinesisFirehoseResponse{}, fmt.Errorf("add details for product %q: %w", view.ProductID, err)
				}
			}

			result.Data = append(data, '\n')
			result.Result = events.KinesisFirehoseTransformedStateOk
		}

		// Step 6: add this record's result and move on to the next record.
		response.Records = append(response.Records, result)
	}

	// Step 7: send all the results back to Firehose.
	return response, nil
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
