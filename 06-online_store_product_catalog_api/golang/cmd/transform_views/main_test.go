//go:build unit

package main

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestTransformViewsReturnsValidJSONOnOneLine(t *testing.T) {
	// Arrange
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "valid", Data: []byte("{\n  \"product_id\": \"prod_001\"\n}\n")},
		},
	}

	// Act
	response := transformViews(event)

	// Assert
	if len(response.Records) != 1 {
		t.Fatalf("got %d results, want 1", len(response.Records))
	}

	record := response.Records[0]
	if record.RecordID != "valid" || record.Result != "Ok" {
		t.Errorf("got ID %q and result %q, want valid and Ok", record.RecordID, record.Result)
	}

	want := "{\"product_id\":\"prod_001\"}\n"
	if string(record.Data) != want {
		t.Errorf("data = %q, want %q", record.Data, want)
	}
}

// ----

func TestTransformViewsKeepsInvalidJSON(t *testing.T) {
	badJSON := "{\"product_id\":\n"
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "invalid", Data: []byte(badJSON)},
		},
	}

	response := transformViews(event)

	if len(response.Records) != 1 {
		t.Fatalf("got %d results, want 1", len(response.Records))
	}

	record := response.Records[0]
	if record.RecordID != "invalid" || record.Result != "ProcessingFailed" {
		t.Errorf("got ID %q and result %q, want invalid and ProcessingFailed", record.RecordID, record.Result)
	}

	if string(record.Data) != badJSON {
		t.Errorf("data = %q, want original bytes %q", record.Data, badJSON)
	}
}

// ----

func TestTransformViewsReturnsEveryRecordInMixedBatch(t *testing.T) {
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "first", Data: []byte("{}\n")},
			{RecordID: "second", Data: []byte("broken")},
			{RecordID: "third", Data: []byte("{}")},
		},
	}

	response := transformViews(event)

	if len(response.Records) != len(event.Records) {
		t.Fatalf("got %d results, want %d", len(response.Records), len(event.Records))
	}

	wantResults := []string{"Ok", "ProcessingFailed", "Ok"}
	for i, record := range response.Records {
		wantID := event.Records[i].RecordID
		if record.RecordID != wantID || record.Result != wantResults[i] {
			t.Errorf("record %d got ID %q and result %q, want %q and %q", i, record.RecordID, record.Result, wantID, wantResults[i])
		}
	}
}
