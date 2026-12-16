//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var history = newHistory()
var historyError string
var historyBlocked bool
var historyText uintptr
var historyVisible bool
var historyView string
var historyCheckpoint time.Time
var shutdownRequested bool

func historyPath() string { return filepath.Join(configDir(), "session-history.json") }
func initHistory() {
	var e error
	history, e = loadHistory(historyPath())
	if e != nil {
		historyBlocked = true
		historyError = "History file could not be loaded; original preserved: " + e.Error()
		logEvent(historyError)
		return
	}
	history.reconcile(time.Now())
	persistHistory()
}

// Caller holds mu or is initializing before agent startup.
func persistHistory() {
	if historyBlocked {
		return
	}
	now := time.Now()
	history.prune(now)
	if e := history.save(historyPath()); e != nil {
		if historyError == "" {
			logEvent("History save failed: " + e.Error())
		}
		historyError = e.Error()
	} else {
		historyError = ""
	}
	historyCheckpoint = now
}
func historyRecord(t string) {
	now := time.Now()
	kind := "Agent / recovery"
	switch {
	case strings.HasPrefix(t, "Recovery attempt "):
		kind = "Recovery attempt"
	case t == "Remote access: Verified":
		kind = "Remote verified"
	case strings.HasPrefix(t, "Remote "):
		kind = "Remote verification"
	}
	history.event(now, kind, t)
	persistHistory()
}
func showHistoryPanel(on bool) {
	historyVisible = on
	showLogControls(!on && !showTimeline)
	for _, id := range []uintptr{40, 41, 42, 43, 44} {
		call(u, "ShowWindow", controls[id], uintptr(boolInt(on)*5))
	}
	for _, id := range []uintptr{24, 17, 25, 18} {
		call(u, "ShowWindow", controls[id], uintptr(boolInt(!on)*5))
	}
	call(u, "ShowWindow", historyText, uintptr(boolInt(on)*5))
	call(u, "ShowWindow", logText, uintptr(boolInt(!on && !showTimeline)*5))
	call(u, "ShowWindow", timelineText, uintptr(boolInt(!on && showTimeline)*5))
	if on {
		mu.Lock()
		days := history.RetentionDays
		mu.Unlock()
		call(u, "SetWindowTextW", controls[41], ptr(w(strconv.Itoa(days))))
	}
}
func historyCommand(id uintptr) {
	switch id {
	case 29:
		showHistoryPanel(true)
	case 42:
		days := readNumber(41)
		if days < 1 || days > 3650 {
			alert("Retention must be 1-3650 days.")
			return
		}
		if call(u, "MessageBoxW", hwnd, ptr(w("Apply retention? Older records may be permanently removed. Lifetime totals are preserved.")), ptr(w("History retention")), 0x24) != 6 {
			return
		}
		mu.Lock()
		history.RetentionDays = days
		persistHistory()
		e := historyError
		mu.Unlock()
		if e != "" {
			alert(e)
		}
	case 43:
		mu.Lock()
		path := filepath.Join(configDir(), "session-history-"+time.Now().Format("20060102-150405.000")+".csv")
		e := history.export(path, time.Now())
		mu.Unlock()
		if e != nil {
			alert(e.Error())
		} else {
			alert("Exported to:\n" + path)
		}
	case 44:
		mu.Lock()
		busy := child != 0 || !recoveryDue.IsZero() || restartPending || historyBlocked
		mu.Unlock()
		if busy {
			alert("Stop the agent and cancel recovery before clearing history. A history load error also prevents clearing.")
			return
		}
		if call(u, "MessageBoxW", hwnd, ptr(w("Permanently clear session history and lifetime counters? Activity log and existing CSV exports are not deleted.")), ptr(w("Clear history")), 0x24) != 6 {
			return
		}
		mu.Lock()
		if child != 0 || !recoveryDue.IsZero() || restartPending {
			mu.Unlock()
			return
		}
		days := history.RetentionDays
		history = newHistory()
		history.RetentionDays = days
		persistHistory()
		e := historyError
		mu.Unlock()
		if e != "" {
			alert(e)
		} else {
			alert("Session history cleared.")
		}
	}
}
func historyDisplayLocked(now time.Time) string {
	if a := history.active(); a != nil && now.Sub(historyCheckpoint) >= 30*time.Second {
		history.checkpoint(now)
		persistHistory()
	}
	if !historyVisible {
		return ""
	}
	v := history.render(now)
	if historyError != "" {
		v = fmt.Sprintf("HISTORY STORAGE WARNING: %s\r\n\r\n", historyError) + v
	}
	return v
}
