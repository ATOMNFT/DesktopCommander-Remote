//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var settings = preferences{AutoStart: true, Console: 2, Delay: 5, MaxRetries: 3}
var started, recoveryDue time.Time
var intentional bool
var retryCount, sessionCount, failureCount int
var failureNotice bool
var themeBrush, themeFG, themeBG uintptr
var logText, timelineText, recoveryLabel uintptr
var timeline recoveryTimeline
var lastTimeline string
var showTimeline = true

// Caller holds mu.
func recordRecovery(t string) { timeline.add(time.Now(), t); logEvent(t); historyRecord(t) }

var lastLog string
var lastLogSize int64 = -1
var statusLabel, uptimeLabel uintptr
var controls = map[uintptr]uintptr{}
var gdi = syscallDLL()
var bitmaps = map[uintptr]uintptr{}

func syscallDLL() *syscall.LazyDLL { return syscall.NewLazyDLL("gdi32.dll") }
func configDir() string {
	d := filepath.Join(os.Getenv("LOCALAPPDATA"), "DesktopCommanderRemote")
	os.MkdirAll(d, 0700)
	return d
}
func loadSettings() {
	defaults := preferences{AutoStart: true, Console: 2, Delay: 5, MaxRetries: 3, LogMB: 5, LogBackups: 5}
	settings = defaults
	path := filepath.Join(configDir(), "settings.json")
	b, e := os.ReadFile(path)
	if e == nil {
		settings, e = loadLocalPreferences(b, defaults)
		if e != nil {
			backup := filepath.Join(configDir(), "settings-invalid-"+time.Now().Format("20060102-150405.000")+".json")
			if err := atomicWrite(backup, b); err != nil {
				settingsWriteBlocked = true
				alert("Invalid settings; backup failed. Settings writes disabled for this run.")
			} else {
				alert("Invalid settings preserved in:\n" + backup + "\nUsing defaults.")
			}
		}
	} else if !os.IsNotExist(e) {
		settingsWriteBlocked = true
		alert("Settings could not be read. Settings writes disabled for this run.")
	}
	logLimit, logBackups = settings.LogMB, settings.LogBackups
}

var settingsWriteBlocked bool

