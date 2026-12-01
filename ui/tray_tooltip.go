package ui

import "github.com/dixieflatline76/Spice/v2/pkg/i18n"

// trayTooltip is the text Windows shows while the pointer rests on the tray icon: the app's name
// in the UI language, “观画壁纸” / “觀畫壁紙” / "Paintpane" (U1, docs/ui_refresh.md v52).
func trayTooltip() string { return i18n.T("Paintpane") }

// refreshTrayTooltip sets the tray icon's tooltip. setTrayMenu calls it on every rebuild, so the
// tooltip follows a change of UI language. A call made before the tray icon exists fails inside
// systray (it logs and returns), so the tooltip is set again the next time instead of only once;
// the shell call behind it is small.
func (sa *SpiceApp) refreshTrayTooltip() {
	if setSystrayTooltip != nil {
		setSystrayTooltip(trayTooltip())
	}
}
