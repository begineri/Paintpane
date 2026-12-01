// Package activity tells whether something is running full screen, so that wallpaper changes and
// downloads can wait (S2-18 “全屏时暂停换图” / "Pause in full screen", docs/ui_refresh.md v52).
//
// It is a small part of upstream Spice 2.8's Activity Gate: what Windows itself reports as busy
// (a game in exclusive full screen, a browser or video in full screen, a slide show) and a
// foreground window without a title bar that covers its whole display (most games in
// “borderless window” mode). Upstream's GPU load, chosen programs and battery checks are left out
// (docs/upstream-spice-2.8.md §3.1).
package activity

import (
	"image"
	"strings"
)

// FullScreen reports whether something is running full screen now, and a short reason for the
// log. It is cheap (a few system calls) and safe to call from any goroutine. Outside Windows it
// always reports false.
func FullScreen() (bool, string) { return fullScreen() }

// Values of QUERY_USER_NOTIFICATION_STATE (shellapi.h), returned by SHQueryUserNotificationState.
const (
	qunsNotPresent        = 1 // screen saver, locked computer or fast user switching
	qunsBusy              = 2 // a full-screen application, or Presentation Settings
	qunsRunningD3DFull    = 3 // a Direct3D application in exclusive full-screen mode
	qunsPresentationMode  = 4 // presentation mode (a slide show)
	qunsAcceptsNotices    = 5 // nothing special
	qunsQuietTime         = 6 // the first hour after a new user signs in
	qunsApp               = 7 // a Microsoft Store app in full screen
	notificationStateNone = 0
)

// busyFromNotificationState says whether Windows' own notification state means full screen.
// The lock screen and screen saver (qunsNotPresent) do not count: nobody is playing then.
func busyFromNotificationState(state int) (bool, string) {
	switch state {
	case qunsBusy:
		return true, "full-screen application"
	case qunsRunningD3DFull:
		return true, "Direct3D full screen"
	case qunsPresentationMode:
		return true, "presentation"
	case qunsApp:
		return true, "full-screen Store app"
	}
	return false, ""
}

// foreground describes the foreground window for coversDisplay.
type foreground struct {
	class     string          // window class
	exe       string          // file name of its program, any case
	titleBar  bool            // has a caption (WS_CAPTION)
	minimized bool            // IsIconic
	rect      image.Rectangle // window rectangle, desktop pixels
	display   image.Rectangle // the whole display it is on (rcMonitor), desktop pixels
}

// shellClasses are windows that cover a display without anything running full screen: the desktop
// and the taskbars.
var shellClasses = map[string]bool{
	"Progman":                true,
	"WorkerW":                true,
	"Shell_TrayWnd":          true,
	"Shell_SecondaryTrayWnd": true,
}

// shellPrograms own full-display windows that are not full-screen programs: the lock screen
// (LockApp.exe; Windows still reports it as the foreground window for a while after locking).
var shellPrograms = map[string]bool{
	"lockapp.exe": true,
}

// coversDisplay says whether the foreground window is a program running full screen in a borderless
// window: no title bar, not minimised, and covering its whole display.
func coversDisplay(f foreground) bool {
	if f.titleBar || f.minimized || f.display.Empty() || shellClasses[f.class] || shellPrograms[strings.ToLower(f.exe)] {
		return false
	}
	return f.display.In(f.rect)
}
