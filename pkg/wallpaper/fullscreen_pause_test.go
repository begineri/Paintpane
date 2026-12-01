package wallpaper

import (
	"context"
	"fmt"
	"image"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dixieflatline76/Spice/v2/pkg/provider"
)

// S2-18 “全屏时暂停换图” (docs/ui_refresh.md v52, decided by the owner on 2026-11-30).

// fakeFullScreen replaces the full-screen check for one test.
func fakeFullScreen(t *testing.T) *atomic.Bool {
	t.Helper()
	var busy atomic.Bool
	SetFullScreenCheck(func() (bool, string) {
		if busy.Load() {
			return true, "test game"
		}
		return false, ""
	})
	t.Cleanup(func() { SetFullScreenCheck(nil) })
	return &busy
}

// pausePlugin is a plugin with one display that shows a picture (or not), not started.
func pausePlugin(t *testing.T, shown bool) (*Plugin, *MonitorController) {
	t.Helper()
	wp := newTestPlugin(t)
	mc := NewMonitorController(0, Monitor{ID: 0, Rect: image.Rect(0, 0, 100, 100)}, wp.store, nil, nil, wp.cfg, nil)
	if shown {
		mc.State.CurrentImage = provider.Image{ID: "on-screen"}
		mc.State.CurrentID = "on-screen"
	}
	wp.Monitors = map[int]*MonitorController{0: mc}
	return wp, mc
}

func checks(wp *Plugin, n int) {
	for i := 0; i < n; i++ {
		wp.CheckFullScreen()
	}
}

func TestFullScreenPauseStartsAndEndsAfterSteadyChecks(t *testing.T) {
	busy := fakeFullScreen(t)
	wp, _ := pausePlugin(t, true)
	require.True(t, wp.cfg.GetPauseInFullScreen(), "on by default")

	busy.Store(true)
	checks(wp, 1)
	assert.False(t, wp.fullScreen.holds(), "one full-screen check (about 15 s) does nothing")
	checks(wp, 1)
	assert.True(t, wp.fullScreen.holds(), "two in a row pause")
	assert.Equal(t, "test game", wp.fullScreenState().Reason)

	busy.Store(false)
	checks(wp, 2)
	assert.True(t, wp.fullScreen.holds(), "two clear checks do not end it yet")
	busy.Store(true)
	checks(wp, 1)
	busy.Store(false)
	checks(wp, 2)
	assert.True(t, wp.fullScreen.holds(), "a full-screen check starts the count again")
	checks(wp, 1)
	assert.False(t, wp.fullScreen.holds(), "three clear checks in a row end it")
}

func TestFullScreenPauseOffDoesNothingAndEndsAPause(t *testing.T) {
	busy := fakeFullScreen(t)
	wp, _ := pausePlugin(t, true)
	busy.Store(true)
	checks(wp, 2)
	require.True(t, wp.fullScreen.holds())

	wp.cfg.SetPauseInFullScreen(false)
	t.Cleanup(func() { wp.cfg.SetPauseInFullScreen(true) }) // the config is shared by the package's tests
	checks(wp, 1)
	assert.False(t, wp.fullScreen.holds(), "turning the switch off ends the pause at once")
	checks(wp, 5)
	assert.False(t, wp.fullScreen.holds(), "off: full screen does not pause")
}

// A fresh install keeps downloading until every display shows a picture (P42).
func TestFullScreenPauseWaitsForTheFirstWallpaper(t *testing.T) {
	busy := fakeFullScreen(t)
	wp, mc := pausePlugin(t, false)
	busy.Store(true)
	checks(wp, 3)
	assert.True(t, wp.fullScreenState().Paused)
	assert.False(t, wp.fullScreen.holds(), "nothing on screen yet: downloads go on")
	assert.Zero(t, wp.fullScreen.downloadHold())

	mc.mu.Lock()
	mc.State.CurrentImage = provider.Image{ID: "first"}
	mc.mu.Unlock()
	checks(wp, 1)
	assert.True(t, wp.fullScreen.holds())
	assert.Positive(t, wp.fullScreen.downloadHold(), "downloads and processing wait in the dispatcher")
}

