package ui

import "sync/atomic"

// foregroundSyncRunning is set while a display check started by syncMonitorsOnForeground runs.
var foregroundSyncRunning atomic.Bool

// syncMonitorsOnForeground checks the displays when the app comes to the foreground. Fyne calls
// the hook on the UI thread each time one of our windows gets the focus, and asking the shell for
// the monitors (COM) takes about 50 ms, so the check runs in the background (as upstream Spice
// 2.8.0 does). While one runs, further foreground events are covered by it. The 90-second monitor
// watcher calls SyncMonitors from its own goroutine too; SyncMonitors takes monMu itself.
func syncMonitorsOnForeground(sync func()) {
	if !foregroundSyncRunning.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer foregroundSyncRunning.Store(false)
		sync()
	}()
}
