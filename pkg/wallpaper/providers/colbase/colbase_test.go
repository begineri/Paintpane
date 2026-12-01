package colbase

import (
	"context"
	"encoding/json"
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
	_ provider.ArtistLocalizer        = (*Provider)(nil)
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
	assert.Equal(t, "ColBase", p.ID())
	assert.Equal(t, "National Museums of Japan", p.Name())
	assert.Equal(t, provider.TypeMuseum, p.Type())
	assert.False(t, p.SupportsUserQueries())
	assert.NotEmpty(t, p.GetProviderIcon())
	_, err := p.ParseURL(WebBaseURL)
	assert.Error(t, err)
	assert.GreaterOrEqual(t, p.GetClient().Timeout, 2*time.Minute, "ColBase is slow to answer")

	useLanguage(t, "zh")
	assert.Equal(t, "日本国立博物馆", p.Name())
	useLanguage(t, "zh-Hant")
	assert.Equal(t, "日本國立博物館", p.Name())
}

func TestRegistered(t *testing.T) {
	assert.Contains(t, wallpaper.GetRegisteredProviders(), ProviderName)
}

func TestFetchImagesPaginatesTheEmbeddedCollection(t *testing.T) {
	useLanguage(t, "en")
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

// Titles and painters follow the interface language: ColBase's Japanese title in Japanese,
// Chinese characters in Chinese, English elsewhere; an attribution keeps its qualifier.
func TestTitleAndArtistFollowTheLanguage(t *testing.T) {
	p := NewProvider(nil, nil)
	pines := provider.Image{ID: ProviderName + "_cobas-47470"} // Pine Forest, as the store keeps it
	for lang, want := range map[string][2]string{
		"en":      {"Pine Forest", "Hasegawa Tōhaku"},
		"de":      {"Pine Forest", "Hasegawa Tōhaku"},
		"zh":      {"松林图屏风", "长谷川等伯"},
		"zh-Hant": {"松林圖屏風", "長谷川等伯"},
		"ja":      {"松林図屏風", "長谷川等伯"},
	} {
		useLanguage(t, lang)
		title, ok := p.LocalizedTitle(pines)
		require.True(t, ok, lang)
		assert.Equal(t, want[0], title, lang)
		artist, ok := p.LocalizedArtist(pines)
		require.True(t, ok, lang)
		assert.Equal(t, want[1], artist, lang)
	}

	var attributed *curation.PreResolvedItem
	for _, e := range curation.GetManager().GetCollection(ProviderName).Entries {
		for i := range e.Items {
			if strings.HasPrefix(e.Items[i].Artist, "Attributed to") {
				attributed = &e.Items[i]
			}
		}
	}
	require.NotNil(t, attributed)
	img := provider.Image{ID: ProviderName + "_" + attributed.ID}
	useLanguage(t, "zh")
	artist, _ := p.LocalizedArtist(img)
	assert.True(t, strings.HasPrefix(artist, "传"), artist)
	useLanguage(t, "ja")
	artist, _ = p.LocalizedArtist(img)
	assert.True(t, strings.HasPrefix(artist, "伝"), artist)
}

var imageURL = regexp.MustCompile(`^` + regexp.QuoteMeta(ImageHost) + `(tnm|kyohaku|narahaku|kyuhaku)/[^/]+/image/[^/]+\.jpg$`)

// TestCollectionData checks the curated file: the series, the format rules
// (docs/sources-expansion.md §8.5), the credit ColBase's terms require (F2) and what every work
// needs.
func TestCollectionData(t *testing.T) {
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	assert.Equal(t, 7, len(col.Entries))
	assert.Equal(t, CollectionHighlights, col.Entries[0].Key, "the highlights come first")

	seen := map[string]string{}
	for _, e := range col.Entries {
		assert.Equal(t, "curated", e.Type, e.Key)
		// Without a key only the representative image can be used, so some series are short.
		assert.GreaterOrEqual(t, len(e.Items), 12, e.Key)
		assert.LessOrEqual(t, len(e.Items), 30, e.Key)
		assert.NotContains(t, strings.ToLower(e.Name), "nude", "no nude works were picked")
		for _, lang := range []string{"zh-CN", "zh-TW", "ja"} {
			assert.NotEmpty(t, e.NameTranslations[lang], "%s has no %s name", e.Key, lang)
		}
		for _, it := range e.Items {
			if other, dup := seen[it.ID]; dup {
				t.Errorf("%s is in both %s and %s", it.ID, other, e.Key)
			}
			seen[it.ID] = e.Key

			assert.Regexp(t, `^cobas-\d+$`, it.ID, "IDs become file names, so they stay ASCII")
			assert.Regexp(t, imageURL, it.ImageURL, it.ID)
			assert.NotContains(t, it.ImageURL, "/slideshow_", "%s: the original, not a small copy", it.ID)
			assert.True(t, strings.HasPrefix(it.ViewURL, ObjectURL), it.ID)
			assert.Equal(t, Credit, it.Credit, "%s carries ColBase's credit", it.ID)
			assert.NotEmpty(t, it.Title, it.ID)
			assert.NotEmpty(t, it.Artist, it.ID)
			assert.NotEmpty(t, it.Year, it.ID)
			require.Positive(t, it.Width, it.ID)
			require.Positive(t, it.Height, it.ID)
			assert.LessOrEqual(t, int64(it.Width)*int64(it.Height), int64(wallpaper.MaxMasterPixels), it.ID)

			aspect := float64(it.Width) / float64(it.Height)
			minAspect := 0.33
			if e.Key == CollectionHighlights {
				minAspect = 0.4
			}
			assert.GreaterOrEqual(t, aspect, minAspect, "%s is too narrow", it.ID)
			assert.LessOrEqual(t, aspect, 3.0, "%s is too wide", it.ID)
			assert.GreaterOrEqual(t, max(it.Width, it.Height), 2500, "%s is too small for a wallpaper", it.ID)

			for _, lang := range []string{"zh-CN", "zh-TW", "ja"} {
				assert.NotEmpty(t, it.TitleTranslations[lang], "%s (%s) has no %s title", it.ID, it.Title, lang)
				assert.NotEmpty(t, it.ArtistTranslations[lang], "%s has no %s artist", it.ID, lang)
			}
		}
	}
}

// Every series has its built-in preview page (cmd/gallerygen -provider ColBase), and the pages
// carry the credit under each work and the licence line at the end (F2).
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
		html := string(page)
		works := strings.Count(html, `class="artwork-container"`)
		assert.Positive(t, works, e.Key)
		assert.Equal(t, works, strings.Count(html, `<div class="credit">`+Credit+`</div>`), "%s: every work is credited", e.Key)
		assert.Contains(t, html, `data-i18n="`+licence+`"`, e.Key)
		assert.NotContains(t, html, "Artwork sourced from public domain collections.</div>", e.Key)
	}
	pages, err := fs.ReadDir(galleries.EmbeddedGalleries, dir)
	require.NoError(t, err)
	assert.Len(t, pages, len(col.Entries), "no page for a series that is gone")
}

