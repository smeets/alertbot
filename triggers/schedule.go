package triggers

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

// schedule yields the next activation time after t.
type schedule interface {
	Next(t time.Time) time.Time
}

// parseSchedule converts a standard 5-field crontab expression (e.g.
// "0 * * * *", "*/10 9-17 * * 1-5") into a schedule.
func parseSchedule(s string) (schedule, error) {
	sched, err := cron.ParseStandard(s)
	if err != nil {
		return nil, fmt.Errorf("invalid schedule %q: must be a crontab expression (e.g. 0 * * * *): %w", s, err)
	}
	return sched, nil
}
