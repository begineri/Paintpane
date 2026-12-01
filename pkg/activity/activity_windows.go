//go:build windows

package activity

import (
	"fmt"
	"image"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32                          = windows.NewLazySystemDLL("shell32.dll")
	procSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")

	user32                       = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procGetWindowLongW           = user32.NewProc("GetWindowLongW")
	procIsIconic                 = user32.NewProc("IsIconic")
	procGetClassNameW            = user32.NewProc("GetClassNameW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procMonitorFromWindow        = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
)

const (
	gwlStyle                = -16
	wsCaption               = 0x00C00000
	monitorDefaultToNull    = 0
	processQueryLimitedInfo = 0x1000
)

type winRect struct{ Left, Top, Right, Bottom int32 }

func (r winRect) image() image.Rectangle {
	return image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
}

type monitorInfo struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
}

func fullScreen() (bool, string) {
	if busy, why := busyFromNotificationState(notificationState()); busy {
		return true, why
	}
	f, ok := foregroundWindow()
	if ok && coversDisplay(f) {
		return true, fmt.Sprintf("borderless window covering its display (%s)", f.exe)
	}
	return false, ""
}

// notificationState is SHQueryUserNotificationState, or 0 when it fails.
func notificationState() int {
	if procSHQueryUserNotificationState.Find() != nil {
		return notificationStateNone
	}
	var state int32
	if hr, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&state))); hr != 0 {
		return notificationStateNone
	}
	return int(state)
}

// foregroundWindow describes the foreground window; false when there is none.
func foregroundWindow() (foreground, bool) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return foreground{}, false
	}
	var f foreground

	var r winRect
	if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return foreground{}, false
	}
	f.rect = r.image()

	gwl := gwlStyle
	style, _, _ := procGetWindowLongW.Call(hwnd, uintptr(gwl))
	f.titleBar = uint32(style)&wsCaption == wsCaption
	iconic, _, _ := procIsIconic.Call(hwnd)
	f.minimized = iconic != 0

	if mon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNull); mon != 0 {
		mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if ok, _, _ := procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); ok != 0 {
			f.display = mi.Monitor.image()
		}
	}

	var class [256]uint16
	if n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class))); n > 0 {
		f.class = windows.UTF16ToString(class[:n])
	}

	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != 0 {
		if h, err := windows.OpenProcess(processQueryLimitedInfo, false, pid); err == nil {
			var buf [windows.MAX_PATH]uint16
			n := uint32(len(buf))
			if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) == nil {
				f.exe = filepath.Base(windows.UTF16ToString(buf[:n]))
			}
			_ = windows.CloseHandle(h)
		}
	}
	return f, true
}
