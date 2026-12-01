package wallpaper

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dixieflatline76/Spice/v2/pkg/provider"
)

// Upstream Spice 2.8.1 (#146) found these three in its Next; ours had them too
// (docs/upstream-spice-2.8.md §3.3).

type nextFixture struct {
	t       *testing.T
	dir     string
	store   *ImageStore
	desktop *recordingOS
	mc      *MonitorController
}

func newNextFixture(t *testing.T) *nextFixture {
	t.Helper()
	f := &nextFixture{t: t, dir: t.TempDir(), store: NewImageStore()}
	f.store.SetAsyncSave(false)
	f.desktop = &recordingOS{monitors: []Monitor{{ID: 0, Rect: image.Rect(0, 0, 800, 500)}}, set: map[int][]string{}}
	f.mc = NewMonitorController(0, f.desktop.monitors[0], f.store, nil, f.desktop, nil, nil)
	return f
}

func (f *nextFixture) path(id string) string { return filepath.Join(f.dir, id+".jpg") }

func (f *nextFixture) add(ids ...string) {
	f.t.Helper()
	for _, id := range ids {
		require.NoError(f.t, os.WriteFile(f.path(id), []byte("x"), 0o600))
		require.True(f.t, f.store.Add(provider.Image{ID: id, FilePath: f.path(id), DerivativePaths: map[string]string{"800x500": f.path(id)}}))
	}
}

// show makes id the image on screen, as if Next had shown it.
func (f *nextFixture) show(id string) {
	f.mc.State.CurrentID = id
	f.mc.State.CurrentImage, _ = f.store.GetByID(id)
	f.mc.State.CurrentImage.FilePath = f.path(id)
	f.mc.State.History = append(f.mc.State.History, id)
}

// Next whose pick has lost its file goes on to the next image instead of doing nothing, and does
// not record the missing one as shown.
func TestNextGoesOnWhenThePickedFileIsGone(t *testing.T) {
	f := newNextFixture(t)
	f.add("a", "gone", "b")
	f.show("a")
	require.NoError(t, os.Remove(f.path("gone")))
	f.mc.State.ShuffleIDs = []string{"a", "gone", "b"}
	f.mc.State.RandomPos = 1

	f.mc.next(true)

	assert.Equal(t, []string{f.path("b")}, f.desktop.set[0], "Next shows the image after the missing one")
	assert.Equal(t, "b", f.mc.State.CurrentID)
	assert.Equal(t, []string{"a", "b"}, f.mc.State.History, "the missing image was never shown")
	_, inBucket := f.store.GetByID("gone")
	assert.True(t, inBucket, "the image stays in the library; only its copy for this screen is dropped")
	assert.NotContains(t, f.store.GetIDsForResolution("800x500"), "gone")

	// Prev goes back to the image shown before, not to the missing one.
	f.mc.prev()
	assert.Equal(t, "a", f.mc.State.CurrentID)
}

// When every image Next could pick has lost its file, the screen keeps its picture and the monitor
// waits for new images.
func TestNextWaitsWhenEveryFileIsGone(t *testing.T) {
	f := newNextFixture(t)
	f.add("a", "gone1", "gone2")
	f.show("a")
	require.NoError(t, os.Remove(f.path("gone1")))
	require.NoError(t, os.Remove(f.path("gone2")))
	f.mc.State.ShuffleIDs = []string{"a", "gone1", "gone2"}
	f.mc.State.RandomPos = 1

	f.mc.next(true)

	assert.Empty(t, f.desktop.set[0])
	assert.Equal(t, "a", f.mc.State.CurrentID)
	assert.Equal(t, []string{"a"}, f.mc.State.History)
}

// At the cache limit old images are evicted while new ones arrive. Next keeps the order of the
// images already shown instead of starting a new deck, which would bring them back at once.
func TestNextKeepsShownImagesShownWhenImagesAreEvicted(t *testing.T) {
	f := newNextFixture(t)
	f.add("a", "b", "c", "d", "e", "f")
	f.mc.State.ShuffleIDs = []string{"a", "b", "c", "d", "e", "f"}
	f.mc.State.RandomPos = 4 // a, b, c, d shown
	f.show("d")

	f.store.Remove("a") // evicted at the cache limit
	f.add("g")          // a new arrival

	f.mc.next(true)

	assert.Equal(t, []string{"b", "c", "d"}, f.mc.State.ShuffleIDs[:3], "shown images keep their place")
	assert.Equal(t, 4, f.mc.State.RandomPos, "three shown, one more now")
	assert.Contains(t, []string{"e", "f", "g"}, f.mc.State.CurrentID, "Next shows an image not shown yet")
	assert.ElementsMatch(t, []string{"b", "c", "d", "e", "f", "g"}, f.mc.State.ShuffleIDs)
}

// Blocking or hiding images shrinks the bucket; that does not start the deck over either.
func TestNextKeepsShownImagesShownWhenTheBucketShrinks(t *testing.T) {
	f := newNextFixture(t)
	f.add("a", "b", "c", "d", "e", "f")
	f.mc.State.ShuffleIDs = []string{"a", "b", "c", "d", "e", "f"}
	f.mc.State.RandomPos = 3
	f.show("c")

	f.store.Remove("f")

	f.mc.next(true)

	assert.Equal(t, []string{"a", "b", "c"}, f.mc.State.ShuffleIDs[:3], "shown images keep their place")
	assert.ElementsMatch(t, []string{"a", "b", "c", "d", "e"}, f.mc.State.ShuffleIDs)
	assert.Equal(t, 4, f.mc.State.RandomPos)
	assert.Contains(t, []string{"d", "e"}, f.mc.State.CurrentID)
}

// A fetch round queues downloads; the images arrive later and reach each deck at its next Next
// (growShuffle). The round used to tell every monitor to reshuffle its whole deck, so images shown
// minutes ago came back.
func TestFetchRoundDoesNotReshuffleMonitors(t *testing.T) {
	isolateWorkingDir(t)
	var images []provider.Image
	for i := 0; i < 3; i++ {
		images = append(images, provider.Image{ID: fmt.Sprintf("new%d", i), Path: fmt.Sprintf("https://example.org/%d.jpg", i)})
	}
	wp := session(t, providerReturning(images, nil))
	mc := NewMonitorController(0, Monitor{ID: 0, Rect: image.Rect(0, 0, 100, 100)}, wp.store, nil, wp.os, wp.cfg, nil)
	wp.Monitors = map[int]*MonitorController{0: mc}

	runFetchRound(t, wp)

	require.NotEmpty(t, submittedIDs(wp), "the round queued downloads")
	assert.Empty(t, mc.Commands, "no command was sent to the monitor")
}
