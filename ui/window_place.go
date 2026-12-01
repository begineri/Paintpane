package ui

import (
	"image"

	"fyne.io/fyne/v2"

	utilLog "github.com/dixieflatline76/Spice/v2/util/log"
)

// monitorCenterer is a window that can be centred on a chosen monitor before it first shows: the
// desktop window of Paintpane's patched Fyne (third_party/fyne, CenterOnMonitorAt).
type monitorCenterer interface {
	CenterOnMonitorAt(x, y int)
}

// centerOnDisplay centres w in the work area of the display at screen (desktop pixels, as the
// wallpaper plugin knows its monitors), keeping it inside that work area. With no screen, or a
// window that cannot be placed (the headless test driver), it is CenterOnScreen: the primary
// display. Tune Image uses it to open on the display it adjusts (U2, docs/ui_refresh.md v52).
func centerOnDisplay(w fyne.Window, screen image.Rectangle) {
	if !screen.Empty() {
		if c, ok := w.(monitorCenterer); ok {
			mid := screen.Min.Add(screen.Size().Div(2))
			utilLog.Debugf("Window %q: centring on the display at %v", w.Title(), screen)
			c.CenterOnMonitorAt(mid.X, mid.Y)
			return
		}
		utilLog.Debugf("Window %q cannot be placed on a display (%T); centring on the primary display", w.Title(), w)
	}
	w.CenterOnScreen()
}
