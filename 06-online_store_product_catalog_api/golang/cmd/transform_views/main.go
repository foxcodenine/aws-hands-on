package main

import (
	"bytes"
	"encoding/json"

	"06-online_store_product_catalog_api/internal/activity"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

// main registers transformViews as the handler for Firehose batches.
func main() {
	lambda.Start(transformViews)
}

// ----

// transformViews processes a batch of product views for Firehose.
// 1. Receive a batch. Each record has an ID and raw data.
// 2. Drop test views and check that other views have the required fields.
// 3. Return one response with a slice of records, each with its original ID, status and data.
// response.Records = [
//
//	{ RecordID: "record-1", Result: "Ok",               Data: ... },
//	{ RecordID: "record-2", Result: "ProcessingFailed", Data: ... },
//
// ]
func transformViews(event events.KinesisFirehoseEvent) events.KinesisFirehoseResponse {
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
			line.WriteByte('\n')
			result.Data = line.Bytes()
			result.Result = events.KinesisFirehoseTransformedStateOk
		}

		// Step 6: add this record's result and move on to the next record.
		response.Records = append(response.Records, result)
	}

	// Step 7: send all the results back to Firehose.
	return response
}
