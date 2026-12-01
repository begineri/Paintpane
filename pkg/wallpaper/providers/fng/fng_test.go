package fng

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"regexp"
	"strconv"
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
	_ provider.ImageProvider     = (*Provider)(nil)
	_ provider.ThumbnailProvider = (*Provider)(nil)
	_ provider.HeaderProvider    = (*Provider)(nil)
	_ provider.PacedProvider     = (*Provider)(nil)
	_ provider.TitleLocalizer    = (*Provider)(nil)
)

func useLanguage(t *testing.T, lang string) {
	t.Helper()
	i18n.SetLanguage(lang)
	t.Cleanup(func() { i18n.SetLanguage("") })
}

func TestIdentity(t *testing.T) {
	useLanguage(t, "en")
	p := NewProvider(nil, nil)
	assert.Equal(t, "FinnishNationalGallery", p.ID())
	assert.Equal(t, "Finnish National Gallery", p.Name())
	assert.Equal(t, provider.TypeMuseum, p.Type())
	assert.False(t, p.SupportsUserQueries())
	assert.NotEmpty(t, p.GetProviderIcon())
	_, err := p.ParseURL(WebBaseURL)
	assert.Error(t, err)
	assert.GreaterOrEqual(t, p.GetProcessPacing(), 5*time.Second, "robots.txt asks for 5 seconds")

	useLanguage(t, "zh")
	assert.Equal(t, "芬兰国家美术馆", p.Name())
	useLanguage(t, "zh-Hant")
	assert.Equal(t, "芬蘭國家美術館", p.Name())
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
	assert.Equal(t, ProviderName, page1[0].Provider)
	assert.Equal(t, entry.Items[0].ImageURL, page1[0].Path)

	last, err := p.FetchImages(context.Background(), entry.Key, 3)
	require.NoError(t, err)
	assert.Len(t, last, len(entry.Items)-2*pageSize)

	end, err := p.FetchImages(context.Background(), entry.Key, 4)
	require.NoError(t, err)
	assert.Empty(t, end)

	fallback, err := p.FetchImages(context.Background(), "no-such-collection", 1)
	require.NoError(t, err)
	assert.NotEmpty(t, fallback, "an unknown key falls back to the highlights")
}

// The tray shows the Chinese title in the Chinese interfaces and the English one elsewhere, and
// follows a change of language for an image already in the library.
func TestLocalizedTitle(t *testing.T) {
	p := NewProvider(nil, nil)
	img := provider.Image{ID: ProviderName + "_392208"} // Imatra in Winter, as the store keeps it
	for lang, want := range map[string]string{
		"en": "Imatra in Winter", "de": "Imatra in Winter", "ja": "Imatra in Winter",
		"zh": "冬日的伊马特拉", "zh-Hant": "冬日的伊馬特拉",
	} {
		useLanguage(t, lang)
		title, ok := p.LocalizedTitle(img)
		require.True(t, ok, lang)
		assert.Equal(t, want, title, lang)
	}
	_, ok := p.LocalizedTitle(provider.Image{ID: ProviderName + "_1"})
	assert.False(t, ok)
}

func TestThumbnailsUseTheSmallFile(t *testing.T) {
	useLanguage(t, "zh")
	p := NewProvider(nil, nil)
	item := curation.GetManager().GetEntry(ProviderName, CollectionHighlights).Items[0]
	raw, err := json.Marshal(item)
	require.NoError(t, err)
	thumbs, err := p.FetchThumbnails(context.Background(), []string{string(raw)})
	require.NoError(t, err)
	require.Len(t, thumbs, 1)
	assert.Contains(t, thumbs[0].URL, "/1000/")
	assert.Equal(t, item.Title, thumbs[0].Title, "the page shows English by default")
	assert.Equal(t, item.TitleTranslations["zh-CN"], thumbs[0].TitleTranslations["zh"])

	assert.Equal(t, ImageHost+"1000/7.jpg", thumbnailURL(curation.PreResolvedItem{ImageURL: ImageHost + "2000/7.jpg"}))
}

