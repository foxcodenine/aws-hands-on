package activity

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
)

// FirehoseSender sends product views to one delivery stream.
type FirehoseSender struct {
	client     *firehose.Client
	streamName string
}

var _ Sender = (*FirehoseSender)(nil)

// NewFirehoseSender uses the given client and delivery stream.
func NewFirehoseSender(client *firehose.Client, streamName string) *FirehoseSender {
	return &FirehoseSender{
		client:     client,
		streamName: streamName,
	}
}

// ----

// Send writes one product view to Firehose.
func (s *FirehoseSender) Send(ctx context.Context, view View) error {
	data, err := json.Marshal(view)

	if err != nil {
		return fmt.Errorf("encode product view: %w", err)
	}

	// Firehose concatenates records in S3. Keep each view on its own line.
	data = append(data, '\n')

	_, err = s.client.PutRecord(ctx, &firehose.PutRecordInput{
		DeliveryStreamName: aws.String(s.streamName),
		Record:             &types.Record{Data: data},
	})

	if err != nil {
		return fmt.Errorf("put product view in Firehose: %w", err)
	}

	return nil
}
