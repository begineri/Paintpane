package ui

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
)

// placedWindow records how it was asked to centre itself.
type placedWindow struct {
	fyne.Window
	at       *image.Point
	centered bool
}

func (w *placedWindow) CenterOnMonitorAt(x, y int) { w.at = &image.Point{X: x, Y: y} }
func (w *placedWindow) CenterOnScreen()            { w.centered = true }

// U2 (docs/ui_refresh.md v52): Tune Image for display 2 opens on display 2. The window is asked to
// centre on the monitor holding display 2's middle; without a display it centres as before.
func TestTuneImageOpensOnTheDisplayItAdjusts(t *testing.T) {
	test.NewTempApp(t)

	second := image.Rect(2560, 0, 4480, 1080) // right of a 2560-wide primary
	w := &placedWindow{Window: test.NewWindow(nil)}
	centerOnDisplay(w, second)
	if assert.NotNil(t, w.at) {
		assert.Equal(t, image.Pt(3520, 540), *w.at)
	}
	assert.False(t, w.centered)

	left := image.Rect(-1920, 0, 0, 1080) // a display left of the primary
	w = &placedWindow{Window: test.NewWindow(nil)}
	centerOnDisplay(w, left)
	if assert.NotNil(t, w.at) {
		assert.Equal(t, image.Pt(-960, 540), *w.at)
	}

	w = &placedWindow{Window: test.NewWindow(nil)}
	centerOnDisplay(w, image.Rectangle{})
	assert.Nil(t, w.at)
	assert.True(t, w.centered, "no display known: the primary display, as before")

	// A window that cannot be placed (the headless driver) still centres.
	plain := test.NewWindow(nil)
	centerOnDisplay(plain, second)
}
