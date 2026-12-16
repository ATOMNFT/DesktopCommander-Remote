package main

import (
	"strings"
	"testing"
	"time"
)

func TestAgentView(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		last               string
		active, restarting bool
		due                time.Time
		want               trayState
	}{
		{"Stopped", false, false, time.Time{}, trayStopped},
		{"Agent running", true, false, time.Time{}, trayRunning},
		{"Exited (code 1)", false, false, now.Add(3 * time.Second), trayPending},
		{"Recovering", false, false, time.Time{}, trayRecovering},
		{"Restarting", true, true, time.Time{}, trayRecovering},
		{"Exited (code 1)", false, false, time.Time{}, trayFailed},
		{"Launch failed: process creation error", false, false, time.Time{}, trayFailed},
		{"Stop failed", true, false, time.Time{}, trayFailed},
		{"Stopping", true, false, time.Time{}, trayStopped},
	} {
		v := agentView(now, c.due, c.last, c.active, c.restarting, 1, 3)
		if v.State != c.want || !strings.Contains(v.Tip, "Remote access: Not verified") {
			t.Errorf("%+v: %+v", c, v)
		}
	}
	v := agentView(now, now.Add(1500*time.Millisecond), "Exited (code 1)", false, false, 1, 3)
	if !strings.Contains(v.Tip, "attempt 2/3 in 2s") {
		t.Fatal(v)
	}
}
