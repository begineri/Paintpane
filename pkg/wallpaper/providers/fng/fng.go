// Package fng is the Finnish National Gallery wallpaper provider: the Ateneum (Finnish art of the
// Golden Age: Gallen-Kallela, Edelfelt, Schjerfbeck, Halonen) and the Sinebrychoff Art Museum
// (older European painting). The gallery releases its images under CC0.
//
// The gallery's search API needs a key and its open data is one 29 MB download, so nothing is
// looked up at run time: docs/collections/fng.json carries the title (English, Chinese and the
// Finnish original), artist, year, image address and pixel size of every work, taken from the
// open data by musewall-tools/collection_parsers/fng.py (outside the repo). There is no resizing
// service; the image files come in fixed widths (1000, 2000, 4000 px) and a width larger than the
// original is upscaled, so the collection file names the width that covers a 4K screen without
// going past the original.
package fng

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dixieflatline76/Spice/v2/pkg/curation"
	"github.com/dixieflatline76/Spice/v2/pkg/curation/curated"
	"github.com/dixieflatline76/Spice/v2/pkg/i18n"
	"github.com/dixieflatline76/Spice/v2/pkg/provider"
	"github.com/dixieflatline76/Spice/v2/pkg/ui/schema"
	"github.com/dixieflatline76/Spice/v2/pkg/ui/setting"
	"github.com/dixieflatline76/Spice/v2/pkg/wallpaper"
)

//go:embed fng.png
var iconData []byte

// Provider implements the Finnish National Gallery provider.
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

// NewProvider creates a new Finnish National Gallery provider.
func NewProvider(cfg *wallpaper.Config, client *http.Client) *Provider {
	return &Provider{cfg: cfg, client: client, src: curated.Source{
		ProviderID: ProviderName, Highlights: CollectionHighlights, PageSize: pageSize,
	}}
}

func (p *Provider) ID() string { return ProviderName }

func (p *Provider) Name() string { return i18n.T("Finnish National Gallery") }

// Title is the full name too: the tray and headers show the museum by its full name.
func (p *Provider) Title() string { return i18n.T("Finnish National Gallery") }

func (p *Provider) GetProviderIcon() interface{} { return iconData }

func (p *Provider) Type() provider.ProviderType { return provider.TypeMuseum }

func (p *Provider) GetAttributionType() provider.AttributionType { return provider.AttributionBy }

func (p *Provider) HomeURL() string { return WebBaseURL }

func (p *Provider) SupportsUserQueries() bool { return false }

func (p *Provider) ParseURL(string) (string, error) {
	return "", fmt.Errorf("user queries not supported for the Finnish National Gallery")
}

// GetClient implements provider.CustomClientProvider.
func (p *Provider) GetClient() *http.Client { return p.client }

// GetAPIPacing and GetProcessPacing implement provider.PacedProvider. The collections website
// asks robots for 5 seconds between requests (robots.txt), so images are fetched one at a time
// that far apart, here and when the preview pages are made.
func (p *Provider) GetAPIPacing() time.Duration { return 5 * time.Second }

func (p *Provider) GetProcessPacing() time.Duration { return 5 * time.Second }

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

// thumbnailURL is the 1000 px wide copy of a work, enough for a preview page.
func thumbnailURL(item curation.PreResolvedItem) string {
	for _, w := range []string{"/4000/", "/2000/"} {
		if strings.Contains(item.ImageURL, w) {
			return strings.Replace(item.ImageURL, w, "/1000/", 1)
		}
	}
	return item.ImageURL
}

// FetchThumbnails implements provider.ThumbnailProvider from the collection file.
func (p *Provider) FetchThumbnails(_ context.Context, ids []string) ([]provider.Thumbnail, error) {
	return p.src.Thumbnails(ids, thumbnailURL), nil
}

// --- UI ---

// CreateSettingsPanel returns the museum info panel.
func (p *Provider) CreateSettingsPanel(sm setting.SettingsManager) *schema.PanelSchema {
	return schema.CreateMuseumSettingsPanel(schema.MuseumSettingsConfig{
		ID:          ProviderName,
		Title:       i18n.T("Finnish National Gallery"),
		Location:    i18n.T("Helsinki, Finland"),
		LicenseURL:  LicenseURL,
		Description: i18n.T("Finland's national art museums: the Ateneum, with the Golden Age of Finnish painting (Gallen-Kallela, Edelfelt, Schjerfbeck, Halonen), and the Sinebrychoff Art Museum, with older European painting."),
		MapQuery:    "Ateneum Helsinki",
		WebsiteURL:  WebBaseURL,
		DonateURL:   "https://lahjoita.kansallisgalleria.fi/en/",
	}, sm.OpenURL)
}

// CreateQueryPanel creates the collection toggle panel.
func (p *Provider) CreateQueryPanel(sm setting.SettingsManager, _ string) *schema.PanelSchema {
	return wallpaper.CreateCuratedQueryPanel(p, sm, p.cfg)
}
