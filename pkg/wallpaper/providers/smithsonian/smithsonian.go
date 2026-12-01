// Package smithsonian is the Smithsonian National Museum of Asian Art wallpaper provider: Chinese
// and Japanese paintings from the Freer Gallery of Art (hanging scrolls, folding screens, album
// leaves, Hokusai), released by the Smithsonian under CC0.
//
// The Smithsonian's API needs a key, so nothing is looked up at run time: docs/collections/
// smithsonian.json carries the title and artist (English, Chinese and, for Japanese works,
// Japanese), date, image address and pixel size of every work, taken from the Open Access
// metadata by musewall-tools/collection_parsers/smithsonian.py (outside the repo). The images are
// the full-size files the Smithsonian publishes on Amazon S3; the app shrinks them after download.
package smithsonian

import (
	"context"
	_ "embed"
	"fmt"
	"net"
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

//go:embed smithsonian.png
var iconData []byte

// Provider implements the Smithsonian National Museum of Asian Art provider.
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

// NewProvider creates a new provider. It uses its own HTTP client, because the image files are
// larger than the app's usual time limit allows for on a slow line.
func NewProvider(cfg *wallpaper.Config, _ *http.Client) *Provider {
	return &Provider{cfg: cfg, client: newImageClient(), src: curated.Source{
		ProviderID: ProviderName, Highlights: CollectionHighlights, PageSize: pageSize,
	}}
}

// newImageClient is the app's usual connection setup with more time for a whole download.
func newImageClient() *http.Client {
	return &http.Client{
		Timeout: imageRequestTimeout,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   wallpaper.HTTPClientDialerTimeout,
				KeepAlive: wallpaper.HTTPClientKeepAlive,
			}).DialContext,
			TLSHandshakeTimeout:   wallpaper.HTTPClientTLSHandshakeTimeout,
			ResponseHeaderTimeout: imageHeaderTimeout,
			MaxIdleConnsPerHost:   2,
		},
	}
}

func (p *Provider) ID() string { return ProviderName }

func (p *Provider) Name() string { return i18n.T("Smithsonian National Museum of Asian Art") }

// Title is the full name too: the tray and headers show the museum by its full name.
func (p *Provider) Title() string { return i18n.T("Smithsonian National Museum of Asian Art") }

func (p *Provider) GetProviderIcon() interface{} { return iconData }

func (p *Provider) Type() provider.ProviderType { return provider.TypeMuseum }

func (p *Provider) GetAttributionType() provider.AttributionType { return provider.AttributionBy }

func (p *Provider) HomeURL() string { return WebBaseURL }

func (p *Provider) SupportsUserQueries() bool { return false }

func (p *Provider) ParseURL(string) (string, error) {
	return "", fmt.Errorf("user queries not supported for the Smithsonian National Museum of Asian Art")
}

// GetClient implements provider.CustomClientProvider.
func (p *Provider) GetClient() *http.Client { return p.client }

// GetAPIPacing and GetProcessPacing implement provider.PacedProvider: the files are large, so
// they are fetched one after the other.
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

// LocalizedArtist implements provider.ArtistLocalizer: painters are written in Chinese
// characters in the Chinese and Japanese interfaces.
func (p *Provider) LocalizedArtist(img provider.Image) (string, bool) {
	return p.src.LocalizedArtist(img)
}

// EnrichImage is a no-op: all metadata comes from the collection file.
func (p *Provider) EnrichImage(_ context.Context, img provider.Image) (provider.Image, error) {
	return img, nil
}

// FetchThumbnails implements provider.ThumbnailProvider from the collection file. There is no
// smaller copy, so a preview uses the full file.
func (p *Provider) FetchThumbnails(_ context.Context, ids []string) ([]provider.Thumbnail, error) {
	return p.src.Thumbnails(ids, func(item curation.PreResolvedItem) string { return item.ImageURL }), nil
}

// --- UI ---

// CreateSettingsPanel returns the museum info panel.
func (p *Provider) CreateSettingsPanel(sm setting.SettingsManager) *schema.PanelSchema {
	return schema.CreateMuseumSettingsPanel(schema.MuseumSettingsConfig{
		ID:          ProviderName,
		Title:       i18n.T("Smithsonian National Museum of Asian Art"),
		Location:    i18n.T("Washington, DC, USA"),
		LicenseURL:  LicenseURL,
		Description: i18n.T("The Smithsonian's museum of Asian art, which includes the Freer Gallery of Art: Chinese landscapes and birds and flowers, Japanese folding screens, Rinpa and ukiyo-e, and one of the great collections of Hokusai's paintings."),
		MapQuery:    "Freer Gallery of Art Washington",
		WebsiteURL:  WebBaseURL,
		DonateURL:   "https://asia.si.edu/support/make-a-gift/",
	}, sm.OpenURL)
}

// CreateQueryPanel creates the collection toggle panel.
func (p *Provider) CreateQueryPanel(sm setting.SettingsManager, _ string) *schema.PanelSchema {
	return wallpaper.CreateCuratedQueryPanel(p, sm, p.cfg)
}
