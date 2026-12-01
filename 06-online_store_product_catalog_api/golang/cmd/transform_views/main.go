package main

import (
	"bytes"
	"encoding/json"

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
// 2. Check each record's JSON and mark it Ok or ProcessingFailed.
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

		// Step 4: keep the original bytes on failure. On success, add a newline for S3.
		if err != nil {
			result.Result = events.KinesisFirehoseTransformedStateProcessingFailed
		} else {
			line.WriteByte('\n')
			result.Data = line.Bytes()
			result.Result = events.KinesisFirehoseTransformedStateOk
		}

		// Step 5: add this record's result and move on to the next record.
		response.Records = append(response.Records, result)
	}

	// Step 6: send all the results back to Firehose.
	return response
}