var imageURL = regexp.MustCompile(`^` + regexp.QuoteMeta(ImageHost) + `(1000|2000|4000)/\d+\.jpg$`)

// TestCollectionData checks the curated file: the series the user sees, and that every work has
// what the provider needs, including the titles the app requires.
func TestCollectionData(t *testing.T) {
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	assert.Equal(t, 7, len(col.Entries))
	assert.Equal(t, CollectionHighlights, col.Entries[0].Key, "the highlights come first")

	var nudes int
	seen := map[string]string{}
	for _, e := range col.Entries {
		assert.Equal(t, "curated", e.Type, e.Key)
		assert.GreaterOrEqual(t, len(e.Items), 20, e.Key)
		assert.LessOrEqual(t, len(e.Items), 30, e.Key)
		for _, lang := range []string{"zh-CN", "zh-TW"} {
			assert.NotEmpty(t, e.NameTranslations[lang], "%s has no %s name", e.Key, lang)
		}
		if strings.Contains(strings.ToLower(e.Name), "nude") {
			nudes++
		}
		for _, it := range e.Items {
			if other, dup := seen[it.ID]; dup {
				t.Errorf("%s is in both %s and %s", it.ID, other, e.Key)
			}
			seen[it.ID] = e.Key

			assert.Regexp(t, imageURL, it.ImageURL, it.ID)
			assert.Equal(t, ObjectURL+it.ID, it.ViewURL, it.ID)
			assert.NotEmpty(t, it.Title, it.ID)
			assert.NotEmpty(t, it.Artist, it.ID)
			assert.Positive(t, it.Height, it.ID)
			// The file width is the one named in its address (the server scales to that width).
			assert.True(t, strings.Contains(it.ImageURL, "/"+strconv.Itoa(it.Width)+"/"), "%s: width %d", it.ID, it.Width)
			assert.LessOrEqual(t, int64(it.Width)*int64(it.Height), int64(wallpaper.MaxMasterPixels), it.ID)
			for _, lang := range []string{"zh-CN", "zh-TW"} {
				assert.NotEmpty(t, it.TitleTranslations[lang], "%s (%s) has no %s title", it.ID, it.Title, lang)
			}
		}
	}
	assert.Equal(t, 1, nudes, "one nudes series, so the nudes filter can hide it")
}

// Every series has its built-in preview page (cmd/gallerygen -provider FinnishNationalGallery).
func TestEmbeddedPreviewPages(t *testing.T) {
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	dir := strings.ToLower(ProviderName)
	for _, e := range col.Entries {
		page, err := fs.ReadFile(galleries.EmbeddedGalleries, dir+"/"+e.Key+".html")
		if assert.NoError(t, err, e.Key) {
			assert.Contains(t, string(page), "artwork-container", e.Key)
		}
	}
	pages, err := fs.ReadDir(galleries.EmbeddedGalleries, dir)
	require.NoError(t, err)
	assert.Len(t, pages, len(col.Entries), "no page for a series that is gone")
}

// TestLiveImagesExist asks the gallery's server for every image in the collection file. It needs
// the real network (PAINTPANE_NETWORK_TESTS=1) and takes about 15 minutes, because robots.txt asks
// for 5 seconds between requests.
func TestLiveImagesExist(t *testing.T) {
	nettest.RequireNetwork(t)
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	client := &http.Client{Timeout: 30 * time.Second}
	for _, e := range col.Entries {
		for _, it := range e.Items {
			req, err := http.NewRequest(http.MethodHead, it.ImageURL, nil)
			require.NoError(t, err)
			req.Header.Set("User-Agent", "Paintpane")
			resp, err := client.Do(req)
			if assert.NoError(t, err, it.ID) {
				resp.Body.Close()
				assert.Equal(t, http.StatusOK, resp.StatusCode, "%s %s", it.ID, it.ImageURL)
			}
			time.Sleep(5 * time.Second)
		}
	}
}
