package activity

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBusyFromNotificationState(t *testing.T) {
	for state, want := range map[int]bool{
		notificationStateNone: false,
		qunsNotPresent:        false, // lock screen, screen saver
		qunsBusy:              true,
		qunsRunningD3DFull:    true,
		qunsPresentationMode:  true,
		qunsAcceptsNotices:    false,
		qunsQuietTime:         false,
		qunsApp:               true,
	} {
		busy, why := busyFromNotificationState(state)
		assert.Equal(t, want, busy, "state %d", state)
		assert.Equal(t, want, why != "", "state %d has a reason only when busy", state)
	}
}

func TestCoversDisplay(t *testing.T) {
	display := image.Rect(0, 0, 2560, 1440)
	second := image.Rect(2560, 0, 4480, 1080)
	game := foreground{class: "UnityWndClass", exe: "Game.exe", rect: display, display: display}

	cases := []struct {
		name string
		f    foreground
		want bool
	}{
		{"borderless game covering its display", game, true},
		{"borderless game on the second display", foreground{class: "SDL_app", exe: "game.exe", rect: second, display: second}, true},
		{"window a little larger than its display (DWM borders)", foreground{exe: "game.exe", rect: image.Rect(-8, -8, 2568, 1448), display: display}, true},
		{"maximised ordinary window (title bar)", foreground{class: "Chrome_WidgetWin_1", exe: "chrome.exe", titleBar: true, rect: display, display: display}, false},
		{"borderless window smaller than its display", foreground{exe: "tool.exe", rect: image.Rect(100, 100, 900, 700), display: display}, false},
		{"minimised", foreground{exe: "game.exe", minimized: true, rect: display, display: display}, false},
		{"desktop", foreground{class: "WorkerW", exe: "explorer.exe", rect: display, display: display}, false},
		{"desktop (Progman)", foreground{class: "Progman", exe: "explorer.exe", rect: display, display: display}, false},
		{"taskbar", foreground{class: "Shell_TrayWnd", exe: "explorer.exe", rect: display, display: display}, false},
		{"lock screen", foreground{class: "Windows.UI.Core.CoreWindow", exe: "LockApp.exe", rect: display, display: display}, false},
		{"display unknown", foreground{exe: "game.exe", rect: display}, false},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, coversDisplay(c.f), c.name)
	}
}

// FullScreen runs the real checks; it must not fail or block (on a build machine nothing is full
// screen, but that cannot be asserted).
func TestFullScreenRuns(t *testing.T) {
	busy, why := FullScreen()
	assert.Equal(t, busy, why != "")
}
