package pexels

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dixieflatline76/Spice/v2/pkg/provider"
)

// Pexels photos are cropped to the screen: both sides must reach a display (docs/upstream-spice-2.8.md §9).
func TestQueryForSize(t *testing.T) {
	p := &Provider{}
	rule := provider.SizeRule{Displays: []image.Point{{X: 2560, Y: 1600}}} // whole-picture mode

	got, keep := p.QueryForSize("https://api.pexels.com/v1/search?query=nature", rule)
	assert.Equal(t, "https://api.pexels.com/v1/search?query=nature&size=small", got, "4.1 MP display: Pexels' 4 MP class")
	if assert.NotNil(t, keep) {
		assert.False(t, keep(2000, 3000), "both sides are required for photos, whatever the display mode")
		assert.True(t, keep(6000, 4000))
	}

	big := provider.SizeRule{Displays: []image.Point{{X: 5120, Y: 2880}}}
	got, _ = p.QueryForSize("https://api.pexels.com/v1/search?query=nature", big)
	assert.Contains(t, got, "size=medium", "14.7 MP display: the 12 MP class")

	fullHD := provider.SizeRule{Displays: []image.Point{{X: 1920, Y: 1080}}}
	got, keep = p.QueryForSize("https://api.pexels.com/v1/search?query=nature", fullHD)
	assert.Equal(t, "https://api.pexels.com/v1/search?query=nature", got, "2.1 MP display: even the 4 MP class is too strict")
	if assert.NotNil(t, keep, "each photo is still checked") {
		assert.True(t, keep(1920, 1280))
		assert.False(t, keep(1600, 1200))
	}

	for _, own := range []string{
		"https://api.pexels.com/v1/search?query=nature&size=large",
		"https://api.pexels.com/v1/search?query=nature&res=1920x1080",
	} {
		got, keep = p.QueryForSize(own, rule)
		assert.Equal(t, own, got, "the user's own size stays")
		assert.Nil(t, keep)
	}

	got, keep = p.QueryForSize("https://api.pexels.com/v1/search?query=nature", provider.SizeRule{})
	assert.Equal(t, "https://api.pexels.com/v1/search?query=nature", got)
	assert.Nil(t, keep, "no displays known: nothing to check")
}

// The original's size comes with each photo, so the fetch can check it.
func TestMapPexelsImageKeepsTheOriginalSize(t *testing.T) {
	p := &Provider{}
	img := p.mapPexelsImage(PexelsPhoto{ID: 1, Width: 6000, Height: 4000, Src: PexelsSrc{Original: "https://images.pexels.com/1.jpeg"}})
	assert.Equal(t, 6000, img.Width)
	assert.Equal(t, 4000, img.Height)
	img = p.mapPexelsImage(PexelsPhoto{ID: 2, Width: 6000, Height: 4000, Src: PexelsSrc{Large2x: "https://images.pexels.com/2.jpeg"}})
	assert.Zero(t, img.Width, "a smaller copy's size is not known")
}
