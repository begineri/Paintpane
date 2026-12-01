//go:build !wasm && !test_web_driver

package glfw

import "testing"

// PAINTPANE: CenterOnMonitorAt centres a window in a monitor's work area and keeps it inside.
func TestCenterInArea(t *testing.T) {
	cases := []struct {
		name                   string
		ax, ay, aw, ah, vw, vh int
		x, y                   int
	}{
		{"centred on a second display right of the first", 2560, 0, 1920, 1032, 600, 500, 2560 + 660, 266},
		{"display left of the primary (negative x)", -1920, 0, 1920, 1040, 600, 500, -1920 + 660, 270},
		{"taller than the work area: top edge", 0, 0, 1280, 680, 600, 800, 340, 0},
		{"wider than the work area: left edge", 100, 0, 400, 1000, 600, 500, 100, 250},
	}
	for _, c := range cases {
		x, y := centerInArea(c.ax, c.ay, c.aw, c.ah, c.vw, c.vh)
		if x != c.x || y != c.y {
			t.Errorf("%s: got (%d, %d), want (%d, %d)", c.name, x, y, c.x, c.y)
		}
	}
}
