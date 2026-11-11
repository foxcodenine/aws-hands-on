package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

// This is the S3 notification stored inside an SQS message's body.
// Test notifications use Event; photo-upload notifications use Records.
type imageUploadNotification struct {
	Event   string                 `json:"Event"`
	Records []events.S3EventRecord `json:"Records"`
}

// ---------------------------------------------------------------------

// ProcessImageQueue handles SQS messages containing S3 upload notifications.
// Lambda reads the queue and calls this method with a batch of messages.
func (h *ProductHandler) ProcessImageQueue(ctx context.Context, event events.SQSEvent) (events.SQSEventResponse, error) {

	// Step 1: start with an empty list of failed messages.
	response := events.SQSEventResponse{
		BatchItemFailures: []events.SQSBatchItemFailure{},
	}

	// Step 2: read each message's S3 notification and save its photo details.
	for _, message := range event.Records {
		err := h.processImageMessage(ctx, message)

		if err != nil {
			// Step 3: log the failure and remember which SQS message needs a retry.
			// The loop continues so later messages still get processed.
			slog.Error("image queue message failed", "op", "process_image", "message_id", message.MessageId, "err", err, "request_id", lambdaRequestID(ctx))

			response.BatchItemFailures = append(response.BatchItemFailures, events.SQSBatchItemFailure{
				ItemIdentifier: message.MessageId,
			})
		}
	}

	// Step 4: return the failed message IDs so Lambda can retry those messages.
	// This needs partial batch responses enabled on the queue's Lambda connection.
	// Return nil as the error; an error here would fail the whole batch.
	return response, nil
}

// ---------------------------------------------------------------------

// processImageMessage handles the S3 notification inside one SQS message.
// An error goes back to ProcessImageQueue, which adds this message to its failure list.
func (h *ProductHandler) processImageMessage(ctx context.Context, message events.SQSMessage) error {

	// Step 1: decode the message body's JSON into an S3 notification.
	var notification imageUploadNotification
	err := json.Unmarshal([]byte(message.Body), &notification)

	if err != nil {
		return fmt.Errorf("decode S3 notification: %w", err)
	}

	// Step 2: skip S3's test notification; it has no photo to save.
	// S3 sends it when the queue is configured as a notification destination.
	if notification.Event == "s3:TestEvent" {
		return nil
	}

	// Step 3: report an unexpected message with no S3 records as a failure.
	if len(notification.Records) == 0 {
		return errors.New("message has no S3 records")
	}

	// Step 4: pass the S3 records to the existing photo-saving method.
	// It decodes each object key and saves the photo's key, size and time.
	return h.ProcessImage(ctx, events.S3Event{Records: notification.Records})
}
