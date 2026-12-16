//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	u              = syscall.NewLazyDLL("user32.dll")
	k              = syscall.NewLazyDLL("kernel32.dll")
	s              = syscall.NewLazyDLL("shell32.dll")
	def            = u.NewProc("DefWindowProcW")
	hwnd           uintptr
	mu             sync.Mutex
	child          uintptr
	job            uintptr
	last           = "Stopped"
	restartPending bool
	iconData       notify
)

const callback = 0x8001

type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wc struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	SmallIcon                          uintptr
}
type notify struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	BalloonIcon         uintptr
}

func w(x string) *uint16 { p, _ := syscall.UTF16PtrFromString(x); return p }
func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func ptr[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }
func alert(x string) {
	call(u, "MessageBoxW", hwnd, ptr(w(x)), ptr(w("Desktop Commander Remote")), 0x40)
}
func update() {
	mu.Lock()
	defer mu.Unlock()
	updateTrayLocked(false)
}
func start() { startAgent(false) }
func startAgent(recovering bool) {
	mu.Lock()
	if child != 0 {
		mu.Unlock()
		return
	}
	if !recoveryDue.IsZero() {
		recordRecovery("Pending recovery superseded by manual start")
	}
	invalidateVerification()
	restartPending = false
	intentional = false
	recoveryDue = time.Time{}
	last = "Starting"
	if recovering {
		last = "Recovering"
	}
	updateTrayLocked(false)
	// A job object groups the launcher and its descendants for Stop.
	j := call(k, "CreateJobObjectW", 0, 0)
	if j == 0 {
		last = "Launch failed: could not create process job"
		recordRecovery("Launch failed: could not create process job")
		updateTrayLocked(false)
		mu.Unlock()
		alert("Could not create process job.")
		return
	}
	// Kill descendants if this launcher exits unexpectedly.
	var limits [144]byte
	*(*uint32)(unsafe.Pointer(&limits[16])) = 0x2000
	if call(k, "SetInformationJobObject", j, 9, ptr(&limits), uintptr(len(limits))) == 0 {
		call(k, "CloseHandle", j)
		last = "Launch failed: could not configure process job"
		recordRecovery("Launch failed: could not configure process job")
		updateTrayLocked(false)
		mu.Unlock()
		alert("Could not configure process job.")
		return
	}
	exe := os.Getenv("SystemRoot") + `\System32\WindowsPowerShell\v1.0\powershell.exe`
	line := syscall.StringToUTF16(`"` + exe + `" -NoProfile -EncodedCommand ` + encodePowerShell(bootstrapPayload(bootstrapSHA256)))
	si := syscall.StartupInfo{Cb: uint32(unsafe.Sizeof(syscall.StartupInfo{})), Flags: 1, ShowWindow: uint16(settings.Console)}
	var pi syscall.ProcessInformation
	err := syscall.CreateProcess(w(exe), &line[0], nil, nil, false, 0x10|0x4, nil, nil, &si, &pi)
	if err != nil {
		call(k, "CloseHandle", j)
		last = "Launch failed: process creation error"
		recordRecovery("Launch failed: process creation error")
		updateTrayLocked(false)
		mu.Unlock()
		alert(err.Error())
		return
	}
	ph := uintptr(pi.Process)
	th := uintptr(pi.Thread)
	if call(k, "AssignProcessToJobObject", j, ph) == 0 || uint32(call(k, "ResumeThread", th)) == 0xffffffff {
		call(k, "TerminateProcess", ph, 1)
		call(k, "CloseHandle", th)
		call(k, "CloseHandle", ph)
		call(k, "CloseHandle", j)
		last = "Launch failed: could not start process job"
		recordRecovery("Launch failed: could not start process job")
		updateTrayLocked(false)
		mu.Unlock()
		alert("Could not start launcher in process job.")
		return
	}
	call(k, "CloseHandle", th)
	child = ph
	job = j
	last = "Agent running"
	started = time.Now()
	history.begin(started, recovering && retryCount > 0)
	sessionCount++
	recordRecovery("Agent running (process started; remote access not verified)")
	mu.Unlock()
	update()
	go func() {
		call(k, "WaitForSingleObject", ph, 0xffffffff)
		var code uint32
		call(k, "GetExitCodeProcess", ph, ptr(&code))
		mu.Lock()
		if child == ph {
			invalidateVerification()
			reason := "Normal exit"
			if intentional {
				reason = "Manual stop"
				if restartPending {
					reason = "Manual restart"
				}
				if shutdownRequested {
					reason = "Application exit"
				}
			} else if code != 0 {
				reason = "Unexpected exit"
			}
			history.event(time.Now(), "Session ended", reason)
			history.finish(time.Now(), reason, &code)
			persistHistory()
			child = 0
			call(k, "TerminateJobObject", j, 0)
			call(k, "CloseHandle", j)
			job = 0
			last = "Stopped"
			if code != 0 && !intentional {
				failureCount++
				failureNotice = true
				recordRecovery(fmt.Sprintf("Unexpected exit (code %d)", code))
				if detail := bootstrapFailure(code); detail != "" {
					recordRecovery(detail)
				}
			}
			if settings.Recover && code != 0 && !intentional {
				if settings.MaxRetries > retryCount {
					recoveryDue = time.Now().Add(time.Duration(settings.Delay) * time.Second)
					recordRecovery(fmt.Sprintf("Recovery scheduled: attempt %d/%d in %ds", retryCount+1, settings.MaxRetries, settings.Delay))
				} else {
					recordRecovery("Recovery limit reached")
				}
			}
			if intentional {
				recordRecovery(fmt.Sprintf("Agent stopped (exit %d)", code))
			} else if code == 0 {
				recordRecovery("Agent exited normally (no recovery scheduled)")
			} else if !settings.Recover {
				recordRecovery("Automatic recovery disabled")
			}
			if code != 0 && !intentional {
				last = fmt.Sprintf("Exited (code %d)", code)
				if settings.Recover && retryCount >= settings.MaxRetries {
					last = "Recovery limit reached"
				}
			}
		}
		call(k, "CloseHandle", ph)
		mu.Unlock()
		call(u, "PostMessageW", hwnd, 0x8002, 0, 0)
	}()

}
func stop(restart bool) {
	mu.Lock()
	defer mu.Unlock()
	if !recoveryDue.IsZero() {
		recordRecovery("Pending recovery canceled")
	}
	if restart {
		recordRecovery("Manual restart requested")
	} else {
		recordRecovery("Stop requested")
	}
	invalidateVerification()
	restartPending = restart
	intentional = true
	recoveryDue = time.Time{}
	if job != 0 {
		if call(k, "TerminateJobObject", job, 0) == 0 {
			restartPending = false
			shutdownRequested = false
			intentional = false
			last = "Stop failed"
			recordRecovery("Stop failed")
			return
		}
		last = "Stopping"
		if restart {
			last = "Restarting"
		}
	} else {
		last = "Stopped"
		restartPending = false
	}
}
func menu() {
	mu.Lock()
	st := currentViewLocked().Label
	remote := "Remote access: " + remoteCheck.label()
	active := child != 0
	recovering := !recoveryDue.IsZero()
	pending := restartPending
	mu.Unlock()
	m := call(u, "CreatePopupMenu")
	add := func(flags, id uintptr, t string) { call(u, "AppendMenuW", m, flags, id, ptr(w(t))) }
	add(1, 0, st)
	add(1, 0, remote)
	add(0x800, 0, "")
	if active {
		add(1, 1, "Start")
		add(0, 2, "Stop")
	} else {
		add(0, 1, "Start")
		if recovering {
			add(0, 2, "Cancel recovery")
		} else {
			add(1, 2, "Stop")
		}
	}
	if pending {
		add(1, 5, "Restart")
	} else {
		add(0, 5, "Restart")
	}
	add(0, 6, "Open dashboard")
	add(0, 3, "About / status")
	add(0x800, 0, "")
	add(0, 4, "Exit")
	decorateMenu(m)
	var p point
	call(u, "GetCursorPos", ptr(&p))
	call(u, "SetForegroundWindow", hwnd)
	id := call(u, "TrackPopupMenu", m, 0x100|2, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
	call(u, "DestroyMenu", m)
	call(u, "PostMessageW", hwnd, 0, 0, 0)
	switch id {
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
		if active {
			stop(true)
			update()
		} else {
			start()
		}
	case 6:
		showDashboard()
	case 3:
		alert(fmt.Sprintf("Desktop Commander Remote v0.4.0\nWindows x64\n\n%s\n\nPowerShell visibility is configurable in the dashboard. Use normal or minimized mode for setup and authentication. Agent status reflects the managed process. %s.", st, remote))
	case 4:
		mu.Lock()
		shutdownRequested = true
		mu.Unlock()
		stop(false)
		// Wait for the process watcher to record the actual exit; do not block the UI thread.
		mu.Lock()
		activeExit := child != 0
		mu.Unlock()
		if !activeExit {
			call(u, "DestroyWindow", hwnd)
		}
	}
}
func wnd(h uintptr, m uint32, wp, lp uintptr) uintptr {
	if taskbarCreated != 0 && m == taskbarCreated {
		mu.Lock()
		call(s, "Shell_NotifyIconW", 0, ptr(&iconData))
		updateTrayLocked(true)
		mu.Unlock()
		return 0
	}
	switch m {
	case 0x138, 0x133: // static and edit colors
		return themeColor(wp)
	case 0x14:
		if themeBrush != 0 {
			var r [4]int32
			call(u, "GetClientRect", h, ptr(&r))
			call(u, "FillRect", wp, ptr(&r), themeBrush)
			return 1
		}
	case 0x111:
		handleCommand(wp & 0xffff)
		return 0
	case 0x113:
		tick()
		return 0
	case 0x10:
		call(u, "ShowWindow", h, 0)
		return 0
	case callback:
		if lp == 0x203 {
			showDashboard()
		}
		if lp == 0x205 {
			menu()
		}
		return 0
	case 0x8002:
		mu.Lock()
		if shutdownRequested && child == 0 {
			mu.Unlock()
			call(u, "DestroyWindow", hwnd)
			return 0
		}
		shouldRestart := restartPending && child == 0
		if shouldRestart {
			restartPending = false
		}
		mu.Unlock()
		if shouldRestart {
			startAgent(true)
		} else {
			update()
		}
		return 0
	case 2:
		call(u, "KillTimer", h, 1)
		for _, b := range bitmaps {
			call(gdi, "DeleteObject", b)
		}
		call(s, "Shell_NotifyIconW", 2, ptr(&iconData))
		releaseTrayIcons()
		call(u, "PostQuitMessage", 0)
		return 0
	}
	r, _, _ := def.Call(h, uintptr(m), wp, lp)
	return r
}
func main() {
	runtime.LockOSThread() // one tray instance per Windows session
	name := w("Local\\DesktopCommanderRemoteLauncher-v1")
	mutex, _, e := k.NewProc("CreateMutexW").Call(0, 0, ptr(name))
	if mutex == 0 || e == syscall.Errno(183) {
		alert("Desktop Commander launcher is already running.")
		return
	}
	defer call(k, "CloseHandle", mutex)
	instance := call(k, "GetModuleHandleW", 0)
	cl := w("DesktopCommanderRemoteTray")
	ico := call(u, "LoadIconW", instance, 101)
	if ico == 0 {
		ico = call(u, "LoadIconW", 0, 32512)
	}
	c := wc{Size: uint32(unsafe.Sizeof(wc{})), Proc: syscall.NewCallback(wnd), Instance: instance, Class: cl, Icon: ico, SmallIcon: ico, Background: 6, Cursor: call(u, "LoadCursorW", 0, 32512)}
	if call(u, "RegisterClassExW", ptr(&c)) == 0 {
		alert("Could not register tray window.")
		return
	}
	hwnd = call(u, "CreateWindowExW", 0, ptr(cl), ptr(w("Desktop Commander Remote v0.4.0")), 0x00ca0000, 100, 100, 760, 730, 0, 0, instance, 0)
	if hwnd == 0 {
		alert("Could not create tray window.")
		return
	}
	call(u, "SendMessageW", hwnd, 0x80, 0, ico)
	call(u, "SendMessageW", hwnd, 0x80, 1, ico)
	initTrayIcons(ico)
	iconData = notify{Size: uint32(unsafe.Sizeof(notify{})), Hwnd: hwnd, ID: 1, Flags: 7, Callback: callback, Icon: ico}
	copy(iconData.Tip[:], syscall.StringToUTF16("Desktop Commander: Stopped"))
	if call(s, "Shell_NotifyIconW", 0, ptr(&iconData)) == 0 {
		alert("Could not create tray icon.")
		return
	}
	loadSettings()
	initHistory()
	clearVerificationFiles()
	update()
	buildDashboard()
	call(u, "SetTimer", hwnd, 1, 1000, 0)
	if settings.AutoStart {
		start()
	}
	if !settings.Tray {
		showDashboard()
	}
	var m msg
	for {
		r := call(u, "GetMessageW", ptr(&m), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		call(u, "TranslateMessage", ptr(&m))
		call(u, "DispatchMessageW", ptr(&m))
	}
}