func TestThumbnailsCarryTheCredit(t *testing.T) {
	useLanguage(t, "zh")
	p := NewProvider(nil, nil)
	item := curation.GetManager().GetEntry(ProviderName, CollectionHighlights).Items[0]
	raw, err := json.Marshal(item)
	require.NoError(t, err)
	thumbs, err := p.FetchThumbnails(context.Background(), []string{string(raw)})
	require.NoError(t, err)
	require.Len(t, thumbs, 1)
	assert.Equal(t, item.ImageURL, thumbs[0].URL)
	assert.Equal(t, Credit, thumbs[0].Credit)
	assert.Equal(t, item.Title, thumbs[0].Title, "the page shows English by default")
	assert.Equal(t, item.TitleTranslations["ja"], thumbs[0].TitleTranslations["ja"])
}

// The licence link on the detail page names the source and the editing, as the terms ask.
func TestLicenceTexts(t *testing.T) {
	for lang, want := range map[string]string{"en": "Source: ColBase (resized)", "zh": "出处：ColBase（已缩放）", "ja": "出典：ColBase（縮小）"} {
		useLanguage(t, lang)
		assert.Equal(t, want, i18n.T("Source: ColBase (resized)"), lang)
	}
	text, url := NewProvider(nil, nil).PreviewLicence()
	assert.Equal(t, "Source: ColBase (National Institutes for Cultural Heritage). Thumbnails resized.", text, "English: it is also the page's translation key")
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

// TestLiveImagesExist asks ColBase for the start of every image in the collection file. It needs
// the real network (PAINTPANE_NETWORK_TESTS=1) and takes several minutes: ColBase is slow.
func TestLiveImagesExist(t *testing.T) {
	nettest.RequireNetwork(t)
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	client := &http.Client{Timeout: 90 * time.Second}
	for _, e := range col.Entries {
		for _, it := range e.Items {
			req, err := http.NewRequest(http.MethodGet, it.ImageURL, nil)
			require.NoError(t, err)
			req.Header.Set("Range", "bytes=0-1023")
			req.Header.Set("User-Agent", "Paintpane")
			resp, err := client.Do(req)
			if assert.NoError(t, err, it.ID) {
				resp.Body.Close()
				assert.Contains(t, []int{http.StatusOK, http.StatusPartialContent}, resp.StatusCode, "%s %s", it.ID, it.ImageURL)
			}
			time.Sleep(time.Second)
		}
	}
}

// A 404 that ColBase gives now and then for an image that exists is asked again; a real 404
// still ends as 404 after the retries.
func TestRetryNotFound(t *testing.T) {
	calls := 0
	flaky := roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		status := http.StatusNotFound
		if calls == 2 {
			status = http.StatusOK
		}
		return &http.Response{StatusCode: status, Body: http.NoBody}, nil
	})
	req, _ := http.NewRequest(http.MethodGet, ImageHost+"tnm/A-1/image/a.jpg", nil)
	resp, err := retryNotFound{wait: time.Millisecond, next: flaky}.RoundTrip(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 2, calls)

	calls = 0
	gone := roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})
	resp, err = retryNotFound{wait: time.Millisecond, next: gone}.RoundTrip(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Equal(t, 1+notFoundRetries, calls)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
