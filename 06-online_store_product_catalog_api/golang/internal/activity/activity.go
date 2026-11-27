package activity

import (
	"context"
	"time"
)

// View records a successful product read.
type View struct {
	EventTime time.Time `json:"event_time"`
	EventType string    `json:"event_type"`
	ProductID string    `json:"product_id"`
	RequestID string    `json:"request_id"`
	Test      bool      `json:"test"`
}

// Sender sends product views.
type Sender interface {
	Send(ctx context.Context, view View) error
}
