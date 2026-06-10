package triggers

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// HTTP is a Rule that fires an HTTP request on a schedule and reports a
// problem when the response status does not match the expected code (or any
// 2xx when ExpectStatus is 0).
type HTTP struct {
	URL          string
	Method       string
	ExpectStatus int
	Timeout      time.Duration

	sched  schedule
	client *http.Client
}

// NewHTTP returns an HTTP rule. method defaults to GET, timeout to 10s.
func NewHTTP(url, method string, expectStatus int, timeout time.Duration, scheduleExpr string) (*HTTP, error) {
	sched, err := parseSchedule(scheduleExpr)
	if err != nil {
		return nil, err
	}
	if method == "" {
		method = http.MethodGet
	}
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	return &HTTP{
		URL:          url,
		Method:       method,
		ExpectStatus: expectStatus,
		Timeout:      timeout,
		sched:        sched,
		client:       &http.Client{Timeout: timeout},
	}, nil
}

func (h *HTTP) Next(t time.Time) time.Time {
	return h.sched.Next(t)
}

func (h *HTTP) Fire(ctx context.Context) (Result, error) {
	req, err := http.NewRequestWithContext(ctx, h.Method, h.URL, nil)
	if err != nil {
		return Result{Problem: true, Message: fmt.Sprintf("build request: %v", err)}, nil
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return Result{Problem: true, Message: fmt.Sprintf("request failed: %v", err)}, nil
	}
	resp.Body.Close()

	if h.ExpectStatus != 0 {
		if resp.StatusCode != h.ExpectStatus {
			return Result{
				Problem: true,
				Message: fmt.Sprintf("expected status %d, got %d from %s", h.ExpectStatus, resp.StatusCode, h.URL),
			}, nil
		}
		return Result{}, nil
	}

	// Default: any 2xx is healthy.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{
			Problem: true,
			Message: fmt.Sprintf("non-2xx status %d from %s", resp.StatusCode, h.URL),
		}, nil
	}
	return Result{}, nil
}
