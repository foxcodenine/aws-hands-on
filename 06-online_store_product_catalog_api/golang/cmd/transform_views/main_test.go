//go:build unit

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"

	"github.com/aws/aws-lambda-go/events"
)

const missingProductViewJSON = `{"event_type":"product_view","product_id":"missing","event_time":"2026-12-01T10:02:17Z","test":false}`

func TestTransformViewsKeepsMissingProductViewOnOneLine(t *testing.T) {
	// Arrange
	data := `{
  "event_type": "product_view",
  "product_id": "missing",
  "event_time": "2026-12-01T10:02:17Z",
  "test": false
}`
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "valid", Data: []byte(data + "\n")},
		},
	}

	// Act
	response := transformWithSampleProducts(t, event)

	// Assert
	if len(response.Records) != 1 {
		t.Fatalf("got %d results, want 1", len(response.Records))
	}

	record := response.Records[0]
	if record.RecordID != "valid" || record.Result != "Ok" {
		t.Errorf("got ID %q and result %q, want valid and Ok", record.RecordID, record.Result)
	}

	want := missingProductViewJSON + "\n"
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

	response := transformWithSampleProducts(t, event)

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
			{RecordID: "first", Data: []byte(missingProductViewJSON + "\n")},
			{RecordID: "second", Data: []byte("broken")},
			{RecordID: "third", Data: []byte(missingProductViewJSON)},
		},
	}

	response := transformWithSampleProducts(t, event)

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

	response := transformWithSampleProducts(t, event)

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

			response := transformWithSampleProducts(t, event)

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

// ----

func TestTransformViewsAddsProductDetails(t *testing.T) {
	// Arrange
	data := `{"event_type":"product_view","product_id":"prod_001","event_time":"2026-12-01T10:02:17Z","trace_number":9007199254740993}`
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "view", Data: []byte(data)},
		},
	}

	// Act
	response := transformWithSampleProducts(t, event)

	// Assert
	if len(response.Records) != 1 {
		t.Fatalf("got %d results, want 1", len(response.Records))
	}

	record := response.Records[0]
	if record.RecordID != "view" || record.Result != "Ok" {
		t.Errorf("got ID %q and result %q, want view and Ok", record.RecordID, record.Result)
	}

	var view struct {
		ProductID   string      `json:"product_id"`
		ProductName string      `json:"product_name"`
		Category    string      `json:"category"`
		TraceNumber json.Number `json:"trace_number"`
	}
	err := json.Unmarshal(record.Data, &view)

	if err != nil {
		t.Fatal(err)
	}

	if view.ProductName != "Wireless Headphones" || view.Category != "Electronics" {
		t.Errorf("got name %q and category %q, want Wireless Headphones and Electronics", view.ProductName, view.Category)
	}

	if view.ProductID != "prod_001" || view.TraceNumber != "9007199254740993" {
		t.Errorf("original view fields changed: %+v", view)
	}

	if !bytes.HasSuffix(record.Data, []byte("\n")) {
		t.Errorf("data has no trailing newline: %q", record.Data)
	}
}

// ----

func TestTransformViewsFailsTheBatchOnLookupError(t *testing.T) {
	// Arrange
	lookupErr := errors.New("database unavailable")
	transformer := viewTransformer{products: failingProductReader{err: lookupErr}}
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "test-view", Data: []byte(`{"test":true}`)},
			{RecordID: "view", Data: []byte(missingProductViewJSON)},
		},
	}

	// Act
	response, err := transformer.transformViews(context.Background(), event)

	// Assert
	if !errors.Is(err, lookupErr) {
		t.Errorf("got error %v, want %v", err, lookupErr)
	}

	if len(response.Records) != 0 {
		t.Errorf("got %d records, want no partial batch", len(response.Records))
	}
}

// ----

func TestTransformViewsReusesProductLookupsWithinEachBatch(t *testing.T) {
	// Arrange
	products := &countingProductReader{
		repo:  repository.NewMemoryProductRepository(),
		calls: make(map[string]int),
	}
	transformer := viewTransformer{products: products}
	ctx := context.Background()
	foundView := `{"event_type":"product_view","product_id":"prod_001","event_time":"2026-12-01T10:02:17Z"}`
	event := events.KinesisFirehoseEvent{
		Records: []events.KinesisFirehoseEventRecord{
			{RecordID: "found-1", Data: []byte(foundView)},
			{RecordID: "missing-1", Data: []byte(missingProductViewJSON)},
			{RecordID: "found-2", Data: []byte(foundView)},
			{RecordID: "missing-2", Data: []byte(missingProductViewJSON)},
		},
	}

	// Act
	response, err := transformer.transformViews(ctx, event)

	// Assert
	if err != nil {
		t.Fatal(err)
	}

	if len(response.Records) != 4 {
		t.Fatalf("got %d results, want 4", len(response.Records))
	}

	if products.calls["prod_001"] != 1 || products.calls["missing"] != 1 {
		t.Errorf("lookup calls = %v, want one per product ID", products.calls)
	}

	for _, record := range []events.KinesisFirehoseResponseRecord{response.Records[0], response.Records[2]} {
		var details struct {
			ProductName string `json:"product_name"`
			Category    string `json:"category"`
		}
		err := json.Unmarshal(record.Data, &details)

		if err != nil {
			t.Fatal(err)
		}

		if record.Result != "Ok" || details.ProductName != "Wireless Headphones" || details.Category != "Electronics" {
			t.Errorf("record %q got %q with details %+v, want Ok and both product fields", record.RecordID, record.Result, details)
		}
	}

	for _, record := range []events.KinesisFirehoseResponseRecord{response.Records[1], response.Records[3]} {
		if record.Result != "Ok" || string(record.Data) != missingProductViewJSON+"\n" {
			t.Errorf("record %q got %q with data %q, want Ok and the view without product details", record.RecordID, record.Result, record.Data)
		}
	}

	// The same handler starts with fresh lookup results on its next invocation.
	_, err = transformer.transformViews(ctx, event)

	if err != nil {
		t.Fatal(err)
	}

	if products.calls["prod_001"] != 2 || products.calls["missing"] != 2 {
		t.Errorf("lookup calls after two batches = %v, want two per product ID", products.calls)
	}
}

// ----

type countingProductReader struct {
	repo  *repository.MemoryProductRepository
	calls map[string]int
}

func (reader *countingProductReader) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	reader.calls[id]++
	return reader.repo.GetProduct(ctx, id)
}

// ----

type failingProductReader struct {
	err error
}

func (reader failingProductReader) GetProduct(context.Context, string) (models.Product, bool, error) {
	return models.Product{}, false, reader.err
}

// ----

func transformWithSampleProducts(t *testing.T, event events.KinesisFirehoseEvent) events.KinesisFirehoseResponse {
	t.Helper()
	transformer := viewTransformer{products: repository.NewMemoryProductRepository()}
	response, err := transformer.transformViews(context.Background(), event)

	if err != nil {
		t.Fatal(err)
	}

	return response
}
