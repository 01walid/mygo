package ui

import (
	"sync"
	"sync/atomic"
)

// LightDark returns a color that shows as light while the window's theme
// is light and as dark while it is dark, chosen as it paints, as the
// colors of Palette are: a style or a span holding it follows the theme
// without a binding. Either may be a color of Palette.
//
//	alert := ui.LightDark(ui.Hex("#9a6700"), ui.Hex("#d29922"))
//
// Make such colors once, as package variables or in a theme: a window
// tells apart 224 pairs, and pairs past them show light.
func LightDark(light, dark Color) Color {
	if light == dark {
		return light
	}
	adaptive.Lock()
	defer adaptive.Unlock()
	pair := [2]Color{light, dark}
	if i, ok := adaptive.index[pair]; ok {
		return Color{token: i, A: 255, set: true}
	}
	n := adaptive.n.Load()
	if n >= adaptiveMax {
		return light
	}
	adaptive.pairs[n] = pair
	i := uint8(adaptiveBase + n)
	if adaptive.index == nil {
		adaptive.index = map[[2]Color]uint8{}
	}
	adaptive.index[pair] = i
	adaptive.n.Store(n + 1)
	return Color{token: i, A: 255, set: true}
}

// The tokens of colors LightDark made start after Palette's.
const (
	adaptiveBase = 32
	adaptiveMax  = 256 - adaptiveBase
)

// adaptive holds the pairs of LightDark: pairs[i] is token adaptiveBase+i,
// written before n counts it, so that painting reads it without the lock.
var adaptive struct {
	sync.Mutex
	pairs [adaptiveMax][2]Color
	index map[[2]Color]uint8
	n     atomic.Uint32
}

// adaptiveColor returns the color of token tok of LightDark in theme t.
func adaptiveColor(tok uint8, t *Theme) Color {
	i := uint32(tok - adaptiveBase)
	if i >= adaptive.n.Load() {
		return Color{}
	}
	pair := &adaptive.pairs[i]
	c := pair[0]
	if t.Dark {
		c = pair[1]
	}
	return c.resolve(t)
}
