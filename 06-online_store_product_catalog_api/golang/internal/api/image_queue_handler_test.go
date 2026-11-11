//go:build unit

package api

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
)

func imageQueueMessage(t *testing.T, id string, event events.S3Event) events.SQSMessage {
	t.Helper()

	body, err := json.Marshal(event)

	if err != nil {
		t.Fatal(err)
	}

	return events.SQSMessage{MessageId: id, Body: string(body)}
}

// ---------------------------------------------------------------------

func TestProcessImageQueueSavesSuccessfulBatch(t *testing.T) {
	// Arrange
	h := newHandler()
	ctx := context.Background()
	first := s3Event("products/prod_001/main.jpg", 2048)
	first.Records = append(first.Records, s3Event("products/prod_002/main.jpg", 4096).Records...)
	event := events.SQSEvent{Records: []events.SQSMessage{
		imageQueueMessage(t, "first", first),
		imageQueueMessage(t, "second", s3Event("products/prod_003/main.jpg", 8192)),
	}}

	// Act
	response, err := h.ProcessImageQueue(ctx, event)

	// Assert
	if err != nil {
		t.Fatal(err)
	}

	if len(response.BatchItemFailures) != 0 {
		t.Fatalf("failures = %v, want none", response.BatchItemFailures)
	}

	checks := []struct {
		ID   string
		Size int64
	}{
		{ID: "prod_001", Size: 2048},
		{ID: "prod_002", Size: 4096},
		{ID: "prod_003", Size: 8192},
	}

	for _, check := range checks {
		product, found, err := h.Repo.GetProduct(ctx, check.ID)

		if err != nil {
			t.Fatal(err)
		}

		if !found || product.ImageKey != "products/"+check.ID+"/main.jpg" || product.ImageSize != check.Size {
			t.Errorf("photo not saved correctly for %s: %+v", check.ID, product)
		}

		if product.Version != 1 || product.ImageUploadedAt != "2026-10-06T10:00:00Z" {
			t.Errorf("version or upload time changed for %s: %+v", check.ID, product)
		}
	}
}

// ---------------------------------------------------------------------

func TestProcessImageQueueReportsOnlyFailedMessages(t *testing.T) {
	h := newHandler()
	ctx := context.Background()
	event := events.SQSEvent{Records: []events.SQSMessage{
		imageQueueMessage(t, "missing-product", s3Event("products/prod_999/main.jpg", 100)),
		imageQueueMessage(t, "good-first", s3Event("products/prod_001/main.jpg", 200)),
		{MessageId: "bad-json", Body: "{"},
		imageQueueMessage(t, "good-last", s3Event("products/prod_002/main.jpg", 300)),
	}}

	response, err := h.ProcessImageQueue(ctx, event)

	if err != nil {
		t.Fatal(err)
	}

	want := []events.SQSBatchItemFailure{
		{ItemIdentifier: "missing-product"},
		{ItemIdentifier: "bad-json"},
	}

	if !reflect.DeepEqual(response.BatchItemFailures, want) {
		t.Errorf("failures = %v, want %v", response.BatchItemFailures, want)
	}

	for _, id := range []string{"prod_001", "prod_002"} {
		product, _, err := h.Repo.GetProduct(ctx, id)

		if err != nil {
			t.Fatal(err)
		}

		if product.ImageKey == "" {
			t.Errorf("%s was not processed after an earlier failure", id)
		}
	}
}

// ---------------------------------------------------------------------

func TestProcessImageQueueSkipsS3TestMessage(t *testing.T) {
	h := NewProductHandler(brokenStore{Err: errors.New("repository must not be called")})
	event := events.SQSEvent{Records: []events.SQSMessage{
		{MessageId: "s3-test", Body: `{"Service":"Amazon S3","Event":"s3:TestEvent","Bucket":"product-images"}`},
	}}

	response, err := h.ProcessImageQueue(context.Background(), event)

	if err != nil || len(response.BatchItemFailures) != 0 {
		t.Fatalf("response = %+v, err = %v, want successful test message", response, err)
	}
}

// ---------------------------------------------------------------------

func TestProcessImageQueueRejectsInvalidNotifications(t *testing.T) {
	cases := []struct {
		Name string
		Body string
	}{
		{Name: "empty body", Body: ""},
		{Name: "malformed JSON", Body: "{"},
		{Name: "null", Body: "null"},
		{Name: "missing records", Body: "{}"},
		{Name: "null records", Body: `{"Records":null}`},
		{Name: "empty records", Body: `{"Records":[]}`},
		{Name: "wrong records type", Body: `{"Records":"wrong"}`},
		{Name: "wrong root type", Body: "[]"},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			h := newHandler()
			event := events.SQSEvent{Records: []events.SQSMessage{
				{MessageId: "invalid", Body: tc.Body},
			}}

			response, err := h.ProcessImageQueue(context.Background(), event)

			if err != nil {
				t.Fatal(err)
			}

			want := []events.SQSBatchItemFailure{{ItemIdentifier: "invalid"}}

			if !reflect.DeepEqual(response.BatchItemFailures, want) {
				t.Errorf("failures = %v, want %v", response.BatchItemFailures, want)
			}
		})
	}
}

// ---------------------------------------------------------------------

func TestProcessImageQueueReportsRepositoryFailures(t *testing.T) {
	h := NewProductHandler(brokenStore{Err: errors.New("DynamoDB unavailable")})
	event := events.SQSEvent{Records: []events.SQSMessage{
		imageQueueMessage(t, "first", s3Event("products/prod_001/main.jpg", 100)),
		imageQueueMessage(t, "second", s3Event("products/prod_002/main.jpg", 200)),
	}}

	response, err := h.ProcessImageQueue(context.Background(), event)

	if err != nil {
		t.Fatal(err)
	}

	want := []events.SQSBatchItemFailure{{ItemIdentifier: "first"}, {ItemIdentifier: "second"}}

	if !reflect.DeepEqual(response.BatchItemFailures, want) {
		t.Errorf("failures = %v, want %v", response.BatchItemFailures, want)
	}
}

// ---------------------------------------------------------------------

func TestProcessImageQueueKeepsDeadlineAcrossMessages(t *testing.T) {
	store := &contextStore{}
	h := NewProductHandler(store)
	deadline := time.Now().Add(10 * time.Second)
	parent, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	parent = lambdacontext.NewContext(parent, &lambdacontext.LambdaContext{AwsRequestID: "queue-request"})
	event := events.SQSEvent{Records: []events.SQSMessage{
		imageQueueMessage(t, "first", s3Event("products/prod_001/main.jpg", 100)),
		imageQueueMessage(t, "second", s3Event("products/prod_002/main.jpg", 200)),
	}}

	response, err := h.ProcessImageQueue(parent, event)

	if err != nil || len(response.BatchItemFailures) != 0 {
		t.Fatalf("response = %+v, err = %v", response, err)
	}

	if len(store.Contexts) != 2 {
		t.Fatalf("repository calls = %d, want 2", len(store.Contexts))
	}

	for _, ctx := range store.Contexts {
		got, ok := ctx.Deadline()

		if !ok || !got.Equal(deadline.Add(-time.Second)) {
			t.Errorf("deadline = %v, want %v", got, deadline.Add(-time.Second))
		}

		if lambdaRequestID(ctx) != "queue-request" {
			t.Error("request ID was lost")
		}

		if !errors.Is(ctx.Err(), context.Canceled) {
			t.Errorf("context error = %v, want canceled after processing", ctx.Err())
		}
	}

	if parent.Err() != nil {
		t.Errorf("parent was canceled: %v", parent.Err())
	}
}