func logEvent(t string) {
	activityMu.Lock()
	defer activityMu.Unlock()
	e := appendActivity(logPath(configDir()), time.Now().Format(time.RFC3339)+" "+t+"\n", int64(logLimit)*1024*1024, logBackups)
	if e != nil {
		activityError = e.Error()
	} else {
		activityError = ""
	}
}
func saveSettings() {
	if settingsWriteBlocked {
		alert("Settings writes disabled for this run.")
		return
	}
	b, _ := json.MarshalIndent(settings, "", "  ")
	if e := atomicWrite(filepath.Join(configDir(), "settings.json"), b); e != nil {
		alert(e.Error())
	}
}
func control(class, t string, style uintptr, x, y, width, height int, id uintptr) uintptr {
	h := call(u, "CreateWindowExW", 0, ptr(w(class)), ptr(w(t)), 0x50000000|style, uintptr(x), uintptr(y), uintptr(width), uintptr(height), hwnd, id, call(k, "GetModuleHandleW", 0), 0)
	call(u, "SendMessageW", h, 0x30, call(gdi, "GetStockObject", 17), 1)
	controls[id] = h
	return h
}
func check(id uintptr, v bool) {
	n := uintptr(0)
	if v {
		n = 1
	}
	call(u, "SendMessageW", controls[id], 0xf1, n, 0)
}
func checked(id uintptr) bool { return call(u, "SendMessageW", controls[id], 0xf0, 0, 0) == 1 }
func buildDashboard() {
	control("STATIC", "DESKTOP COMMANDER  /  REMOTE", 0, 24, 16, 680, 28, 100)
	statusLabel = control("STATIC", "Stopped", 0, 24, 54, 680, 24, 101)
	uptimeLabel = control("STATIC", "Session uptime", 0, 24, 82, 680, 24, 102)
	control("STATIC", "Remote access: Not verified", 0, 24, 110, 475, 22, 105)
	control("BUTTON", "Verify remote access", 0, 510, 104, 198, 30, 28)
	control("BUTTON", "Start", 0, 24, 142, 210, 36, 1)
	control("BUTTON", "Stop", 0, 246, 142, 210, 36, 2)
	control("BUTTON", "Restart", 0, 468, 142, 240, 36, 5)
	control("STATIC", "SETTINGS", 0, 24, 195, 320, 22, 103)
	control("BUTTON", "Automatically start launcher", 3, 24, 221, 330, 24, 10)
	control("BUTTON", "Start minimized to tray", 3, 24, 247, 330, 24, 11)
	control("BUTTON", "Recover after unexpected failure", 3, 24, 273, 330, 24, 12)
	control("BUTTON", "Launch at Windows login", 3, 24, 299, 330, 24, 13)
	control("BUTTON", "Failure notifications", 3, 24, 325, 330, 24, 19)
	control("STATIC", "PowerShell (next start)", 0, 380, 195, 325, 22, 104)
	control("BUTTON", "Normal", 9|0x20000, 380, 221, 100, 24, 14)
	control("BUTTON", "Minimized", 9, 480, 221, 115, 24, 15)
	control("BUTTON", "Hidden", 9, 595, 221, 110, 24, 16)
	control("STATIC", "Theme", 0, 380, 254, 90, 24, 106)
	control("COMBOBOX", "", 3|0x200000|0x10000, 480, 251, 225, 120, 20)
	for _, t := range []string{"System", "Light", "Dark"} {
		call(u, "SendMessageW", controls[20], 0x143, 0, ptr(w(t)))
	}
	control("STATIC", "Retry delay (sec)", 0, 380, 285, 160, 24, 107)
	control("EDIT", "", 0x800000|0x2000, 550, 282, 65, 25, 21)
	control("STATIC", "Max retries", 0, 380, 317, 160, 24, 108)
	control("EDIT", "", 0x800000|0x2000, 550, 314, 65, 25, 22)
	control("BUTTON", "Apply", 0, 622, 282, 83, 57, 23)
	control("BUTTON", "Recovery timeline", 0, 24, 358, 165, 30, 26)
	control("BUTTON", "Activity log", 0, 198, 358, 130, 30, 27)
	control("BUTTON", "Session history", 0, 340, 358, 140, 30, 29)
	recoveryLabel = control("STATIC", "Recovery: idle", 0, 490, 350, 218, 44, 109)
	logText = control("EDIT", "", 0x800000|0x200000|0x1000|4|0x40, 24, 398, 684, 180, 30)
	timelineText = control("EDIT", "", 0x800000|0x200000|0x1000|4|0x40, 24, 398, 684, 180, 31)
	historyText = control("EDIT", "", 0x800000|0x200000|0x1000|4|0x40, 24, 398, 684, 180, 32)
	call(u, "SendMessageW", historyText, 0xc5, 1000000, 0)
	call(u, "ShowWindow", logText, 0)
	control("BUTTON", "Export log", 0, 24, 592, 160, 33, 24)
	control("BUTTON", "Open log", 0, 196, 592, 160, 33, 17)
	control("BUTTON", "Reset settings", 0, 368, 592, 160, 33, 25)
	control("BUTTON", "Hide to tray", 0, 540, 592, 168, 33, 18)
	control("STATIC", "Retention (days)", 0, 24, 600, 115, 22, 40)
	control("EDIT", "90", 0x800000|0x2000, 142, 594, 65, 28, 41)
	control("BUTTON", "Apply", 0, 216, 592, 90, 33, 42)
	control("BUTTON", "Export CSV", 0, 318, 592, 175, 33, 43)
	control("BUTTON", "Clear history", 0, 505, 592, 203, 33, 44)
	addLogControls()
	showHistoryPanel(false)
	control("STATIC", "v0.4.0  |  Windows x64", 0, 24, 640, 340, 22, 110)
	control("BUTTON", "Configuration management...", 0, 448, 632, 260, 30, 60)
	syncSettings()
	applyTheme()
	tick()
}
func syncSettings() {
	check(10, settings.AutoStart)
	check(11, settings.Tray)
	check(12, settings.Recover)
	check(13, settings.Startup)
	check(19, settings.Notify)
	syncRadio()
	call(u, "SendMessageW", controls[20], 0x14e, uintptr(settings.Theme), 0)
	call(u, "SetWindowTextW", controls[21], ptr(w(strconv.Itoa(settings.Delay))))
	call(u, "SetWindowTextW", controls[22], ptr(w(strconv.Itoa(settings.MaxRetries))))
}
func applyTheme() {
	dark := settings.Theme == 2
	if settings.Theme == 0 {
		cmd := exec.Command("reg.exe", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "/v", "AppsUseLightTheme")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		b, _ := cmd.Output()
		dark = strings.HasSuffix(strings.TrimSpace(string(b)), "0x0")
	}
	themeBG = 0x00f5f2ef
	themeFG = 0x00352a20
	if dark {
		themeBG = 0x002b231b
		themeFG = 0x00f0e8df
	}
	old := themeBrush
	themeBrush = call(gdi, "CreateSolidBrush", themeBG)
	call(u, "RedrawWindow", hwnd, 0, 0, 0x185)
	if old != 0 {
		call(gdi, "DeleteObject", old)
	}
}
func themeColor(dc uintptr) uintptr {
	if themeBrush == 0 {
		return 0
	}
	call(gdi, "SetTextColor", dc, themeFG)
	call(gdi, "SetBkColor", dc, themeBG)
	return themeBrush
}
func readNumber(id uintptr) int {
	var b [32]uint16
	call(u, "GetWindowTextW", controls[id], ptr(&b), 32)
	n, _ := strconv.Atoi(syscall.UTF16ToString(b[:]))
	return n
}
func refreshLog() { refreshActivity() }
func exportLog() {
	activityMu.Lock()
	b, e := os.ReadFile(filepath.Join(configDir(), "activity.log"))
	activityMu.Unlock()
	if e != nil {
		alert(e.Error())
		return
	}
	path := filepath.Join(configDir(), "diagnostics-"+time.Now().Format("20060102-150405")+".log")
	if e = os.WriteFile(path, b, 0600); e != nil {
		alert(e.Error())
		return
	}
	alert("Exported to:\n" + path)
}
func syncRadio() {
	for _, id := range []uintptr{14, 15, 16} {
		check(id, (id == 14 && settings.Console == 1) || (id == 15 && settings.Console == 2) || (id == 16 && settings.Console == 0))
	}
}
func showDashboard() { call(u, "ShowWindow", hwnd, 9); call(u, "SetForegroundWindow", hwnd); tick() }
func tick() {
	mu.Lock()
	active := child != 0
	elapsed := time.Duration(0)
	if active {
		elapsed = time.Since(started)
	}
	recoverNow := !active && !recoveryDue.IsZero() && time.Now().After(recoveryDue) && settings.Recover
	if recoverNow && retryCount >= settings.MaxRetries {
		recoveryDue = time.Time{}
		recoverNow = false
		last = "Recovery limit reached"
		recordRecovery("Recovery limit reached")
	}
	if recoverNow {
		last = "Recovering"
		recoveryDue = time.Time{}
		retryCount++
		recordRecovery(fmt.Sprintf("Recovery attempt %d/%d started", retryCount, settings.MaxRetries))
	}
	recovering := !recoveryDue.IsZero()
	pollVerificationLocked(time.Now())
	remote := verificationDetailLocked(time.Now())
	st := currentViewLocked().Label
	updateTrayLocked(false)
	notice := failureNotice
	failureNotice = false
	retries := retryCount
	sessions := sessionCount
	failures := failureCount
	timelineView := timeline.render()
	historyPanel := historyDisplayLocked(time.Now())
	recoveryView := recoveryStatus(time.Now(), recoveryDue, retryCount, settings.MaxRetries)
	mu.Unlock()
	if historyVisible && historyPanel != historyView {
		historyView = historyPanel
		firstLine := call(u, "SendMessageW", historyText, 0xce, 0, 0)
		call(u, "SetWindowTextW", historyText, ptr(w(historyPanel)))
		call(u, "SendMessageW", historyText, 0xb6, 0, firstLine)
	}
	call(u, "SetWindowTextW", controls[105], ptr(w(remote)))
	call(u, "EnableWindow", controls[28], uintptr(boolInt(active)))
	if timelineView != lastTimeline {
		lastTimeline = timelineView
		call(u, "SetWindowTextW", timelineText, ptr(w(timelineView)))
		call(u, "SendMessageW", timelineText, 0xb1, ^uintptr(0), ^uintptr(0))
		call(u, "SendMessageW", timelineText, 0xb7, 0, 0)
	}
	call(u, "SetWindowTextW", recoveryLabel, ptr(w(recoveryView)))
	if notice && settings.Notify {
		n := iconData
		n.Flags = 0x10
		copy(n.Info[:], syscall.StringToUTF16("Launcher exited unexpectedly. Check activity log."))
		copy(n.InfoTitle[:], syscall.StringToUTF16("Desktop Commander Remote"))
		n.InfoFlags = 2
		call(s, "Shell_NotifyIconW", 1, ptr(&n))
	}
	refreshLog()
	if recoverNow {
		startAgent(true)
		return
	}
	call(u, "SetWindowTextW", statusLabel, ptr(w(st)))
	n := int(elapsed.Seconds())
	call(u, "SetWindowTextW", uptimeLabel, ptr(w(fmt.Sprintf("Uptime: %02d:%02d:%02d   |   Starts: %d   Failures: %d   Retries: %d", n/3600, n/60%60, n%60, sessions, failures, retries))))
	a, b := uintptr(0), uintptr(1)
	if active {
		a, b = 1, 0
	}
	if recovering {
		a = 1
		call(u, "SetWindowTextW", controls[2], ptr(w("Cancel recovery")))
	} else {
		call(u, "SetWindowTextW", controls[2], ptr(w("Stop")))
	}
	call(u, "EnableWindow", controls[1], b)
	call(u, "EnableWindow", controls[2], a)
}
func handleCommand(id uintptr) {
	switch id {
	case 60:
		configurationMenu()
	case 57, 58, 59:
		activityCommand(id)
	case 50, 51, 52, 53, 55, 56:
		return
	case 29, 42, 43, 44:
		historyCommand(id)
	case 28:
		beginVerification()
	case 1:
		mu.Lock()
		retryCount = 0
		mu.Unlock()
		start()
	case 2:
		stop(false)
		update()
	case 5:
		mu.Lock()
		retryCount = 0
		mu.Unlock()
		mu.Lock()
		a := child != 0
		mu.Unlock()
		if a {
			stop(true)
			update()
		} else {
			start()
		}
	case 10, 11, 12, 13, 14, 15, 16, 19:
		mu.Lock()
		settings.Notify = checked(19)
		settings.AutoStart = checked(10)
		settings.Tray = checked(11)
		settings.Recover = checked(12)
		if !settings.Recover {
			if !recoveryDue.IsZero() {
				recordRecovery("Pending recovery canceled: recovery disabled")
				last = "Stopped"
			}
			recoveryDue = time.Time{}
		}
		if id == 14 {
			settings.Console = 1
		}
		if id == 15 {
			settings.Console = 2
		}
		if id == 16 {
			settings.Console = 0
		}
		mu.Unlock()
		if id == 13 {
			want := checked(13)
			exe, _ := os.Executable()
			args := []string{"delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "DesktopCommanderRemote", "/f"}
			if want {
				args = []string{"add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "DesktopCommanderRemote", "/t", "REG_SZ", "/d", `"` + exe + `"`, "/f"}
			}
			cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe"), args...)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			if e := cmd.Run(); e != nil {
				alert("Could not change startup registration: " + e.Error())
				check(13, settings.Startup)
			} else {
				settings.Startup = want
			}
		}
		syncRadio()
		saveSettings()
	case 20:
		t := int(call(u, "SendMessageW", controls[20], 0x147, 0, 0))
		if t >= 0 && t <= 2 {
			mu.Lock()
			settings.Theme = t
			mu.Unlock()
			applyTheme()
			saveSettings()
		}
	case 23:
		d, m := readNumber(21), readNumber(22)
		if d < 1 || d > 300 || m < 1 || m > 20 {
			alert("Delay must be 1-300 seconds; retries 1-20.")
			return
		}
		mu.Lock()
		settings.Delay = d
		settings.MaxRetries = m
		mu.Unlock()
		saveSettings()
		logEvent("Recovery settings updated")
	case 26, 27:
		showTimeline = id == 26
		showHistoryPanel(false)
	case 24:
		exportLog()
	case 25:
		if call(u, "MessageBoxW", hwnd, ptr(w("Reset preferences to defaults? Windows login startup will be preserved.")), ptr(w("Reset settings")), 0x24) == 6 {
			mu.Lock()
			startup := settings.Startup
			if !recoveryDue.IsZero() {
				recordRecovery("Pending recovery canceled: preferences reset")
				last = "Stopped"
			}
			settings = preferences{AutoStart: true, Console: 2, Delay: 5, MaxRetries: 3, Startup: startup, LogMB: logLimit, LogBackups: logBackups}
			recoveryDue = time.Time{}
			mu.Unlock()
			syncSettings()
			applyTheme()
			saveSettings()
			logEvent("Preferences reset")
		}
	case 17:
		logEvent("Activity log opened")
		call(s, "ShellExecuteW", hwnd, ptr(w("open")), ptr(w(filepath.Join(configDir(), "activity.log"))), 0, 0, 1)
	case 18:
		call(u, "ShowWindow", hwnd, 0)
	}
	tick()
}

// Native menu bitmaps, 16x16, drawn as opaque color glyphs on the current menu background.
func decorateMenu(m uintptr) {
	for _, id := range []uintptr{1, 2, 5, 6, 3, 4} {
		b := bitmaps[id]
		if b == 0 {
			b = makeBitmap(id)
			bitmaps[id] = b
		}
		info := menuItemInfo{Size: uint32(unsafe.Sizeof(menuItemInfo{})), Mask: 0x80, Bitmap: b}
		call(u, "SetMenuItemInfoW", m, id, 0, ptr(&info))
	}
}
func makeBitmap(id uintptr) uintptr {
	dc := call(u, "GetDC", 0)
	mem := call(gdi, "CreateCompatibleDC", dc)
	b := call(gdi, "CreateCompatibleBitmap", dc, 16, 16)
	old := call(gdi, "SelectObject", mem, b)
	bg := call(u, "GetSysColor", 4)
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := bg
			on := false
			switch id {
			case 1:
				on = x >= 4 && x <= 11 && y >= 3 && y <= 12 && x-4 <= 7-abs(y-7)
				if on {
					c = 0x448833
				}
			case 2:
				on = x >= 4 && x <= 11 && y >= 4 && y <= 11
				if on {
					c = 0x4444dd
				}
			case 5:
				d := (x-7)*(x-7) + (y-7)*(y-7)
				on = (d >= 20 && d <= 39 && !(x > 8 && y < 5)) || (x >= 9 && x <= 13 && y >= 3 && y <= 6)
				if on {
					c = 0xdd8833
				}
			case 6:
				on = (x >= 2 && x <= 13 && (y == 3 || y == 10)) || (y >= 3 && y <= 10 && (x == 2 || x == 13)) || (y >= 11 && y <= 13 && x >= 6 && x <= 9)
				if on {
					c = 0xaa7733
				}
			case 3:
				on = (x >= 7 && x <= 8 && (y == 3 || y >= 6 && y <= 12))
				if on {
					c = 0xaa7733
				}
			case 4:
				on = (x >= 3 && x <= 12 && abs(y-x) <= 1) || (x >= 3 && x <= 12 && abs(y+x-15) <= 1)
				if on {
					c = 0x4444dd
				}
			}
			call(gdi, "SetPixel", mem, uintptr(x), uintptr(y), c)
		}
	}
	call(gdi, "SelectObject", mem, old)
	call(gdi, "DeleteDC", mem)
	call(u, "ReleaseDC", 0, dc)
	return b
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

type menuItemInfo struct {
	Size, Mask, Type, State, ID             uint32
	SubMenu, Checked, Unchecked, Data, Text uintptr
	Chars                                   uint32
	Bitmap                                  uintptr
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
