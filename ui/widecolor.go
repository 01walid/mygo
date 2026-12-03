package ui

import (
	"math"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

// Colors outside the sRGB gamut (style.Oklch, style.P3) paint as their
// nearest sRGB colors, which every renderer draws, and as they are on the
// renderers that draw a wide gamut, which read them from the scene's Wide
// colors (scene.Op.Wide, scene.Glyph.Wide).

// wideRGBA returns the wide color of c, with its alpha, if it has one and
// shows.
func wideRGBA(c style.Color) ([4]float32, bool) {
	r, g, b, ok := c.Wide()
	if !ok || c.A == 0 {
		return [4]float32{}, false
	}
	return [4]float32{r, g, b, float32(c.A) / 255}, true
}

// wide returns the Wide of an op with the colors c, c2 and border,
// resolved, the zero Color for those it does not draw (see scene.Op.Wide):
// 0 when none is outside the sRGB gamut.
func (p *Painter) wide(c, c2, border style.Color) uint16 {
	var w scene.WideColors
	if a, ok := wideRGBA(c); ok {
		w.Color, w.Set = a, w.Set|scene.WideColor
	}
	if a, ok := wideRGBA(c2); ok {
		w.Color2, w.Set = a, w.Set|scene.WideColor2
	}
	if a, ok := wideRGBA(border); ok {
		w.Border, w.Set = a, w.Set|scene.WideBorder
	}
	if w.Set == 0 {
		return 0
	}
	return p.addWide(w)
}

// addWide adds w to the wide colors of the scene, unless the last ones
// added are w, and returns their Wide. Past what Wide counts, which no
// scene should reach, the colors draw as their nearest sRGB ones.
func (p *Painter) addWide(w scene.WideColors) uint16 {
	n := len(p.s.Wide)
	if n > 0 && p.s.Wide[n-1] == w {
		return uint16(n)
	}
	if n >= math.MaxUint16 {
		return 0
	}
	p.s.Wide = append(p.s.Wide, w)
	return uint16(n + 1)
}
