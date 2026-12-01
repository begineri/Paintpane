// Package pinakothek is the provider for the Bavarian State Painting Collections
// (Bayerische Staatsgemäldesammlungen) in Munich: the Alte Pinakothek (Dürer, Altdorfer, Rubens,
// Rembrandt), the Neue Pinakothek (Friedrich, Spitzweg, the Impressionists, van Gogh) and the
// Schack Collection.
//
// The museum's photographs of public-domain works are CC BY-SA 4.0: each work is credited with
// the museum and the gallery, and the thumbnails on the preview pages, being resized copies, are
// offered under CC BY-SA 4.0 as well. Nothing is looked up at run time:
// docs/collections/pinakothek.json carries each work's title (English and Chinese, translated
// from the German), artist, year, image address, pixel size and credit, built offline from the
// collections site's own search data by musewall-tools/collection_parsers/pinakothek.py.
package pinakothek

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

//go:embed pinakothek.png
var iconData []byte

// Provider implements the Bavarian State Painting Collections provider.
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

// NewProvider creates a new Bavarian State Painting Collections provider.
func NewProvider(cfg *wallpaper.Config, client *http.Client) *Provider {
	return &Provider{cfg: cfg, client: client, src: curated.Source{
		ProviderID: ProviderName, Highlights: CollectionHighlights, PageSize: pageSize,
	}}
}

func (p *Provider) ID() string { return ProviderName }

func (p *Provider) Name() string { return i18n.T("Bavarian State Painting Collections") }

// Title is the full name too: the tray and headers show the museum by its full name.
func (p *Provider) Title() string { return i18n.T("Bavarian State Painting Collections") }

func (p *Provider) GetProviderIcon() interface{} { return iconData }

func (p *Provider) Type() provider.ProviderType { return provider.TypeMuseum }

func (p *Provider) GetAttributionType() provider.AttributionType { return provider.AttributionBy }

func (p *Provider) HomeURL() string { return WebBaseURL }

func (p *Provider) SupportsUserQueries() bool { return false }

func (p *Provider) ParseURL(string) (string, error) {
	return "", fmt.Errorf("user queries not supported for the Bavarian State Painting Collections")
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

// FetchThumbnails implements provider.ThumbnailProvider from the collection file. The image
// addresses are signed and cannot be scaled, so the preview takes the full copy and shrinks it.
func (p *Provider) FetchThumbnails(_ context.Context, ids []string) ([]provider.Thumbnail, error) {
	return p.src.Thumbnails(ids, func(item curation.PreResolvedItem) string { return item.ImageURL }), nil
}

// PreviewLicence implements provider.PreviewLicenceProvider: the preview pages end with the
// licence of the photographs (F2, G-F1).
func (p *Provider) PreviewLicence() (string, string) {
	_ = i18n.T("Images: Bayerische Staatsgemäldesammlungen, CC BY-SA 4.0. The resized thumbnails on this page are also CC BY-SA 4.0.") // for gen_i18n
	return previewLicence, LicenseURL
}

// --- UI ---

// CreateSettingsPanel returns the museum info panel. The licence link names the licence and who
// is credited (F2, S1-D4).
func (p *Provider) CreateSettingsPanel(sm setting.SettingsManager) *schema.PanelSchema {
	return schema.CreateMuseumSettingsPanel(schema.MuseumSettingsConfig{
		ID:          ProviderName,
		Title:       i18n.T("Bavarian State Painting Collections"),
		Location:    i18n.T("Munich, Germany"),
		LicenseURL:  LicenseURL,
		LicenseText: i18n.T("Photos CC BY-SA 4.0, Bayerische Staatsgemäldesammlungen"),
		Description: i18n.T("The Bavarian State Painting Collections in Munich: the Alte Pinakothek with Dürer, Altdorfer, Rubens and Rembrandt, the Neue Pinakothek with Friedrich, Spitzweg, the Impressionists and van Gogh, and the Schack Collection of German Romantic painting."),
		MapQuery:    "Alte Pinakothek München",
		WebsiteURL:  WebBaseURL,
		DonateURL:   "https://www.pinakothek.de/de/museum/foerdervereine-und-stiftungen",
	}, sm.OpenURL)
}

// CreateQueryPanel creates the collection toggle panel.
func (p *Provider) CreateQueryPanel(sm setting.SettingsManager, _ string) *schema.PanelSchema {
	return wallpaper.CreateCuratedQueryPanel(p, sm, p.cfg)
}
