package smithsonian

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
	_ provider.ImageProvider        = (*Provider)(nil)
	_ provider.ThumbnailProvider    = (*Provider)(nil)
	_ provider.HeaderProvider       = (*Provider)(nil)
	_ provider.PacedProvider        = (*Provider)(nil)
	_ provider.TitleLocalizer       = (*Provider)(nil)
	_ provider.ArtistLocalizer      = (*Provider)(nil)
	_ provider.CustomClientProvider = (*Provider)(nil)
)

func useLanguage(t *testing.T, lang string) {
	t.Helper()
	i18n.SetLanguage(lang)
	t.Cleanup(func() { i18n.SetLanguage("") })
}

func TestIdentity(t *testing.T) {
	useLanguage(t, "en")
	p := NewProvider(nil, nil)
	assert.Equal(t, "SmithsonianAsianArt", p.ID())
	assert.Equal(t, "Smithsonian National Museum of Asian Art", p.Name())
	assert.Equal(t, provider.TypeMuseum, p.Type())
	assert.False(t, p.SupportsUserQueries())
	assert.NotEmpty(t, p.GetProviderIcon())
	_, err := p.ParseURL(WebBaseURL)
	assert.Error(t, err)
	assert.GreaterOrEqual(t, p.GetClient().Timeout, 2*time.Minute, "files up to 20 MB need more than the usual minute")

	useLanguage(t, "zh")
	assert.Equal(t, "史密森学会国立亚洲艺术博物馆", p.Name())
	useLanguage(t, "zh-Hant")
	assert.Equal(t, "史密森學會國立亞洲藝術博物館", p.Name())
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

// The tray shows titles and painters in Chinese characters in the Chinese interfaces, the
// museum's English elsewhere, and follows a change of language for an image already listed.
func TestTitleAndArtistFollowTheLanguage(t *testing.T) {
	p := NewProvider(nil, nil)
	img := provider.Image{ID: ProviderName + "_F1907.139"} // The Rock Bridge at Mount Tiantai, as the store keeps it
	for lang, want := range map[string][2]string{
		"en":      {"The Rock Bridge at Mount Tiantai", "Zhou Jichang"},
		"de":      {"The Rock Bridge at Mount Tiantai", "Zhou Jichang"},
		"zh":      {"天台石桥图", "周季常"},
		"zh-Hant": {"天台石橋圖", "周季常"},
	} {
		useLanguage(t, lang)
		title, ok := p.LocalizedTitle(img)
		require.True(t, ok, lang)
		assert.Equal(t, want[0], title, lang)
		artist, ok := p.LocalizedArtist(img)
		require.True(t, ok, lang)
		assert.Equal(t, want[1], artist, lang)
	}

	// Japanese works carry the Japanese name and, where the museum gives it, the Japanese title.
	useLanguage(t, "ja")
	hokusai := provider.Image{ID: ProviderName + "_F1904.204-205"}
	title, _ := p.LocalizedTitle(hokusai)
	artist, _ := p.LocalizedArtist(hokusai)
	assert.Equal(t, "六玉川", title)
	assert.Equal(t, "葛飾北斎", artist)

	// An attribution keeps its qualifier in every language.
	useLanguage(t, "zh")
	artist, _ = p.LocalizedArtist(provider.Image{ID: ProviderName + "_F1915.13"})
	assert.Equal(t, "旧传宋徽宗", artist)
	useLanguage(t, "en")
	artist, _ = p.LocalizedArtist(provider.Image{ID: ProviderName + "_F1915.13"})
	assert.Equal(t, "Formerly attributed to Emperor Huizong", artist)
}

var imageURL = regexp.MustCompile(`^` + regexp.QuoteMeta(ImageHost) + `FS-[A-Za-z0-9._-]+\.jpg$`)

// TestCollectionData checks the curated file: the series, the rules for East Asian formats
// (docs/sources-expansion.md §8.5) and what every work needs.
func TestCollectionData(t *testing.T) {
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	assert.Equal(t, 6, len(col.Entries))
	assert.Equal(t, CollectionHighlights, col.Entries[0].Key, "the highlights come first")

	seen := map[string]string{}
	for _, e := range col.Entries {
		assert.Equal(t, "curated", e.Type, e.Key)
		assert.GreaterOrEqual(t, len(e.Items), 20, e.Key)
		assert.LessOrEqual(t, len(e.Items), 30, e.Key)
		assert.NotContains(t, strings.ToLower(e.Name), "nude", "no nude paintings were found at the Freer")
		for _, lang := range []string{"zh-CN", "zh-TW"} {
			assert.NotEmpty(t, e.NameTranslations[lang], "%s has no %s name", e.Key, lang)
		}
		for _, it := range e.Items {
			if other, dup := seen[it.ID]; dup {
				t.Errorf("%s is in both %s and %s", it.ID, other, e.Key)
			}
			seen[it.ID] = e.Key

			assert.Regexp(t, imageURL, it.ImageURL, it.ID)
			assert.Equal(t, ObjectURL+it.ID+"/", it.ViewURL, it.ID)
			assert.NotEmpty(t, it.Title, it.ID)
			assert.NotEmpty(t, it.Artist, it.ID)
			assert.NotEmpty(t, it.Year, it.ID)
			require.Positive(t, it.Width, it.ID)
			require.Positive(t, it.Height, it.ID)
			assert.LessOrEqual(t, int64(it.Width)*int64(it.Height), int64(wallpaper.MaxMasterPixels), it.ID)

			// Hanging scrolls no narrower than 1:3 (1:2.5 in the highlights); no whole handscrolls.
			aspect := float64(it.Width) / float64(it.Height)
			minAspect := 0.33
			if e.Key == CollectionHighlights {
				minAspect = 0.4
			}
			assert.GreaterOrEqual(t, aspect, minAspect, "%s is too narrow", it.ID)
			assert.LessOrEqual(t, aspect, 3.0, "%s is too wide", it.ID)
			assert.GreaterOrEqual(t, max(it.Width, it.Height), 2500, "%s is too small for a wallpaper", it.ID)

			for _, lang := range []string{"zh-CN", "zh-TW"} {
				assert.NotEmpty(t, it.TitleTranslations[lang], "%s (%s) has no %s title", it.ID, it.Title, lang)
			}
			// Qualifiers in the English credit must not be lost in Chinese.
			if strings.HasPrefix(it.Artist, "Formerly attributed") {
				assert.True(t, strings.HasPrefix(it.ArtistTranslations["zh-CN"], "旧传"), "%s: %s", it.ID, it.ArtistTranslations["zh-CN"])
			}
			if strings.HasPrefix(it.Artist, "Traditionally attributed") || strings.HasPrefix(it.Artist, "Attributed") {
				assert.True(t, strings.HasPrefix(it.ArtistTranslations["zh-CN"], "传"), "%s: %s", it.ID, it.ArtistTranslations["zh-CN"])
			}
		}
	}
}

// Every series has its built-in preview page (cmd/gallerygen -provider SmithsonianAsianArt).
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

func TestThumbnailsCarryTheTranslations(t *testing.T) {
	useLanguage(t, "zh")
	p := NewProvider(nil, nil)
	item := curation.GetManager().GetEntry(ProviderName, CollectionHighlights).Items[0]
	raw, err := json.Marshal(item)
	require.NoError(t, err)
	thumbs, err := p.FetchThumbnails(context.Background(), []string{string(raw)})
	require.NoError(t, err)
	require.Len(t, thumbs, 1)
	assert.Equal(t, item.ImageURL, thumbs[0].URL)
	assert.Equal(t, item.Title, thumbs[0].Title, "the page shows English by default")
	assert.Equal(t, item.TitleTranslations["zh-CN"], thumbs[0].TitleTranslations["zh"])
}

// The provider's client downloads an image as the app does, answered here from a recorded file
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

// TestLiveImagesExist asks S3 for every image in the collection file and checks its size. It needs
// the real network (PAINTPANE_NETWORK_TESTS=1).
func TestLiveImagesExist(t *testing.T) {
	nettest.RequireNetwork(t)
	col := curation.GetManager().GetCollection(ProviderName)
	require.NotNil(t, col)
	client := &http.Client{Timeout: 30 * time.Second}
	for _, e := range col.Entries {
		for _, it := range e.Items {
			resp, err := client.Head(it.ImageURL)
			if assert.NoError(t, err, it.ID) {
				resp.Body.Close()
				assert.Equal(t, http.StatusOK, resp.StatusCode, "%s %s", it.ID, it.ImageURL)
				assert.LessOrEqual(t, resp.ContentLength, int64(maxFileBytes), it.ID)
			}
			time.Sleep(250 * time.Millisecond)
		}
	}
}
