package main

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/smeets/alertbot/triggers"
)

// prettyPrint writes the configured triggers to w, one line each, with
// their next activation time relative to now.
func prettyPrint(w io.Writer, cfg *Config, rules map[string]triggers.Rule, now time.Time) {
	fmt.Fprintln(w, "Configured triggers:")
	start := time.Now().Truncate(time.Second)
	for _, t := range cfg.Triggers {
		fmt.Fprintf(w, "└─ %s: %s\n", t.Name, describeTrigger(t))

		rule := rules[t.Name]
		var t = start
		for range 3 {
			t2 := rule.Next(t)
			fmt.Fprintf(w, "   └─ next %s\n", t2)
			t = t2
		}

	}
}

func describeTrigger(t TriggerConfig) string {
	var desc string
	switch t.Type {
	case "http":
		method := t.Method
		if method == "" {
			method = "GET"
		}
		desc = fmt.Sprintf("http %s %s", method, t.URL)
	case "file":
		if t.S3 != nil {
			desc = fmt.Sprintf("file %s, max-age %s (%s)", t.Path, t.MaxAgeStr, t.S3.Endpoint)
		} else {
			desc = fmt.Sprintf("file %s, max-age %s", t.Path, t.MaxAgeStr)
		}
	default:
		desc = t.Type
	}
	var sched = t.Schedule
	if !strings.HasPrefix(sched, "@") {
		sched = fmt.Sprintf("every %s", t.Schedule)
	}
	return fmt.Sprintf("%s, %s", desc, sched)
}
