package wallpaper

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dixieflatline76/Spice/v2/pkg/activity"
	"github.com/dixieflatline76/Spice/v2/util/log"
)

// Pause in full screen (S2-18 “全屏时暂停换图” / "Pause in full screen", docs/ui_refresh.md v52,
// decided by the owner on 2026-11-30): while a game, a full-screen video or a slide show runs,
// automatic wallpaper changes, downloads and image processing wait.
//
//   - On by default (PauseInFullScreenPrefKey).
//   - Checked every fullScreenCheckEvery; it pauses after fullScreenEngageAfter full-screen checks in
//     a row (about 30 s) and resumes after fullScreenReleaseAfter clear ones (about 45 s), so a short
//     moment in full screen does nothing.
//   - Every display pauses, whichever display is full screen.
//   - No notification, nothing in the tray. Next, Previous and the other tray actions still work, and
//     a display paused by hand stays paused.
//   - When an automatic change came due during the pause, one change is made when it ends, and the
//     interval starts again from there. A fetch that was skipped runs then too.
//   - Until every display shows a picture (a fresh install, P42), downloads are not held, so the
//     desktop is never left without a wallpaper.
const (
	fullScreenCheckEvery   = 15 * time.Second
	fullScreenEngageAfter  = 2
	fullScreenReleaseAfter = 3
	// fullScreenHoldCheck is how often held downloads ask again (Dispatcher.waitWhileHeld).
	fullScreenHoldCheck = 5 * time.Second
)

// fullScreenCheckFn holds the check of whether something runs full screen now (activity.FullScreen);
// tests and the dev debug API replace it (SetFullScreenCheck), from other goroutines.
var fullScreenCheckFn atomic.Value // func() (bool, string)

func init() { SetFullScreenCheck(nil) }

func fullScreenCheck() (bool, string) { return fullScreenCheckFn.Load().(func() (bool, string))() }

// fullScreenPause is the pause's state. The watcher (runFullScreenWatch) changes it; the rotation
// ticker, the download dispatcher and FetchNewImages read it through holds.
type fullScreenPause struct {
	mu          sync.Mutex
	busyStreak  int
	clearStreak int
	paused      bool
	allShown    bool // every display showed a picture at the last check
	reason      string
	missed      bool // an automatic change came due while paused
	fetchMissed bool // a fetch was skipped while paused
}

// observe takes one check's result. It returns true when the pause ends with it, with whether a
// change and a fetch were skipped meanwhile.
func (p *fullScreenPause) observe(enabled, busy bool, reason string, allShown bool) (ended, missed, fetchMissed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.allShown = allShown
	if !enabled {
		busy = false
		p.clearStreak = fullScreenReleaseAfter - 1 // turning the switch off ends a pause at once
	}
	if busy {
		p.busyStreak++
		p.clearStreak = 0
		p.reason = reason
		if !p.paused && p.busyStreak >= fullScreenEngageAfter {
			p.paused = true
			log.Printf("[FullScreen] Pausing wallpaper changes and downloads: %s", reason)
		}
		return false, false, false
	}
	p.busyStreak = 0
	p.clearStreak++
	if !p.paused || p.clearStreak < fullScreenReleaseAfter {
		return false, false, false
	}
	missed, fetchMissed = p.missed, p.fetchMissed
	p.paused, p.missed, p.fetchMissed, p.reason = false, false, false, ""
	log.Printf("[FullScreen] Resuming (missed a change: %v, skipped a fetch: %v)", missed, fetchMissed)
	return true, missed, fetchMissed
}

// holds reports whether changes and downloads wait now.
func (p *fullScreenPause) holds() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paused && p.allShown
}

// skipChange records an automatic change that the pause held back; false when nothing holds.
func (p *fullScreenPause) skipChange() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.paused || !p.allShown {
		return false
	}
	p.missed = true
	return true
}

// skipFetch records a fetch that the pause held back; false when nothing holds.
func (p *fullScreenPause) skipFetch() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.paused || !p.allShown {
		return false
	}
	p.fetchMissed = true
	return true
}

// downloadHold is the Dispatcher's hold for the pause: downloads and processing wait while it holds.
func (p *fullScreenPause) downloadHold() time.Duration {
	if p.holds() {
		return fullScreenHoldCheck
	}
	return 0
}

// FullScreenState is the pause's state for the dev debug API.
type FullScreenState struct {
	Enabled bool   `json:"enabled"`
	Paused  bool   `json:"paused"`
	Holds   bool   `json:"holds"`
	Reason  string `json:"reason,omitempty"`
	Missed  bool   `json:"missedChange"`
}

func (wp *Plugin) fullScreenState() FullScreenState {
	p := &wp.fullScreen
	p.mu.Lock()
	defer p.mu.Unlock()
	return FullScreenState{
		Enabled: wp.cfg != nil && wp.cfg.GetPauseInFullScreen(),
		Paused:  p.paused,
		Holds:   p.paused && p.allShown,
		Reason:  p.reason,
		Missed:  p.missed,
	}
}

// runFullScreenWatch checks every fullScreenCheckEvery until ctx ends.
func (wp *Plugin) runFullScreenWatch(ctx context.Context) {
	t := time.NewTicker(fullScreenCheckEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			wp.CheckFullScreen()
		}
	}
}

// CheckFullScreen runs one check of the pause now (the watcher's tick; the dev debug API calls it
// too). It must not be called while holding a monitor's lock.
func (wp *Plugin) CheckFullScreen() {
	enabled := wp.cfg != nil && wp.cfg.GetPauseInFullScreen()
	busy, reason := false, ""
	if enabled {
		busy, reason = fullScreenCheck()
	}
	ended, missed, fetchMissed := wp.fullScreen.observe(enabled, busy, reason, wp.everyDisplayShowsAPicture())
	if !ended {
		return
	}
	if missed {
		// One change now; the interval starts again from here. Displays paused by hand skip it
		// (CmdNextAuto).
		wp.SetNextWallpaper(-1, true)
	}
	if fetchMissed {
		go wp.RequestFetch()
	}
}

// everyDisplayShowsAPicture reports whether every display has a wallpaper of ours (shown, or
// restored from last time). Until then the pause does not hold downloads.
func (wp *Plugin) everyDisplayShowsAPicture() bool {
	wp.monMu.RLock()
	defer wp.monMu.RUnlock()
	if len(wp.Monitors) == 0 {
		return false
	}
	for _, mc := range wp.Monitors {
		mc.mu.RLock()
		shown := mc.State.CurrentImage.ID != ""
		mc.mu.RUnlock()
		if !shown {
			return false
		}
	}
	return true
}

// SetFullScreenCheck replaces the full-screen check (nil restores the real one). Only the dev
// debug API uses it, to test the pause without covering anyone's screen.
func SetFullScreenCheck(check func() (bool, string)) {
	if check == nil {
		check = activity.FullScreen
	}
	fullScreenCheckFn.Store(check)
}
