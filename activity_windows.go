//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

var activityMu sync.Mutex
var activityError string
var logLimit int = 5
var logBackups int = 5
var logLevels = []string{"All", "INFO", "SUCCESS", "WARN", "ERROR"}
var logCategories = []string{"All", "Agent", "Recovery", "Verification", "Application"}

func addLogControls() {
	control("EDIT", "", 0x800000|0x80, 24, 398, 240, 25, 50)
	call(u, "SendMessageW", controls[50], 0x1501, 1, ptr(w("Search activity log...")))
	control("COMBOBOX", "", 3|0x200000, 272, 398, 110, 140, 51)
	control("COMBOBOX", "", 3|0x200000, 390, 398, 145, 150, 52)
	for i, vals := range [][]string{logLevels, logCategories} {
		for _, v := range vals {
			call(u, "SendMessageW", controls[uintptr(51+i)], 0x143, 0, ptr(w(v)))
		}
		call(u, "SendMessageW", controls[uintptr(51+i)], 0x14e, 0, 0)
	}
	control("BUTTON", "Auto-scroll", 3, 545, 398, 160, 25, 53)
	check(53, true)
	control("STATIC", "Max MB / backups", 0, 24, 552, 145, 24, 54)
	control("EDIT", fmt.Sprint(logLimit), 0x800000|0x2000, 170, 550, 46, 25, 55)
	control("EDIT", fmt.Sprint(logBackups), 0x800000|0x2000, 224, 550, 46, 25, 56)
	control("BUTTON", "Apply", 0, 280, 550, 80, 27, 57)
	control("BUTTON", "Export filtered", 0, 370, 550, 155, 27, 58)
	control("BUTTON", "Clear logs", 0, 535, 550, 173, 27, 59)
	call(u, "MoveWindow", logText, 24, 430, 684, 112, 1)
	call(u, "SendMessageW", logText, 0xc5, 1000000, 0)
}
func showLogControls(on bool) {
	for id := uintptr(50); id <= 59; id++ {
		call(u, "ShowWindow", controls[id], uintptr(boolInt(on)*5))
	}
}
func logQuery() string {
	var b [512]uint16
	call(u, "GetWindowTextW", controls[50], ptr(&b), 512)
	return syscall.UTF16ToString(b[:])
}
func selection(id uintptr, values []string) string {
	i := int(call(u, "SendMessageW", controls[id], 0x147, 0, 0))
	if i < 0 || i >= len(values) {
		return "All"
	}
	return values[i]
}
func filteredActivity() (string, error) {
	activityMu.Lock()
	defer activityMu.Unlock()
	b, e := os.ReadFile(logPath(configDir()))
	if os.IsNotExist(e) {
		e = nil
	}
	if e != nil {
		return "", e
	}
	return filterLog(string(b), logQuery(), selection(51, logLevels), selection(52, logCategories)), nil
}
func refreshActivity() {
	if showTimeline || historyVisible || controls[50] == 0 {
		return
	}
	v, e := filteredActivity()
	activityMu.Lock()
	warn := activityError
	activityMu.Unlock()
	if e != nil {
		v = e.Error()
	}
	if warn != "" {
		v = "LOG WARNING: " + warn + "\r\n" + v
	}
	if len(v) > 250000 {
		v = v[len(v)-250000:]
		if i := strings.Index(v, "\n"); i >= 0 {
			v = v[i+1:]
		}
	}
	if v == lastLog {
		return
	}
	lastLog = v
	first := call(u, "SendMessageW", logText, 0xce, 0, 0)
	call(u, "SetWindowTextW", logText, ptr(w(v)))
	if checked(53) {
		call(u, "SendMessageW", logText, 0xb1, ^uintptr(0), ^uintptr(0))
		call(u, "SendMessageW", logText, 0xb7, 0, 0)
	} else {
		call(u, "SendMessageW", logText, 0xb6, 0, first)
	}
}
func activityCommand(id uintptr) {
	switch id {
	case 57:
		a, b := readNumber(55), readNumber(56)
		if a < 1 || a > 50 || b < 1 || b > 20 {
			alert("Max size 1–50 MB; backups 1–20.")
			return
		}
		activityMu.Lock()
		logLimit, logBackups = a, b
		for i := b + 1; i <= 20; i++ {
			if e := os.Remove(fmt.Sprintf("%s.%d", logPath(configDir()), i)); e != nil && !os.IsNotExist(e) {
				activityError = e.Error()
			}
		}
		activityMu.Unlock()
		settings.LogMB = a
		settings.LogBackups = b
		saveSettings()
		logEvent("Activity log settings updated")
	case 58:
		v, e := filteredActivity()
		p := filepath.Join(configDir(), "filtered-"+time.Now().Format("20060102-150405.000")+".log")
		if e == nil {
			e = os.WriteFile(p, []byte(v), 0600)
		}
		if e != nil {
			alert(e.Error())
		} else {
			alert("Exported to:\n" + p)
		}
	case 59:
		if call(u, "MessageBoxW", hwnd, ptr(w("Clear active activity log and rotated backups? Session history and exports remain.")), ptr(w("Clear activity logs")), 0x24) != 6 {
			return
		}
		activityMu.Lock()
		e := clearActivity(logPath(configDir()))
		activityMu.Unlock()
		if e != nil {
			alert(e.Error())
		}
		lastLog = "\x00"
	}
}
