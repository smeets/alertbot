package triggers

import (
	"context"
	"time"
)

// Result is the outcome of firing a Rule.
type Result struct {
	Problem bool
	Message string
}

// Rule is a scheduled check: Next yields the next activation time after t,
// and Fire executes the check.
type Rule interface {
	Next(t time.Time) time.Time
	Fire(ctx context.Context) (Result, error)
}

var (
	_ Rule = (*HTTP)(nil)
	_ Rule = (*File)(nil)
)
