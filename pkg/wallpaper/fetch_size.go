package wallpaper

import (
	"image"

	"github.com/dixieflatline76/Spice/v2/pkg/provider"
)

// Fetching only images large enough for the displays (docs/upstream-spice-2.8.md §9, owner
// 2026-11-30). Sources whose queries return images of any size (Wikimedia Commons, wallhaven,
// Pexels: provider.SizedQueryProvider) are asked for large enough ones, and what they return is
// checked before it is downloaded.
//
// Upstream Spice once narrowed these queries by the desktop's size when fetching; its multi-monitor
// rewrite dropped that, and the only call left was at download time, on single image URLs, where it
// never ran (nothing sets the screen_width preference it reads).
//
// Changing the display mode changes the rule. Images already in the library stay; the next fetches
// follow the new rule. A Wikimedia search's query changes with the rule in smart crop mode, so it
// starts over at its first page then.

// imageSizeRule is the rule for the displays now: an image must be large enough for at least one
// display, with both sides in smart crop mode and one side in the whole-picture modes. It reads the
// displays the plugin already tracks (SyncMonitors), not the system's, so each query's fetch costs
// no call to the shell. With no displays known yet, nothing is filtered.
func (wp *Plugin) imageSizeRule() provider.SizeRule {
	var rule provider.SizeRule
	seen := map[image.Point]bool{}
	wp.monMu.RLock()
	for _, mc := range wp.Monitors {
		mc.mu.RLock()
		size := image.Pt(mc.Monitor.Rect.Dx(), mc.Monitor.Rect.Dy())
		mc.mu.RUnlock()
		if size.X > 0 && size.Y > 0 && !seen[size] {
			seen[size] = true
			rule.Displays = append(rule.Displays, size)
		}
	}
	wp.monMu.RUnlock()
	rule.BothSides = wp.cfg != nil && wp.cfg.GetArtworkDisplayMode() == ArtworkDisplaySmartCrop
	return rule
}

// fetchQuery returns the query string a source is fetched with, and the check each fetched image
// must pass (nil: keep all). Page cursors use the same string (page_cursors.go), because a source
// keeps its cursors by the query it was fetched with.
func (wp *Plugin) fetchQuery(q ImageQuery, p provider.ImageProvider, rule provider.SizeRule) (string, func(width, height int) bool) {
	if q.ID == FavoritesQueryID {
		return q.URL, nil
	}
	if sp, ok := p.(provider.SizedQueryProvider); ok {
		return sp.QueryForSize(q.URL, rule)
	}
	return q.URL, nil
}
