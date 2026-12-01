package wallpaper

import (
	"context"
	"image"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dixieflatline76/Spice/v2/pkg/provider"
)

// sizedSource returns images of the given sizes and narrows its query like Commons does: the
// query it was fetched with is recorded, and the size rule is the check.
type sizedSource struct {
	MockImageProvider
	mu     sync.Mutex
	images []provider.Image
	asked  []string
	rules  []provider.SizeRule
}

func newSizedSource(images ...provider.Image) *sizedSource {
	s := &sizedSource{images: images}
	s.On("ID").Return("A")
	s.On("Type").Return(provider.TypeCommunity)
	return s
}

func (s *sizedSource) FetchImages(_ context.Context, query string, page int) ([]provider.Image, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = append(s.asked, query)
	if page > 1 {
		return nil, nil
	}
	return s.images, nil
}

func (s *sizedSource) QueryForSize(query string, rule provider.SizeRule) (string, func(int, int) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules = append(s.rules, rule)
	if rule.BothSides {
		query += " both"
	}
	return query, rule.Fits
}

func sizedImages() []provider.Image {
	return []provider.Image{
		{ID: "small", Width: 50, Height: 50, Path: "https://example.org/small.jpg"},
		{ID: "portrait", Width: 60, Height: 150, Path: "https://example.org/portrait.jpg"},
		{ID: "large", Width: 150, Height: 150, Path: "https://example.org/large.jpg"},
		{ID: "unknown", Path: "https://example.org/unknown.jpg"},
	}
}

// Queries that return images of any size only download those large enough for a display
// (docs/upstream-spice-2.8.md §9). The session's display is 100x100.
func TestFetchKeepsOnlyImagesLargeEnough(t *testing.T) {
	t.Run("whole picture: one side is enough", func(t *testing.T) {
		isolateWorkingDir(t)
		src := newSizedSource(sizedImages()...)
		wp := sizedSession(t, src)
		wp.cfg.SetArtworkDisplayMode(ArtworkDisplayFull) // the default once settings are loaded
		runFetchRound(t, wp)
		assert.ElementsMatch(t, []string{"A_portrait", "A_large", "A_unknown"}, submittedIDs(wp))
		require.Len(t, src.rules, 1)
		assert.False(t, src.rules[0].BothSides)
		assert.Equal(t, 100, src.rules[0].Displays[0].X, "the tracked display's size, not the never-set screen_width preference")
		assert.Equal(t, []string{"category:Paintings"}, src.asked)
	})
	t.Run("smart crop: both sides", func(t *testing.T) {
		isolateWorkingDir(t)
		src := newSizedSource(sizedImages()...)
		wp := sizedSession(t, src)
		wp.cfg.SetArtworkDisplayMode(ArtworkDisplaySmartCrop)
		runFetchRound(t, wp)
		assert.ElementsMatch(t, []string{"A_large", "A_unknown"}, submittedIDs(wp))
		assert.Equal(t, []string{"category:Paintings both"}, src.asked, "the source is fetched with its narrowed query")
	})
}

// A page whose images are all too small still counts as read: the query goes on to its next page
// instead of wrapping back to page 1 as if it had ended.
func TestFetchMovesOnPastAPageOfSmallImages(t *testing.T) {
	isolateWorkingDir(t)
	src := newSizedSource(provider.Image{ID: "small", Width: 50, Height: 50, Path: "https://example.org/small.jpg"})
	wp := sizedSession(t, src)
	runFetchRound(t, wp)
	assert.Empty(t, submittedIDs(wp))
	assert.Equal(t, 2, wp.queryPages["q1"].Value())
}

// sizedSession is a fetch session with one 100x100 display, as SyncMonitors would track it.
func sizedSession(t *testing.T, src provider.ImageProvider) *Plugin {
	t.Helper()
	wp := session(t, src)
	wp.Monitors = map[int]*MonitorController{
		0: NewMonitorController(0, Monitor{ID: 0, Rect: image.Rect(0, 0, 100, 100)}, wp.store, nil, wp.os, wp.cfg, nil),
	}
	return wp
}
