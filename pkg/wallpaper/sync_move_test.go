//go:build !linux

package wallpaper

import (
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Monitor positions are desktop coordinates, so dragging a monitor to another place in Windows'
// display settings changes its Rect but not its size. That used to count as a resolution change
// and showed a new picture on that monitor, even a paused one (docs/upstream-spice-2.8.md §3.2).

func syncFixture(t *testing.T, monitors ...Monitor) (*Plugin, *recordingOS) {
	t.Helper()
	wp := setupTestPlugin(t, NewMemoryPreferences())
	desktop := &recordingOS{monitors: monitors, set: map[int][]string{}}
	wp.os = desktop
	for _, m := range monitors {
		wp.Monitors[m.ID] = NewMonitorController(m.ID, m, wp.store, wp.fm, wp.os, wp.cfg, wp.imgProcessor)
	}
	return wp, desktop
}

func TestMovingAMonitorKeepsItsPicture(t *testing.T) {
	left := Monitor{ID: 0, DevicePath: "d0", Rect: image.Rect(0, 0, 1920, 1080)}
	right := Monitor{ID: 1, DevicePath: "d1", Rect: image.Rect(1920, 0, 3840, 1080)}
	wp, desktop := syncFixture(t, left, right)
	mc := wp.Monitors[1]

	// Monitor 1 is dragged from the right of monitor 0 to its left.
	moved := right
	moved.Rect = image.Rect(-1920, 0, 0, 1080)
	desktop.monitors = []Monitor{left, moved}
	wp.SyncMonitors(false)

	mc.mu.RLock()
	assert.Equal(t, moved.Rect, mc.Monitor.Rect, "the new position is recorded")
	mc.mu.RUnlock()
	assert.Never(t, func() bool { return len(mc.Commands) > 0 }, 300*time.Millisecond, 10*time.Millisecond,
		"no new picture for a monitor that only moved")
	assert.Empty(t, wp.Monitors[0].Commands)
}

func TestResizingAMonitorShowsAPictureForTheNewSize(t *testing.T) {
	m := Monitor{ID: 0, DevicePath: "d0", Rect: image.Rect(0, 0, 1920, 1080)}
	wp, desktop := syncFixture(t, m)
	mc := wp.Monitors[0]

	m.Rect = image.Rect(0, 0, 2560, 1440)
	desktop.monitors = []Monitor{m}
	wp.SyncMonitors(false)

	require.Eventually(t, func() bool { return len(mc.Commands) > 0 }, time.Second, 10*time.Millisecond)
	assert.Equal(t, CmdNext, <-mc.Commands)
}

// SyncMonitors replaces a monitor's Monitor while its actor reads it (next() uses its size); the
// write is made under the actor's lock. Run with -race.
func TestSyncMonitorsUpdatesTheMonitorUnderItsLock(t *testing.T) {
	m := Monitor{ID: 0, DevicePath: "d0", Rect: image.Rect(0, 0, 1920, 1080)}
	wp, desktop := syncFixture(t, m)
	mc := wp.Monitors[0]
	mc.Start()
	t.Cleanup(mc.Stop)

	sizes := []image.Rectangle{image.Rect(0, 0, 2560, 1440), image.Rect(0, 0, 1920, 1080)}
	for i := 0; i < 40; i++ {
		mc.Commands <- CmdNext
		m.Rect = sizes[i%2]
		desktop.monitors = []Monitor{m}
		wp.SyncMonitors(false)
	}
	require.Eventually(t, func() bool { return len(mc.Commands) == 0 }, 5*time.Second, 10*time.Millisecond)
}
