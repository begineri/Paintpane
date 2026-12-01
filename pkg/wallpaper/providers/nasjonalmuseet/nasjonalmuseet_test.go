package nasjonalmuseet

import (
	"context"
	"encoding/json"
	"html"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dixieflatline76/Spice/v2/asset/galleries"
	"github.com/dixieflatline76/Spice/v2/internal/nettest"
	"github.com/dixieflatline76/Spice/v2/pkg/curation"
	"github.com/dixieflatline76/Spice/v2/pkg/i18n"
	"github.com/dixieflatline76/Spice/v2/pkg/provider"
	"github.com/dixieflatline76/Spice/v2/pkg/wallpaper"
)

var (
	_ provider.ImageProvider          = (*Provider)(nil)
	_ provider.ThumbnailProvider      = (*Provider)(nil)
	_ provider.HeaderProvider         = (*Provider)(nil)
	_ provider.PacedProvider          = (*Provider)(nil)
	_ provider.TitleLocalizer         = (*Provider)(nil)
	_ provider.CustomClientProvider   = (*Provider)(nil)
	_ provider.PreviewLicenceProvider = (*Provider)(nil)
)

func useLanguage(t *testing.T, lang string) {
	t.Helper()
	i18n.SetLanguage(lang)
	t.Cleanup(func() { i18n.SetLanguage("") })
}

func TestIdentity(t *testing.T) {
	useLanguage(t, "en")
	p := NewProvider(nil, nil)
	assert.Equal(t, "Nasjonalmuseet", p.ID())
	assert.Equal(t, "National Museum of Norway", p.Name())
	assert.Equal(t, provider.TypeMuseum, p.Type())
	assert.False(t, p.SupportsUserQueries())
	assert.NotEmpty(t, p.GetProviderIcon())
	_, err := p.ParseURL(WebBaseURL)
	assert.Error(t, err)

	useLanguage(t, "zh")
	assert.Equal(t, "挪威国家博物馆", p.Name())
	useLanguage(t, "zh-Hant")
	assert.Equal(t, "挪威國家博物館", p.Name())
}

func TestRegistered(t *testing.T) {
	assert.Contains(t, wallpaper.GetRegisteredProviders(), ProviderName)
}

func TestFetchImagesPaginatesTheEmbeddedCollection(t *testing.T) {
	p := NewProvider(nil, nil)
	entry := curation.GetManager().GetEntry(ProviderName, CollectionHighlights)
	require.NotNil(t, entry)
	require.Greater(t, len(entry.Items), 2*pageSize)

	page1, err := p.FetchImages(context.Background(), entry.Key, 1)
	require.NoError(t, err)
	require.Len(t, page1, pageSize)
	assert.Equal(t, entry.Items[0].ImageURL, page1[0].Path)

	last, err := p.FetchImages(context.Background(), entry.Key, 3)
	require.NoError(t, err)
	assert.Len(t, last, len(entry.Items)-2*pageSize)

	fallback, err := p.FetchImages(context.Background(), "no-such-collection", 1)
	require.NoError(t, err)
	assert.NotEmpty(t, fallback, "an unknown key falls back to the highlights")
}

// Titles follow the interface language: Chinese in Chinese, English elsewhere.
func TestTitleFollowsTheLanguage(t *testing.T) {
	p := NewProvider(nil, nil)
	scream := provider.Image{ID: ProviderName + "_NG.M.00939"}
	for lang, want := range map[string]string{"en": "The Scream", "de": "The Scream", "zh": "呐喊", "zh-Hant": "吶喊"} {
		useLanguage(t, lang)
		title, ok := p.LocalizedTitle(scream)
		require.True(t, ok, lang)
		assert.Equal(t, want, title, lang)
	}
}

var (
	imageURL = regexp.MustCompile(`^` + regexp.QuoteMeta(ImageHost) + `[A-Za-z0-9._%-]+\.tif/full/!3840,3840/0/default\.jpg$`)
	credit   = regexp.MustCompile(`^Foto: [^/]+ / Nasjonalmuseet · CC BY 4\.0$`)
)

// TestCollectionData checks the curated file: the series, the IIIF address form, the credit
// CC BY asks for (F2) and what every work needs.
func TestCollectionData(t *testing.T) {
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	assert.Equal(t, 8, len(col.Entries))
	assert.Equal(t, CollectionHighlights, col.Entries[0].Key, "the highlights come first")

	seen := map[string]string{}
	for _, e := range col.Entries {
		assert.Equal(t, "curated", e.Type, e.Key)
		assert.GreaterOrEqual(t, len(e.Items), 15, e.Key)
		assert.LessOrEqual(t, len(e.Items), 30, e.Key)
		for _, lang := range []string{"zh-CN", "zh-TW", "ja"} {
			assert.NotEmpty(t, e.NameTranslations[lang], "%s has no %s name", e.Key, lang)
		}
		for _, it := range e.Items {
			if other, dup := seen[it.ID]; dup {
				t.Errorf("%s is in both %s and %s", it.ID, other, e.Key)
			}
			seen[it.ID] = e.Key

			assert.Regexp(t, `^[A-Z][A-Za-z0-9.-]+$`, it.ID, "IDs become file names, so they stay ASCII")
			assert.Regexp(t, imageURL, it.ImageURL, it.ID)
			assert.Equal(t, ObjectURL+it.ID, it.ViewURL, it.ID)
			assert.Regexp(t, credit, it.Credit, "%s carries the photographer and the museum", it.ID)
			assert.NotEmpty(t, it.Title, it.ID)
			assert.NotEmpty(t, it.Artist, it.ID)
			assert.NotEmpty(t, it.Year, it.ID)
			require.Positive(t, it.Width, it.ID)
			require.Positive(t, it.Height, it.ID)
			assert.LessOrEqual(t, max(it.Width, it.Height), 3840, "%s: the server scales to fit 3840", it.ID)
			assert.GreaterOrEqual(t, max(it.Width, it.Height), 2500, "%s is too small for a wallpaper", it.ID)

			aspect := float64(it.Width) / float64(it.Height)
			assert.GreaterOrEqual(t, aspect, 0.4, "%s is too narrow", it.ID)
			assert.LessOrEqual(t, aspect, 3.0, "%s is too wide", it.ID)

			for _, lang := range []string{"zh-CN", "zh-TW"} {
				assert.NotEmpty(t, it.TitleTranslations[lang], "%s (%s) has no %s title", it.ID, it.Title, lang)
			}
		}
	}
	// Puberty, Kittelsen's beheading and Courbet's Man Mad with Fear were taken out in the visual review.
	for _, id := range []string{"NG.M.00807", "NG.M.00555", "NG.M.02169"} {
		assert.NotContains(t, seen, id, "%s was taken out in the review", id)
	}
}

