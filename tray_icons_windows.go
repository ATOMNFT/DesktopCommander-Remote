//go:build windows

package main

import (
	"embed"
	"syscall"
	"time"
)

//go:embed tray_icons/*.bin
var trayAssets embed.FS
var trayHandles = map[trayState]uintptr{}
var baseTrayIcon uintptr
var lastTrayView trayView
var taskbarCreated uint32

func initTrayIcons(base uintptr) {
	baseTrayIcon = base
	for _, state := range []trayState{trayRunning, trayStopped, trayPending, trayRecovering, trayFailed} {
		b, err := trayAssets.ReadFile("tray_icons/" + string(state) + ".bin")
		if err != nil || len(b) == 0 {
			continue
		}
		h := call(u, "CreateIconFromResourceEx", ptr(&b[0]), uintptr(len(b)), 1, 0x30000, 0, 0, 0)
		if h != 0 {
			trayHandles[state] = h
		}
	}
	taskbarCreated = uint32(call(u, "RegisterWindowMessageW", ptr(w("TaskbarCreated"))))
}
func currentViewLocked() trayView {
	v := agentView(time.Now(), recoveryDue, last, child != 0, restartPending, retryCount, settings.MaxRetries)
	v.Tip = v.Label + "\nRemote access: " + remoteCheck.label()
	return v
}

// Called on the UI thread with mu held. Only update when state or tooltip changes.
func updateTrayLocked(force bool) {
	v := currentViewLocked()
	if !force && v == lastTrayView {
		return
	}
	iconData.Icon = trayHandles[v.State]
	if iconData.Icon == 0 {
		iconData.Icon = baseTrayIcon
	}
	iconData.Tip = [128]uint16{}
	copy(iconData.Tip[:127], syscall.StringToUTF16(v.Tip))
	if call(s, "Shell_NotifyIconW", 1, ptr(&iconData)) != 0 {
		lastTrayView = v
	}
}
func releaseTrayIcons() {
	for _, h := range trayHandles {
		call(u, "DestroyIcon", h)
	}
}
