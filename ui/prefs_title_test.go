package ui

import (
	"testing"

	"fyne.io/fyne/v2/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dixieflatline76/Spice/v2/pkg/i18n"
)

// The settings window's title follows a language switch made on the General page, like the
// page itself, without closing and reopening the window (owner, 2026-12-09: the window still
// said 观画壁纸设置 after switching to English).
func TestScenarioLanguageSwitchRenamesWindow(t *testing.T) {
	i18n.SetLanguage("zh")
	t.Cleanup(func() { i18n.SetLanguage("en") })
	s := newScenario(t)
	require.Equal(t, "观画壁纸设置", s.w.Title())

	s.sa.prefsNav.Select(pageGeneral)
	lang, ok := s.sa.prefsSM.allWidgets["language"].(*widget.Select)
	require.True(t, ok, "Language is a drop-down")
	require.Contains(t, lang.Options, "English")
	lang.SetSelected("English")
	s.sa.prefsSM.FlushPending()
	flushUI() // the rebuild that the switch queues

	assert.Equal(t, "Paintpane settings", s.w.Title())
	assert.True(t, s.shows("Language"), "the page is in English too")
}