// Every series has its built-in preview page (cmd/gallerygen -provider Nasjonalmuseet), and the
// pages carry the credit under each work and the licence line at the end (F2).
func TestEmbeddedPreviewPages(t *testing.T) {
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	dir := strings.ToLower(ProviderName)
	licence, _ := NewProvider(nil, nil).PreviewLicence()
	for _, e := range col.Entries {
		page, err := fs.ReadFile(galleries.EmbeddedGalleries, dir+"/"+e.Key+".html")
		if !assert.NoError(t, err, e.Key) {
			continue
		}
		doc := string(page)
		works := strings.Count(doc, `class="artwork-container"`)
		assert.Equal(t, min(12, len(e.Items)), works, e.Key)
		credited := 0
		for _, it := range e.Items {
			if strings.Contains(doc, `<div class="credit">`+html.EscapeString(it.Credit)+`</div>`) {
				credited++
			}
		}
		assert.Equal(t, works, strings.Count(doc, `<div class="credit">`), "%s: one credit per work", e.Key)
		assert.Positive(t, credited, e.Key)
		assert.Contains(t, doc, `data-i18n="`+licence+`"`, e.Key)
		assert.NotContains(t, doc, "Artwork sourced from public domain collections.</div>", e.Key)
	}
	pages, err := fs.ReadDir(galleries.EmbeddedGalleries, dir)
	require.NoError(t, err)
	assert.Len(t, pages, len(col.Entries), "no page for a series that is gone")
}

func TestThumbnailsCarryTheCredit(t *testing.T) {
	p := NewProvider(nil, nil)
	item := curation.GetManager().GetEntry(ProviderName, CollectionHighlights).Items[0]
	raw, err := json.Marshal(item)
	require.NoError(t, err)
	thumbs, err := p.FetchThumbnails(context.Background(), []string{string(raw)})
	require.NoError(t, err)
	require.Len(t, thumbs, 1)
	assert.True(t, strings.HasSuffix(thumbs[0].URL, "/full/!1000,1000/0/default.jpg"), thumbs[0].URL)
	assert.Equal(t, item.Credit, thumbs[0].Credit)
	assert.Equal(t, item.Title, thumbs[0].Title)
	assert.Equal(t, item.TitleTranslations["zh-CN"], thumbs[0].TitleTranslations["zh"], "the page switches to Chinese titles")
}

func TestLicenceTexts(t *testing.T) {
	for lang, want := range map[string]string{"en": "Photos CC BY 4.0, Nasjonalmuseet", "zh": "照片 CC BY 4.0，挪威国家博物馆"} {
		useLanguage(t, lang)
		assert.Equal(t, want, i18n.T("Photos CC BY 4.0, Nasjonalmuseet"), lang)
	}
	text, url := NewProvider(nil, nil).PreviewLicence()
	assert.Equal(t, "Images: Nasjonalmuseet, CC BY 4.0. Thumbnails resized.", text, "English: it is also the page's translation key")
	assert.Equal(t, LicenseURL, url)
}

// The original is downloaded through the provider's client, here answered from a recorded file
// (testdata/), so the test stays off the network.
func TestDownloadThroughTheClient(t *testing.T) {
	item := curation.GetManager().GetEntry(ProviderName, CollectionHighlights).Items[0]
	key := strings.TrimPrefix(item.ImageURL, "https://")
	client := nettest.Replay(t, map[string]string{key: "testdata/small.jpg"})
	resp, err := client.Get(item.ImageURL)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestLiveImagesExist asks the museum's image server for the start of every image in the
// collection file. It needs the real network (PAINTPANE_NETWORK_TESTS=1).
func TestLiveImagesExist(t *testing.T) {
	nettest.RequireNetwork(t)
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	client := &http.Client{Timeout: 90 * time.Second}
	for _, e := range col.Entries {
		for _, it := range e.Items {
			req, err := http.NewRequest(http.MethodGet, thumbnailURL(it), nil)
			require.NoError(t, err)
			req.Header.Set("User-Agent", "Paintpane")
			resp, err := client.Do(req)
			if assert.NoError(t, err, it.ID) {
				resp.Body.Close()
				assert.Equal(t, http.StatusOK, resp.StatusCode, "%s %s", it.ID, it.ImageURL)
			}
			time.Sleep(time.Second)
		}
	}
}
