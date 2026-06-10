package channels

import (
	"context"
	"fmt"
	"io"
	"os"
)

// Stdout writes a one-line alert to an io.Writer (defaults to os.Stdout).
type Stdout struct {
	W io.Writer
}

func NewStdout() *Stdout {
	return &Stdout{W: os.Stdout}
}

func (s *Stdout) Deliver(_ context.Context, a Alert) error {
	_, err := fmt.Fprintf(s.W, "[ALERT] %s %s: %s\n", a.At.Format("2006-01-02T15:04:05Z07:00"), a.TriggerName, a.Message)
	return err
}
