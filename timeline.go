package main

import (
	"fmt"
	"strings"
	"time"
)

// Recovery history is session-local; the activity log remains persistent.
type recoveryEvent struct {
	At   time.Time
	Text string
}
type recoveryTimeline struct{ Events []recoveryEvent }

func (t *recoveryTimeline) add(at time.Time, text string) {
	t.Events = append(t.Events, recoveryEvent{at, text})
	if len(t.Events) > 200 {
		t.Events = append([]recoveryEvent(nil), t.Events[len(t.Events)-200:]...)
	}
}
func (t *recoveryTimeline) render() string {
	var b strings.Builder
	for _, e := range t.Events {
		fmt.Fprintf(&b, "%s  %s\r\n", e.At.Format("15:04:05"), e.Text)
	}
	return b.String()
}
func recoveryStatus(now, due time.Time, retries, max int) string {
	if due.IsZero() {
		return fmt.Sprintf("Recovery: %d/%d attempts used", retries, max)
	}
	seconds := int(due.Sub(now).Seconds())
	if due.After(now) && due.Sub(now)%time.Second != 0 {
		seconds++
	}
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("Recovery: attempt %d/%d in %ds", retries+1, max, seconds)
}
