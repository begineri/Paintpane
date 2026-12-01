//go:build windows

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"

	"github.com/dixieflatline76/Spice/v2/asset"
	"github.com/dixieflatline76/Spice/v2/config"
	"github.com/dixieflatline76/Spice/v2/pkg/i18n"
)

// trayApp is a test app with a tray, which Fyne's test app does not have.
type trayApp struct{ fyne.App }

func (trayApp) SetSystemTrayMenu(*fyne.Menu)    {}
func (trayApp) SetSystemTrayIcon(fyne.Resource) {}
func (trayApp) SetSystemTrayWindow(fyne.Window) {}

// U1 (docs/ui_refresh.md v52): pointing at the tray icon shows the app's name in the UI language,
// and a change of language reaches it with the next tray rebuild.
func TestTrayTooltipNamesTheAppInTheUILanguage(t *testing.T) {
	var got []string
	old := setSystrayTooltip
	setSystrayTooltip = func(s string) { got = append(got, s) }
	t.Cleanup(func() { setSystrayTooltip = old })
	oldPopup := makeTrayPopup
	makeTrayPopup = func(*SpiceApp) trayPopup { return nil } // no app-drawn menu windows here
	t.Cleanup(func() { makeTrayPopup = oldPopup })
	t.Cleanup(func() { i18n.SetLanguage("en") })

	a := test.NewTempApp(t)
	sa := &SpiceApp{App: trayApp{a}, appConfig: config.NewAppConfig(a.Preferences()), assetMgr: asset.NewManager()}
	for _, c := range []struct{ lang, want string }{
		{"zh", "观画壁纸"},
		{"zh-Hant", "觀畫壁紙"},
		{"en", "Paintpane"},
		{"de", "Paintpane"},
	} {
		i18n.SetLanguage(c.lang)
		sa.setTrayMenu(nil)
		if assert.NotEmpty(t, got, c.lang) {
			assert.Equal(t, c.want, got[len(got)-1], c.lang)
		}
	}
}
