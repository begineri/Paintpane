package ui

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Fyne calls the entered-foreground hook on the UI thread each time one of our windows gets the
// focus. Checking the displays asks the shell through COM (about 50 ms), so it must not run there
// (upstream Spice 8a87a0e; docs/upstream-spice-2.8.md §3.2).
func TestForegroundMonitorSyncDoesNotBlockTheUIThread(t *testing.T) {
	release := make(chan struct{})
	var runs atomic.Int32
	slowSync := func() {
		runs.Add(1)
		<-release
	}
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})

	returned := make(chan struct{})
	go func() {
		syncMonitorsOnForeground(slowSync)
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("the foreground hook waited for the display check")
	}
	require.Eventually(t, func() bool { return runs.Load() == 1 }, time.Second, 5*time.Millisecond)

	// Focus changes again while the check runs: the running check covers it.
	syncMonitorsOnForeground(slowSync)
	assert.Never(t, func() bool { return runs.Load() > 1 }, 100*time.Millisecond, 5*time.Millisecond)

	// Once it is done, the next foreground event checks again.
	close(release)
	require.Eventually(t, func() bool { return !foregroundSyncRunning.Load() }, time.Second, 5*time.Millisecond)
	syncMonitorsOnForeground(slowSync)
	require.Eventually(t, func() bool { return runs.Load() == 2 }, time.Second, 5*time.Millisecond)
}
