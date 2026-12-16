//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var commonDialogs = syscall.NewLazyDLL("comdlg32.dll")

type openFilename struct {
	Size                                 uint32
	Owner, Instance                      uintptr
	Filter, CustomFilter                 *uint16
	MaxCustomFilter, FilterIndex         uint32
	File                                 *uint16
	MaxFile                              uint32
	FileTitle                            *uint16
	MaxFileTitle                         uint32
	InitialDir, Title                    *uint16
	Flags                                uint32
	FileOffset, FileExtension            uint16
	DefExt                               *uint16
	CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                   uint32
}

func pickConfig() string {
	var buf [32768]uint16
	filter := utf16.Encode([]rune("JSON configuration (*.json)\x00*.json\x00All files\x00*.*\x00\x00"))
	o := openFilename{Size: uint32(unsafe.Sizeof(openFilename{})), Owner: hwnd, Filter: &filter[0], FilterIndex: 1, File: &buf[0], MaxFile: uint32(len(buf)), InitialDir: w(configDir()), Title: w("Import configuration"), Flags: 0x80000 | 0x1000 | 0x800 | 0x8}
	if call(commonDialogs, "GetOpenFileNameW", ptr(&o)) == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}
func configBackup() string { return filepath.Join(configDir(), "settings-previous.json") }
func configBusy() bool     { return child != 0 || restartPending || !recoveryDue.IsZero() }
func configConfirm(p, old preferences, restore bool) bool {
	action := "Import"
	if restore {
		action = "Restore"
	}
	return call(u, "MessageBoxW", hwnd, ptr(w(fmt.Sprintf("%s configuration?\n\nAuto start: %t -> %t\nStart in tray: %t -> %t\nAuto recovery: %t -> %t\nNotifications: %t -> %t\nConsole (0 hidden, 1 normal, 2 minimized): %d -> %d\nTheme (0 system, 1 light, 2 dark): %d -> %d\nDelay: %d -> %d seconds\nRetries: %d -> %d\nLog MiB: %d -> %d\nLog backups: %d -> %d\n\nWindows login startup remains unchanged. History and logs are preserved. Previous preferences will be backed up. Agent must remain stopped.", action, old.AutoStart, p.AutoStart, old.Tray, p.Tray, old.Recover, p.Recover, old.Notify, p.Notify, old.Console, p.Console, old.Theme, p.Theme, old.Delay, p.Delay, old.MaxRetries, p.MaxRetries, old.LogMB, p.LogMB, old.LogBackups, p.LogBackups))), ptr(w(action+" settings")), 0x24|0x100) == 6
}
func applyConfiguration(p preferences, restore bool) {
	if settingsWriteBlocked {
		alert("Settings writes disabled for this run.")
		return
	}
	mu.Lock()
	busy := configBusy()
	old := normalized(settings)
	mu.Unlock()
	if busy {
		alert("Stop the agent and cancel pending recovery before importing or restoring settings.")
		return
	}
	p.Startup = old.Startup
	if !configConfirm(p, old, restore) {
		return
	}
	mu.Lock()
	if configBusy() {
		mu.Unlock()
		alert("Agent state changed. Try again while stopped.")
		return
	}
	backup, e := encodeConfiguration(old)
	if e == nil {
		e = atomicWrite(configBackup(), backup)
	}
	if e == nil {
		var b []byte
		b, e = json.MarshalIndent(p, "", "  ")
		if e == nil {
			e = atomicWrite(filepath.Join(configDir(), "settings.json"), b)
		}
	}
	if e != nil {
		mu.Unlock()
		alert("Configuration not applied: " + e.Error())
		return
	}
	settings = p
	activityMu.Lock()
	logLimit, logBackups = p.LogMB, p.LogBackups
	activityMu.Unlock()
	invalidateVerification()
	mu.Unlock()
	syncSettings()
	call(u, "SetWindowTextW", controls[55], ptr(w(fmt.Sprint(p.LogMB))))
	call(u, "SetWindowTextW", controls[56], ptr(w(fmt.Sprint(p.LogBackups))))
	applyTheme()
	logEvent("Configuration settings applied")
	alert("Configuration applied. Previous preferences saved. Windows startup unchanged.")
}
func configurationMenu() {
	m := call(u, "CreatePopupMenu")
	for i, t := range []string{"Export settings (JSON)", "Import settings (JSON)...", "Restore previous settings...", "Open application data folder", "Export sanitized diagnostic ZIP"} {
		call(u, "AppendMenuW", m, 0, uintptr(200+i), ptr(w(t)))
	}
	var pt point
	call(u, "GetCursorPos", ptr(&pt))
	id := call(u, "TrackPopupMenu", m, 0x102, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	call(u, "DestroyMenu", m)
	switch id {
	case 200:
		mu.Lock()
		p := settings
		mu.Unlock()
		b, e := encodeConfiguration(p)
		path := filepath.Join(configDir(), "settings-export-"+time.Now().Format("20060102-150405.000")+".json")
		if e == nil {
			e = atomicWrite(path, b)
		}
		if e != nil {
			alert(e.Error())
		} else {
			alert("Exported to:\n" + path)
		}
	case 201, 202:
		path := configBackup()
		if id == 201 {
			path = pickConfig()
			if path == "" {
				return
			}
		}
		p, e := readConfiguration(path)
		if e != nil {
			alert("Configuration rejected: " + e.Error())
			return
		}
		applyConfiguration(p, id == 202)
	case 203:
		call(s, "ShellExecuteW", hwnd, ptr(w("open")), ptr(w(configDir())), 0, 0, 1)
	case 204:
		if call(u, "MessageBoxW", hwnd, ptr(w("Export preferences, session history and categorized log timestamps? Free-text messages and verification tokens are excluded. Review before sharing.")), ptr(w("Diagnostic package")), 0x24|0x100) != 6 {
			return
		}
		path := filepath.Join(configDir(), "diagnostics-"+time.Now().Format("20060102-150405.000")+".zip")
		mu.Lock()
		activityMu.Lock()
		e := diagnosticZip(path, configDir(), settings, history)
		activityMu.Unlock()
		mu.Unlock()
		if e != nil {
			alert(e.Error())
		} else {
			alert("Exported to:\n" + path)
		}
	}
}
