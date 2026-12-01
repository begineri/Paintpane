// Package lacma is the provider for the Los Angeles County Museum of Art: European painting from
// the Renaissance to the Impressionists, American painting, colonial Latin American painting, and
// Indian and Persian painting.
//
// The museum marks its public-domain images "use without restriction" (terms of use); it asks for,
// but does not require, credit. Nothing is looked up at run time: docs/collections/lacma.json
// carries each work's title (English and Chinese), artist, year, image address and pixel size,
// built offline from the collections site's own search data by
// musewall-tools/collection_parsers/lacma.py. The images are the 4096 px "desktop" copies.
package lacma

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"time"

	"github.com/dixieflatline76/Spice/v2/pkg/curation"
	"github.com/dixieflatline76/Spice/v2/pkg/curation/curated"
	"github.com/dixieflatline76/Spice/v2/pkg/i18n"
	"github.com/dixieflatline76/Spice/v2/pkg/provider"
	"github.com/dixieflatline76/Spice/v2/pkg/ui/schema"
	"github.com/dixieflatline76/Spice/v2/pkg/ui/setting"
	"github.com/dixieflatline76/Spice/v2/pkg/wallpaper"
)

//go:embed lacma.png
var iconData []byte

// Provider implements the Los Angeles County Museum of Art provider.
type Provider struct {
	cfg    *wallpaper.Config
	client *http.Client
	src    curated.Source
}

func init() {
	wallpaper.RegisterProvider(ProviderName, func(cfg *wallpaper.Config, client *http.Client) provider.ImageProvider {
		return NewProvider(cfg, client)
	})
}

// NewProvider creates a new Los Angeles County Museum of Art provider.
func NewProvider(cfg *wallpaper.Config, client *http.Client) *Provider {
	return &Provider{cfg: cfg, client: client, src: curated.Source{
		ProviderID: ProviderName, Highlights: CollectionHighlights, PageSize: pageSize,
	}}
}

func (p *Provider) ID() string { return ProviderName }

func (p *Provider) Name() string { return i18n.T("Los Angeles County Museum of Art") }

// Title is the full name too: the tray and headers show the museum by its full name.
func (p *Provider) Title() string { return i18n.T("Los Angeles County Museum of Art") }

func (p *Provider) GetProviderIcon() interface{} { return iconData }

func (p *Provider) Type() provider.ProviderType { return provider.TypeMuseum }

func (p *Provider) GetAttributionType() provider.AttributionType { return provider.AttributionBy }

func (p *Provider) HomeURL() string { return WebBaseURL }

func (p *Provider) SupportsUserQueries() bool { return false }

func (p *Provider) ParseURL(string) (string, error) {
	return "", fmt.Errorf("user queries not supported for the Los Angeles County Museum of Art")
}

// GetClient implements provider.CustomClientProvider.
func (p *Provider) GetClient() *http.Client { return p.client }

// GetAPIPacing and GetProcessPacing implement provider.PacedProvider: one image at a time.
func (p *Provider) GetAPIPacing() time.Duration { return time.Second }

func (p *Provider) GetProcessPacing() time.Duration { return 2 * time.Second }

// GetDownloadHeaders implements provider.HeaderProvider.
func (p *Provider) GetDownloadHeaders() map[string]string {
	return map[string]string{"User-Agent": "Paintpane"}
}

// FetchImages returns one page of a curated collection from the collection file; no request is
// made here.
func (p *Provider) FetchImages(_ context.Context, query string, page int) ([]provider.Image, error) {
	return p.src.FetchImages(query, page)
}

// LocalizedTitle implements provider.TitleLocalizer.
func (p *Provider) LocalizedTitle(img provider.Image) (string, bool) {
	return p.src.LocalizedTitle(img)
}

// EnrichImage is a no-op: all metadata comes from the collection file.
func (p *Provider) EnrichImage(_ context.Context, img provider.Image) (provider.Image, error) {
	return img, nil
}

// FetchThumbnails implements provider.ThumbnailProvider from the collection file. The preview
// takes the same 4096 px copy and shrinks it.
func (p *Provider) FetchThumbnails(_ context.Context, ids []string) ([]provider.Thumbnail, error) {
	return p.src.Thumbnails(ids, func(item curation.PreResolvedItem) string { return item.ImageURL }), nil
}

// --- UI ---

// CreateSettingsPanel returns the museum info panel. The images are public domain, so no credit
// is shown (F1).
func (p *Provider) CreateSettingsPanel(sm setting.SettingsManager) *schema.PanelSchema {
	return schema.CreateMuseumSettingsPanel(schema.MuseumSettingsConfig{
		ID:          ProviderName,
		Title:       i18n.T("Los Angeles County Museum of Art"),
		Location:    i18n.T("Los Angeles, CA, USA"),
		LicenseURL:  LicenseURL,
		LicenseText: i18n.T("Public domain images, free to use"),
		Description: i18n.T("The largest art museum in the western United States: European painting from the Renaissance to the Impressionists, American painting and the California landscape, and painting from the Spanish Americas."),
		MapQuery:    "Los Angeles County Museum of Art",
		WebsiteURL:  WebBaseURL,
		DonateURL:   "https://www.lacma.org/support/ways-to-give",
	}, sm.OpenURL)
}

// CreateQueryPanel creates the collection toggle panel.
func (p *Provider) CreateQueryPanel(sm setting.SettingsManager, _ string) *schema.PanelSchema {
	return wallpaper.CreateCuratedQueryPanel(p, sm, p.cfg)
}
