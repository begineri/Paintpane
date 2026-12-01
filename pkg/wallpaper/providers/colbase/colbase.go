// Package colbase is the provider for Japan's national museums (Tokyo, Kyoto, Nara and Kyushu
// National Museums) through ColBase, their joint collection database: Song and Yuan Chinese
// painting, Japanese ink painting, folding screens, Edo masters and ukiyo-e.
//
// ColBase's terms allow any use, commercial included, on condition that the source is credited and
// an edited image is said to be edited; the app shrinks the images and puts them on a background,
// so the licence link reads "Source: ColBase (resized)". ColBase's detail API needs a key, which
// Paintpane does not have, so the collection file is built from ColBase's open data file
// (opendata.tsv, no key) by musewall-tools/collection_parsers/colbase.py, and each work is shown
// by its representative image only: works whose representative image is not the whole work (a
// screen of a pair shown as a detail, a scroll in its mounting) were left out.
package colbase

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

//go:embed colbase.png
var iconData []byte

// Provider implements the ColBase provider.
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

// NewProvider creates a new provider. It uses its own HTTP client: ColBase is slow to start an
// answer, slower than the app's usual limits allow when it is busy.
func NewProvider(cfg *wallpaper.Config, _ *http.Client) *Provider {
	return &Provider{cfg: cfg, client: newImageClient(), src: curated.Source{
		ProviderID: ProviderName, Highlights: CollectionHighlights, PageSize: pageSize,
	}}
}

func newImageClient() *http.Client {
	return &http.Client{
		Timeout: imageRequestTimeout,
		Transport: retryNotFound{wait: notFoundRetryWait, next: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   wallpaper.HTTPClientDialerTimeout,
				KeepAlive: wallpaper.HTTPClientKeepAlive,
			}).DialContext,
			TLSHandshakeTimeout:   wallpaper.HTTPClientTLSHandshakeTimeout,
			ResponseHeaderTimeout: imageHeaderTimeout,
			MaxIdleConnsPerHost:   2,
		}},
	}
}

// notFoundRetries and notFoundRetryWait: ColBase sometimes answers 404 for an image that is there
// (seen 2026-11-30: the same address gave 404 in about one try in three, sometimes twice in a
// row), so a 404 is asked again.
const (
	notFoundRetries   = 4
	notFoundRetryWait = 3 * time.Second
)

// retryNotFound asks again, up to notFoundRetries times and wait apart, when a GET is answered
// 404. Anything else passes through.
type retryNotFound struct {
	wait time.Duration
	next http.RoundTripper
}

func (r retryNotFound) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := r.next.RoundTrip(req)
	for i := 0; i < notFoundRetries && err == nil && resp.StatusCode == http.StatusNotFound && req.Method == http.MethodGet && req.Body == nil; i++ {
		resp.Body.Close()
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(r.wait):
		}
		resp, err = r.next.RoundTrip(req)
	}
	return resp, err
}

func (p *Provider) ID() string { return ProviderName }

func (p *Provider) Name() string { return i18n.T("National Museums of Japan") }

// Title is the full name too: the tray and headers show the museum by its full name.
func (p *Provider) Title() string { return i18n.T("National Museums of Japan") }

func (p *Provider) GetProviderIcon() interface{} { return iconData }

func (p *Provider) Type() provider.ProviderType { return provider.TypeMuseum }

func (p *Provider) GetAttributionType() provider.AttributionType { return provider.AttributionBy }

func (p *Provider) HomeURL() string { return WebBaseURL }

func (p *Provider) SupportsUserQueries() bool { return false }

func (p *Provider) ParseURL(string) (string, error) {
	return "", fmt.Errorf("user queries not supported for the National Museums of Japan")
}

// GetClient implements provider.CustomClientProvider.
func (p *Provider) GetClient() *http.Client { return p.client }

// GetAPIPacing and GetProcessPacing implement provider.PacedProvider: one image at a time, two
// seconds apart, so the shared server is not loaded.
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

// LocalizedArtist implements provider.ArtistLocalizer.
func (p *Provider) LocalizedArtist(img provider.Image) (string, bool) {
	return p.src.LocalizedArtist(img)
}

// EnrichImage is a no-op: all metadata comes from the collection file.
func (p *Provider) EnrichImage(_ context.Context, img provider.Image) (provider.Image, error) {
	return img, nil
}

// FetchThumbnails implements provider.ThumbnailProvider from the collection file.
func (p *Provider) FetchThumbnails(_ context.Context, ids []string) ([]provider.Thumbnail, error) {
	return p.src.Thumbnails(ids, func(item curation.PreResolvedItem) string { return item.ImageURL }), nil
}

// PreviewLicence implements provider.PreviewLicenceProvider: the preview pages end with the
// source and the note that the thumbnails are edited, as ColBase's terms ask (F2, G-F1).
// The line is returned in English, which the page also uses as its translation key: the page is
// made once and translated when it is opened.
func (p *Provider) PreviewLicence() (string, string) {
	_ = i18n.T("Source: ColBase (National Institutes for Cultural Heritage). Thumbnails resized.") // for gen_i18n
	return "Source: ColBase (National Institutes for Cultural Heritage). Thumbnails resized.", LicenseURL
}

// Credit is the credit line every work carries (in the curated file, shown under the work on the
// preview page): ColBase's own example of a source credit.
const Credit = "出典：ColBase（https://colbase.nich.go.jp/）"

// --- UI ---

// CreateSettingsPanel returns the museum info panel. The licence link carries the credit
// ColBase's terms ask for (source, and that the images are edited).
func (p *Provider) CreateSettingsPanel(sm setting.SettingsManager) *schema.PanelSchema {
	return schema.CreateMuseumSettingsPanel(schema.MuseumSettingsConfig{
		ID:          ProviderName,
		Title:       i18n.T("National Museums of Japan"),
		Location:    i18n.T("Tokyo, Kyoto, Nara and Dazaifu, Japan"),
		LicenseURL:  LicenseURL,
		LicenseText: i18n.T("Source: ColBase (resized)"),
		Description: i18n.T("Japan's four national museums (Tokyo, Kyoto, Nara and Kyushu) through ColBase, their joint collection database: Song and Yuan Chinese painting, Japanese ink painting, folding screens, Edo masters and ukiyo-e."),
		MapQuery:    "Tokyo National Museum",
		WebsiteURL:  WebBaseURL,
		DonateURL:   "https://www.nich.go.jp/kifu_kaiin/",
	}, sm.OpenURL)
}

// CreateQueryPanel creates the collection toggle panel.
func (p *Provider) CreateQueryPanel(sm setting.SettingsManager, _ string) *schema.PanelSchema {
	return wallpaper.CreateCuratedQueryPanel(p, sm, p.cfg)
}
