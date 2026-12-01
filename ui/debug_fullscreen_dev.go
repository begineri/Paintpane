//go:build !release

package ui

import (
	"net/http"

	"github.com/dixieflatline76/Spice/v2/pkg/wallpaper"
)

// registerFullScreenRoutes adds the dev routes for the pause in full screen (S2-18). They let a
// session test the pause without putting a full-screen window over the person's work:
//
//	POST /debug/fullscreen/fake?busy=1|0|real  replace the full-screen check (real: the system's)
//	POST /debug/fullscreen/check               run one check now instead of waiting 15 s
//
// The pause's state is in GET /debug/state (wallpaper.fullScreen).
func registerFullScreenRoutes(handle func(string, http.HandlerFunc)) {
	handle("fullscreen/fake", func(w http.ResponseWriter, r *http.Request) {
		if !requirePost(w, r) {
			return
		}
		switch v := r.URL.Query().Get("busy"); v {
		case "1":
			wallpaper.SetFullScreenCheck(func() (bool, string) { return true, "debug: full screen" })
		case "0":
			wallpaper.SetFullScreenCheck(func() (bool, string) { return false, "" })
		case "real":
			wallpaper.SetFullScreenCheck(nil)
		default:
			http.Error(w, "busy must be 1, 0 or real", http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"busy": r.URL.Query().Get("busy")})
	})
	handle("fullscreen/check", func(w http.ResponseWriter, r *http.Request) {
		if !requirePost(w, r) {
			return
		}
		wp := wallpaper.GetInstance()
		wp.CheckFullScreen()
		writeJSON(w, wp.DebugState().FullScreen)
	})
}
