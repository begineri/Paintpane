// Package nasjonalmuseet is the provider for the National Museum of Norway (Nasjonalmuseet, Oslo):
// Munch, the Norwegian landscape painters (Dahl, Fearnley, Gude, Balke), the painters of 1880–1910
// (Krohg, Backer, Kielland, Thaulow, Sohlberg, Astrup, Kittelsen) and French masters.
//
// Works without a copyright notice are free to use; the museum's photographs are CC BY 4.0, which
// asks for credit (photographer and museum). The museum's official API was retired, so nothing is
// looked up at run time: docs/collections/nasjonalmuseet.json carries each work's title (English
// and Chinese), artist, year, IIIF image address, pixel size and credit line, built offline from
// the site's own search data by musewall-tools/collection_parsers/nasjonalmuseet.py.
package nasjonalmuseet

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

//go:embed nasjonalmuseet.png
var iconData []byte

// Provider implements the National Museum of Norway provider.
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

// NewProvider creates a new National Museum of Norway provider.
func NewProvider(cfg *wallpaper.Config, client *http.Client) *Provider {
	return &Provider{cfg: cfg, client: client, src: curated.Source{
		ProviderID: ProviderName, Highlights: CollectionHighlights, PageSize: pageSize,
	}}
}

func (p *Provider) ID() string { return ProviderName }

func (p *Provider) Name() string { return i18n.T("National Museum of Norway") }

// Title is the full name too: the tray and headers show the museum by its full name.
func (p *Provider) Title() string { return i18n.T("National Museum of Norway") }

func (p *Provider) GetProviderIcon() interface{} { return iconData }

func (p *Provider) Type() provider.ProviderType { return provider.TypeMuseum }

func (p *Provider) GetAttributionType() provider.AttributionType { return provider.AttributionBy }

func (p *Provider) HomeURL() string { return WebBaseURL }

func (p *Provider) SupportsUserQueries() bool { return false }

func (p *Provider) ParseURL(string) (string, error) {
	return "", fmt.Errorf("user queries not supported for the National Museum of Norway")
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
// server scales, so the preview takes a 1000 px copy.
func (p *Provider) FetchThumbnails(_ context.Context, ids []string) ([]provider.Thumbnail, error) {
	return p.src.Thumbnails(ids, thumbnailURL), nil
}

// thumbnailURL is the 1000 px copy of a work.
func thumbnailURL(item curation.PreResolvedItem) string {
	const full = "/full/!3840,3840/0/default.jpg"
	if n := len(item.ImageURL) - len(full); n > 0 && item.ImageURL[n:] == full {
		return item.ImageURL[:n] + "/full/!1000,1000/0/default.jpg"
	}
	return item.ImageURL
}

// PreviewLicence implements provider.PreviewLicenceProvider: the preview pages end with the
// licence of the photographs (F2, G-F1).
func (p *Provider) PreviewLicence() (string, string) {
	_ = i18n.T("Images: Nasjonalmuseet, CC BY 4.0. Thumbnails resized.") // for gen_i18n
	return previewLicence, LicenseURL
}

// --- UI ---

// CreateSettingsPanel returns the museum info panel. The licence link names the licence and who
// is credited (F2, S1-D4).
func (p *Provider) CreateSettingsPanel(sm setting.SettingsManager) *schema.PanelSchema {
	return schema.CreateMuseumSettingsPanel(schema.MuseumSettingsConfig{
		ID:          ProviderName,
		Title:       i18n.T("National Museum of Norway"),
		Location:    i18n.T("Oslo, Norway"),
		LicenseURL:  LicenseURL,
		LicenseText: i18n.T("Photos CC BY 4.0, Nasjonalmuseet"),
		Description: i18n.T("Norway's national museum of art in Oslo: Munch's The Scream and The Dance of Life, Norwegian fjords and mountains by Dahl, Fearnley and Gude, the painters of the 1880s to 1910s, and French masters."),
		MapQuery:    "Nasjonalmuseet Oslo",
		WebsiteURL:  WebBaseURL,
		DonateURL:   "https://www.nasjonalmuseet.no/en/membership/",
	}, sm.OpenURL)
}

// CreateQueryPanel creates the collection toggle panel.
func (p *Provider) CreateQueryPanel(sm setting.SettingsManager, _ string) *schema.PanelSchema {
	return wallpaper.CreateCuratedQueryPanel(p, sm, p.cfg)
}
