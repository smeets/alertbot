package channels

import (
	"context"
	"time"
)

// Alert is a problem notification produced by a trigger.
type Alert struct {
	TriggerName string
	Message     string
	At          time.Time
}

// Channel delivers an Alert to a destination.
type Channel interface {
	Deliver(ctx context.Context, a Alert) error
}
