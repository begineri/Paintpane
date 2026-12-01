package wallpaper

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dixieflatline76/Spice/v2/pkg/provider"
	"github.com/dixieflatline76/Spice/v2/pkg/ui/schema"
	"github.com/dixieflatline76/Spice/v2/pkg/ui/setting"
)

// addURLSource accepts any address, as Getty and the National Palace Museum did, and records the
// address its collection list was built with.
type addURLSource struct {
	MockProvider
	queries bool
	got     string
}

func (p *addURLSource) SupportsUserQueries() bool                                       { return p.queries }
func (p *addURLSource) ParseURL(u string) (string, error)                               { return u, nil }
func (p *addURLSource) Type() provider.ProviderType                                     { return provider.TypeCommunity }
func (p *addURLSource) CreateSettingsPanel(setting.SettingsManager) *schema.PanelSchema { return nil }
func (p *addURLSource) CreateQueryPanel(_ setting.SettingsManager, pendingURL string) *schema.PanelSchema {
	p.got = pendingURL
	return &schema.PanelSchema{}
}

// An address handed to the Add dialog (/add) is filled in on the source it belongs to. A source
// without user collections that sorts first (Getty before Pexels) must not take it.
func TestAddedAddressReachesItsSource(t *testing.T) {
	ResetConfig()
	cfg := GetConfig(NewMockPreferences())
	cfg.Queries = []ImageQuery{}
	museum := &addURLSource{MockProvider: MockProvider{IDVal: "Getty", TitleVal: "Getty"}}
	pexels := &addURLSource{MockProvider: MockProvider{IDVal: "Pexels", TitleVal: "Pexels"}, queries: true}
	wp := &Plugin{cfg: cfg, providers: map[string]provider.ImageProvider{"Getty": museum, "Pexels": pexels}}
	const u = "https://www.pexels.com/collections/abc-123/"
	wp.pendingAddUrl = u
	wp.focusProviderName = "Pexels"

	NewPrefsPanelBuilder(wp, NewMockSettingsManager()).BuildSources()

	assert.Equal(t, u, pexels.got, "the Pexels collection list opens with the address filled in")
	assert.Empty(t, museum.got)
	assert.Empty(t, wp.pendingAddUrl, "the address is used once")
}
