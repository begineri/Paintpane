// Package curated serves museums whose works are all pre-resolved in their collection file
// (docs/collections/<name>.json): every item carries its title, artist, year, image address and
// pixel size, so nothing is looked up at run time. It is shared by the providers added in v1.4
// (Finnish National Gallery, Smithsonian National Museum of Asian Art). Paris Musées predates it
// and keeps its own copy, because its main title is the French one.
//
// In these files Title is the English title. TitleTranslations holds the others, keyed like the
// collection names ("zh-CN", "zh-TW", "ja", ...) or by the app's own codes ("zh", "zh-Hant").
package curated

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dixieflatline76/Spice/v2/pkg/curation"
	"github.com/dixieflatline76/Spice/v2/pkg/i18n"
	"github.com/dixieflatline76/Spice/v2/pkg/provider"
	"github.com/dixieflatline76/Spice/v2/util/log"
)

// Source is one museum's collection file.
type Source struct {
	// ProviderID is the provider's ID, which is also the key of its collection file.
	ProviderID string
	// Highlights is the collection used when a saved collection key is unknown.
	Highlights string
	// PageSize is how many works one FetchImages call returns.
	PageSize int
}

// languageKeys are the translation keys tried for an interface language, before English.
func languageKeys(lang string) []string {
	switch lang {
	case "zh":
		return []string{"zh", "zh-CN"}
	case "zh-Hant":
		return []string{"zh-Hant", "zh-TW"}
	case "en", "":
		return nil
	default:
		return []string{lang}
	}
}

// pick returns the first non-empty translation under keys, then the English one, then fallback.
func pick(translations map[string]string, keys []string, fallback string) string {
	for _, k := range append(keys, "en") {
		if v := strings.TrimSpace(translations[k]); v != "" {
			return v
		}
	}
	return strings.TrimSpace(fallback)
}

// TitleIn is the title shown in an interface language: its own translation when the file has
// one, otherwise the English title.
func TitleIn(item curation.PreResolvedItem, lang string) string {
	return pick(item.TitleTranslations, languageKeys(lang), item.Title)
}

// ArtistIn is the artist shown in an interface language: East Asian painters are written in
// Chinese characters in the Chinese interfaces and romanized elsewhere.
func ArtistIn(item curation.PreResolvedItem, lang string) string {
	return pick(item.ArtistTranslations, languageKeys(lang), item.Artist)
}

// PreviewLanguages are the interface languages whose titles can differ from the English one a
// preview page shows by default.
var PreviewLanguages = []string{"zh", "zh-Hant", "ja"}

// PreviewTitles is the title a preview page shows by default and the titles it switches to in
// PreviewLanguages, where they differ.
func PreviewTitles(item curation.PreResolvedItem) (string, map[string]string) {
	title := TitleIn(item, "en")
	var others map[string]string
	for _, lang := range PreviewLanguages {
		if t := TitleIn(item, lang); t != title {
			if others == nil {
				others = map[string]string{}
			}
			others[lang] = t
		}
	}
	return title, others
}

// entry returns the collection for key, or the highlights when key is unknown.
func (s Source) entry(key string) (*curation.CollectionEntry, error) {
	entry := curation.GetManager().GetEntry(s.ProviderID, key)
	if entry == nil {
		log.Printf("%s: unknown collection key %q, falling back to the highlights", s.ProviderID, key)
		entry = curation.GetManager().GetEntry(s.ProviderID, s.Highlights)
	}
	if entry == nil || entry.Type != "curated" {
		return nil, fmt.Errorf("no curated collection for %q", key)
	}
	return entry, nil
}

// FetchImages returns one page of a curated collection. Everything comes from the collection
// file; no request is made here.
func (s Source) FetchImages(query string, page int) ([]provider.Image, error) {
	entry, err := s.entry(query)
	if err != nil {
		return nil, err
	}
	start := (page - 1) * s.PageSize
	if page < 1 || start >= len(entry.Items) {
		return nil, nil
	}
	end := min(start+s.PageSize, len(entry.Items))

	var images []provider.Image
	for _, item := range entry.Items[start:end] {
		if img, ok := s.Image(item); ok {
			images = append(images, img)
		}
	}
	return images, nil
}

// Image turns a collection item into an image in the current interface language. An item without
// an image address is skipped.
func (s Source) Image(item curation.PreResolvedItem) (provider.Image, bool) {
	if item.ImageURL == "" {
		return provider.Image{}, false
	}
	lang := i18n.EffectiveLanguage()
	title, artist := TitleIn(item, lang), ArtistIn(item, lang)
	return provider.Image{
		ID:          item.ID,
		Path:        item.ImageURL,
		ViewURL:     item.ViewURL,
		Attribution: fmt.Sprintf("%s - %s", artist, title),
		Title:       title,
		Artist:      artist,
		Year:        item.Year,
		Provider:    s.ProviderID,
		FileType:    "image/jpeg",
		Width:       item.Width,
		Height:      item.Height,
	}, true
}

// Item finds a work by the ID of a listed image (bare, or "<ProviderID>_<id>" as the image store
// keeps it).
func (s Source) Item(img provider.Image) (curation.PreResolvedItem, bool) {
	id := strings.TrimPrefix(img.ID, s.ProviderID+"_")
	col := curation.GetManager().GetCollection(s.ProviderID)
	if col == nil || id == "" {
		return curation.PreResolvedItem{}, false
	}
	for _, e := range col.Entries {
		for _, item := range e.Items {
			if item.ID == id {
				return item, true
			}
		}
	}
	return curation.PreResolvedItem{}, false
}

// LocalizedTitle implements provider.TitleLocalizer for the provider: the title of a listed image
// in the current interface language, so the tray follows a change of language.
func (s Source) LocalizedTitle(img provider.Image) (string, bool) {
	item, ok := s.Item(img)
	if !ok {
		return "", false
	}
	return TitleIn(item, i18n.EffectiveLanguage()), true
}

// LocalizedArtist implements provider.ArtistLocalizer for the provider.
func (s Source) LocalizedArtist(img provider.Image) (string, bool) {
	item, ok := s.Item(img)
	if !ok {
		return "", false
	}
	return ArtistIn(item, i18n.EffectiveLanguage()), true
}

// Thumbnails implements provider.ThumbnailProvider from the collection file. Each id is a
// JSON-encoded curation.PreResolvedItem. thumbURL gives the address of a small copy (it may
// return the image address itself). The preview page is made once and opened in any language, so
// Title is the English title and TitleTranslations has the others.
func (s Source) Thumbnails(ids []string, thumbURL func(curation.PreResolvedItem) string) []provider.Thumbnail {
	var thumbnails []provider.Thumbnail
	for _, raw := range ids {
		var item curation.PreResolvedItem
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			log.Printf("%s: bad pre-resolved item: %v", s.ProviderID, err)
			continue
		}
		if item.ImageURL == "" {
			continue
		}
		title, others := PreviewTitles(item)
		thumbnails = append(thumbnails, provider.Thumbnail{
			ID:                item.ID,
			URL:               thumbURL(item),
			ViewURL:           item.ViewURL,
			Title:             title,
			TitleTranslations: others,
			Artist:            ArtistIn(item, "en"),
			Year:              item.Year,
			Credit:            item.Credit,
		})
	}
	return thumbnails
}
