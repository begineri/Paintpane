package provider

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSizeRuleFits(t *testing.T) {
	landscape := image.Pt(2560, 1600)
	portrait := image.Pt(1080, 1920)
	whole := SizeRule{Displays: []image.Point{landscape}}
	crop := SizeRule{Displays: []image.Point{landscape}, BothSides: true}

	cases := []struct {
		name       string
		w, h       int
		whole, crp bool
	}{
		{"both sides reach", 4000, 3000, true, true},
		{"portrait painting: height reaches, width does not", 2000, 3000, true, false},
		{"wide panorama: width reaches", 6000, 1200, true, false},
		{"too small both ways", 1200, 900, false, false},
		{"exactly the display", 2560, 1600, true, true},
		{"one pixel short both ways", 2559, 1599, false, false},
		{"size unknown", 0, 0, true, true},
	}
	for _, c := range cases {
		assert.Equal(t, c.whole, whole.Fits(c.w, c.h), "whole picture: %s", c.name)
		assert.Equal(t, c.crp, crop.Fits(c.w, c.h), "smart crop: %s", c.name)
	}

	assert.True(t, SizeRule{}.Fits(10, 10), "no displays: everything fits")

	// Two displays: large enough for either one is enough.
	two := SizeRule{Displays: []image.Point{landscape, portrait}, BothSides: true}
	assert.True(t, two.Fits(1200, 2000), "fits the portrait display")
	assert.False(t, two.Fits(2000, 1700), "fits neither: too narrow for one, too short for the other")
	w, h := two.Smallest()
	assert.Equal(t, 1080, w)
	assert.Equal(t, 1600, h)
}
