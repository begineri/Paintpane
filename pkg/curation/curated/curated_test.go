package curated

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dixieflatline76/Spice/v2/pkg/curation"
	"github.com/dixieflatline76/Spice/v2/pkg/i18n"
	"github.com/dixieflatline76/Spice/v2/pkg/provider"
)

var work = curation.PreResolvedItem{
	ID:       "392208",
	Title:    "Imatra in Winter",
	Artist:   "Akseli Gallen-Kallela",
	Year:     "1893",
	ImageURL: "https://example.org/4000/1829806.jpg",
	ViewURL:  "https://example.org/object/392208",
	Width:    4000,
	Height:   3150,
	TitleTranslations: map[string]string{
		"fi": "Imatra talvella", "zh-CN": "冬日的伊马特拉", "zh-TW": "冬日的伊馬特拉",
	},
}

var eastAsian = curation.PreResolvedItem{
	ID:     "F1916.591",
	Title:  "Swimming Geese",
	Artist: "Lin Liang",
	TitleTranslations: map[string]string{
		"zh-CN": "游鹅图", "zh-TW": "游鵝圖", "ja": "游鵝図",
	},
	ArtistTranslations: map[string]string{"zh-CN": "林良", "zh-TW": "林良", "ja": "林良"},
	ImageURL:           "https://example.org/FS-7997_13.jpg",
}

func useLanguage(t *testing.T, lang string) {
	t.Helper()
	i18n.SetLanguage(lang)
	t.Cleanup(func() { i18n.SetLanguage("") })
}

// The Chinese interfaces show the Chinese title, a language the file has a title for shows that
// one, and every other language the English one.
func TestTitleAndArtistIn(t *testing.T) {
	tests := []struct{ lang, title, artist string }{
		{"en", "Swimming Geese", "Lin Liang"},
		{"zh", "游鹅图", "林良"},
		{"zh-Hant", "游鵝圖", "林良"},
		{"ja", "游鵝図", "林良"},
		{"de", "Swimming Geese", "Lin Liang"},
		{"fr", "Swimming Geese", "Lin Liang"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.title, TitleIn(eastAsian, tt.lang), tt.lang)
		assert.Equal(t, tt.artist, ArtistIn(eastAsian, tt.lang), tt.lang)
	}
	assert.Equal(t, "Imatra in Winter", TitleIn(work, "ja"), "no Japanese title: English")
	assert.Equal(t, "Akseli Gallen-Kallela", ArtistIn(work, "zh"), "no translation: the name as written")

	// The app's own codes work as keys too, and an explicit English title wins over Title.
	item := curation.PreResolvedItem{Title: "Original", TitleTranslations: map[string]string{
		"zh": "标题", "zh-Hant": "標題", "en": "English",
	}}
	assert.Equal(t, "标题", TitleIn(item, "zh"))
	assert.Equal(t, "標題", TitleIn(item, "zh-Hant"))
	assert.Equal(t, "English", TitleIn(item, "it"))
}

func TestImageFollowsTheLanguage(t *testing.T) {
	s := Source{ProviderID: "Test", PageSize: 10}
	useLanguage(t, "zh")
	img, ok := s.Image(eastAsian)
	require.True(t, ok)
	assert.Equal(t, "游鹅图", img.Title)
	assert.Equal(t, "林良", img.Artist)
	assert.Equal(t, "林良 - 游鹅图", img.Attribution)
	assert.Equal(t, "Test", img.Provider)

	useLanguage(t, "en")
	img, ok = s.Image(work)
	require.True(t, ok)
	assert.Equal(t, "Imatra in Winter", img.Title)
	assert.Equal(t, work.ImageURL, img.Path)
	assert.Equal(t, work.ViewURL, img.ViewURL)
	assert.Equal(t, 4000, img.Width)
	assert.Equal(t, 3150, img.Height)

	_, ok = s.Image(curation.PreResolvedItem{ID: "1"})
	assert.False(t, ok, "an item without an image address is skipped")
}

// The preview page shows the English title and carries only the titles that differ.
func TestThumbnails(t *testing.T) {
	useLanguage(t, "zh") // the language the page is made in must not matter
	s := Source{ProviderID: "Test"}
	a, _ := json.Marshal(eastAsian)
	b, _ := json.Marshal(work)
	thumbs := s.Thumbnails([]string{string(a), "not json", `{"id":"2"}`, string(b)},
		func(it curation.PreResolvedItem) string { return it.ImageURL + "?small" })
	require.Len(t, thumbs, 2)
	assert.Equal(t, "Swimming Geese", thumbs[0].Title)
	assert.Equal(t, "Lin Liang", thumbs[0].Artist)
	assert.Equal(t, eastAsian.ImageURL+"?small", thumbs[0].URL)
	assert.Equal(t, map[string]string{"zh": "游鹅图", "zh-Hant": "游鵝圖", "ja": "游鵝図"}, thumbs[0].TitleTranslations)
	assert.Equal(t, map[string]string{"zh": "冬日的伊马特拉", "zh-Hant": "冬日的伊馬特拉"}, thumbs[1].TitleTranslations,
		"no Japanese title: Japanese shows the English one, so it is not repeated")
}

func TestItemAcceptsTheStoredID(t *testing.T) {
	s := Source{ProviderID: "NoSuchProvider"}
	_, ok := s.Item(provider.Image{ID: "NoSuchProvider_1"})
	assert.False(t, ok, "a provider without a collection file knows no works")
	_, ok = s.LocalizedTitle(provider.Image{ID: ""})
	assert.False(t, ok)
}
