package main

import (
	"fmt"
	"strings"
	"time"
)

type trayState string

const (
	trayRunning    trayState = "running"
	trayStopped    trayState = "stopped"
	trayPending    trayState = "pending"
	trayRecovering trayState = "recovering"
	trayFailed     trayState = "failed"
)

type trayView struct {
	State      trayState
	Label, Tip string
}

func agentView(now, due time.Time, last string, active, restarting bool, retries, max int) trayView {
	v := trayView{State: trayStopped, Label: "Agent stopped"}
	switch {
	case restarting || last == "Starting" || last == "Recovering" || last == "Restarting":
		v.State, v.Label = trayRecovering, "Agent starting / recovering"
	case !due.IsZero():
		v.State, v.Label = trayPending, recoveryStatus(now, due, retries, max)
	case last == "Stopping":
		v.Label = "Agent stopping"
	case strings.HasPrefix(last, "Exited (code") || strings.HasPrefix(last, "Launch failed") || last == "Stop failed" || last == "Recovery limit reached":
		v.State, v.Label = trayFailed, "Agent failure: "+last
	case active:
		v.State, v.Label = trayRunning, "Agent running"
	}
	v.Tip = fmt.Sprintf("%s\nRemote access: Not verified", v.Label)
	return v
}
