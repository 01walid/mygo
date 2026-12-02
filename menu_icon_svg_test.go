//go:build !js

package mygo

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func svgPixels(t *testing.T, ic *MenuIcon) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(ic.p.PNG))
	if err != nil {
		t.Fatalf("the icon's image is no PNG image: %v", err)
	}
	return img
}
