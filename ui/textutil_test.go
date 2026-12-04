package ui

import (
	"image"
	"testing"

	"github.com/egoist/mygo/internal/text"
)

// countPixels counts the pixels of img in r that match, and the most in
// one row.
func countPixels(img *image.RGBA, r Rect, scale float32, match func(r, g, b uint8) bool) (n, widest int) {
	box := image.Rect(int(r.X*scale), int(r.Y*scale), int((r.X+r.W)*scale), int((r.Y+r.H)*scale))
	for y := box.Min.Y; y < box.Max.Y; y++ {
		row := 0
		for x := box.Min.X; x < box.Max.X; x++ {
			if c := img.RGBAAt(x, y); match(c.R, c.G, c.B) {
				n++
				row++
			}
		}
		widest = max(widest, row)
	}
	return n, widest
}

// isRed and isWhite tell pixels of red and of white.
func isRed(r, g, b uint8) bool { return r > 200 && g < 80 && b < 80 }

// absDiff returns how far apart two channels are.
func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// layoutOf returns the layout of the text labeled or showing s.
func layoutOf(t *testing.T, tt *Tester, s string) *text.Layout {
	t.Helper()
	id := tt.find(s)
	if id == 0 {
		t.Fatalf("no text %q", s)
	}
	l := tt.e.tcache[id].l
	if l == nil {
		t.Fatalf("%q was not laid out", s)
	}
	return l
}

func isWhite(r, g, b uint8) bool { return r > 230 && g > 230 && b > 230 }
