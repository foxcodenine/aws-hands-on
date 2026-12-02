//go:build unit

package main

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

const completeViewJSON = `{"event_type":"product_view","product_id":"prod_001","event_time":"2026-12-01T10:02:17Z","test":false}`

func TestTransformViewsReturnsValidJSONOnOneLine(t *testing.T) {
	// Arrange
	data := `{
  "event_type": "product_view",
  "product_id": "prod_001",
  "event_time": "2026-12-01T10:02:17Z",
  "test": false
}`
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "valid", Data: []byte(data + "\n")},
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

	want := completeViewJSON + "\n"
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
			{RecordID: "first", Data: []byte(completeViewJSON + "\n")},
			{RecordID: "second", Data: []byte("broken")},
			{RecordID: "third", Data: []byte(completeViewJSON)},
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

// ----

func TestTransformViewsDropsTestTrafficBeforeCheckingRequiredFields(t *testing.T) {
	data := `{"test":true}`
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "test-view", Data: []byte(data)},
		},
	}

	response := transformViews(event)

	if len(response.Records) != 1 {
		t.Fatalf("got %d results, want 1", len(response.Records))
	}

	record := response.Records[0]
	if record.RecordID != "test-view" || record.Result != "Dropped" || string(record.Data) != data {
		t.Errorf("got ID %q, result %q and data %q, want test-view, Dropped and original data", record.RecordID, record.Result, record.Data)
	}
}

// ----

func TestTransformViewsRejectsEachMissingRequiredField(t *testing.T) {
	cases := []struct {
		missing string
		data    string
	}{
		{missing: "event_type", data: `{"product_id":"prod_001","event_time":"2026-12-01T10:02:17Z"}`},
		{missing: "product_id", data: `{"event_type":"product_view","event_time":"2026-12-01T10:02:17Z"}`},
		{missing: "event_time", data: `{"event_type":"product_view","product_id":"prod_001"}`},
	}

	for _, test := range cases {
		t.Run(test.missing, func(t *testing.T) {
			event := events.KinesisFirehoseEvent{
				Records: []events.KinesisFirehoseEventRecord{
					{RecordID: "incomplete", Data: []byte(test.data)},
				},
			}

			response := transformViews(event)

			if len(response.Records) != 1 {
				t.Fatalf("got %d results, want 1", len(response.Records))
			}

			record := response.Records[0]
			if record.RecordID != "incomplete" || record.Result != "ProcessingFailed" || string(record.Data) != test.data {
				t.Errorf("got ID %q, result %q and data %q, want incomplete, ProcessingFailed and original data", record.RecordID, record.Result, record.Data)
			}
		})
	}
}