// Automatic changes wait on every display; when the pause ends, one change is made if one came
// due, and the interval starts again.
func TestFullScreenPauseHoldsChangesAndCatchesUpOnce(t *testing.T) {
	busy := fakeFullScreen(t)
	wp, mc := pausePlugin(t, true)
	second := NewMonitorController(1, Monitor{ID: 1, Rect: image.Rect(100, 0, 200, 100)}, wp.store, nil, nil, wp.cfg, nil)
	second.State.CurrentImage = provider.Image{ID: "other"}
	wp.Monitors[1] = second
	wp.resetTimerCh = make(chan struct{}, 1)

	busy.Store(true)
	checks(wp, 2)
	require.True(t, wp.fullScreen.holds())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	go wp.runRotationTicker(ctx, ticker, 5*time.Millisecond)
	require.Eventually(t, func() bool { return wp.fullScreenState().Missed }, time.Second, 5*time.Millisecond)
	assert.Empty(t, mc.Commands, "no change while paused")
	assert.Empty(t, second.Commands, "on any display")
	cancel()
	time.Sleep(20 * time.Millisecond) // let the ticker loop end

	busy.Store(false)
	checks(wp, 3)
	assert.False(t, wp.fullScreen.holds())
	if assert.Len(t, mc.Commands, 1) {
		assert.Equal(t, CmdNextAuto, <-mc.Commands, "one automatic change, which a display paused by hand skips")
	}
	assert.Len(t, second.Commands, 1)
	assert.Len(t, wp.resetTimerCh, 1, "the interval starts again")

	// The next pause and end without a missed change: nothing extra.
	<-second.Commands
	<-wp.resetTimerCh
	busy.Store(true)
	checks(wp, 2)
	busy.Store(false)
	checks(wp, 3)
	assert.Empty(t, mc.Commands)
	assert.Empty(t, wp.resetTimerCh)
}

// No fetch while paused; the skipped fetch runs when the pause ends.
func TestFullScreenPauseHoldsFetchesAndRunsTheSkippedOne(t *testing.T) {
	isolateWorkingDir(t)
	busy := fakeFullScreen(t)
	var images []provider.Image
	for i := 0; i < 3; i++ {
		images = append(images, provider.Image{ID: fmt.Sprintf("img%d", i), Path: fmt.Sprintf("https://example.org/%d.jpg", i)})
	}
	src := providerReturning(images, nil)
	wp := session(t, src)
	mc := NewMonitorController(0, Monitor{ID: 0, Rect: image.Rect(0, 0, 100, 100)}, wp.store, nil, wp.os, wp.cfg, nil)
	mc.State.CurrentImage = provider.Image{ID: "on-screen"}
	wp.Monitors = map[int]*MonitorController{0: mc}

	busy.Store(true)
	checks(wp, 2)
	runFetchRound(t, wp)
	assert.Empty(t, submittedIDs(wp), "nothing fetched while paused")
	src.AssertNotCalled(t, "FetchImages")

	busy.Store(false)
	checks(wp, 3)
	require.Eventually(t, func() bool { return len(submittedIDs(wp)) > 0 }, 5*time.Second, 10*time.Millisecond,
		"the skipped fetch runs when the pause ends")
}

// A job that already passed its provider's check reaches a worker during the pause; the worker
// waits instead of downloading and processing it (the real app started ~10 such jobs before).
func TestFullScreenPauseHoldsJobsAlreadyAtTheWorkers(t *testing.T) {
	var held atomic.Bool
	held.Store(true)
	var started atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := NewPipeline(ctx, GetConfig(NewMockPreferences()), NewImageStore(), func(_ context.Context, job DownloadJob) (provider.Image, error) {
		started.Add(1)
		return job.Image, nil
	}, nil, nil)
	p.SetWorkHold(func() time.Duration {
		if held.Load() {
			return 5 * time.Millisecond
		}
		return 0
	})
	p.Start(2)
	defer p.Stop()

	for i := 0; i < 2; i++ {
		require.True(t, p.Submit(ctx, DownloadJob{Ctx: ctx, Image: provider.Image{ID: fmt.Sprintf("j%d", i)}}))
	}
	assert.Never(t, func() bool { return started.Load() > 0 }, 150*time.Millisecond, 5*time.Millisecond,
		"no job starts while the pause holds")
	held.Store(false)
	require.Eventually(t, func() bool { return started.Load() == 2 }, 2*time.Second, 5*time.Millisecond,
		"both start when it ends")
}
