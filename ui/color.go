package ui

import (
	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

// Resolve returns c as the theme shows it: a color of style.Palette, or one
// of style.LightDark, as t's, and any other color as it is. For drawing
// that takes colors whole, as a bitmap tinted in the text's color.
func (t *Theme) Resolve(c style.Color) style.Color {
	var r style.Color
	if tok := c.Token(); tok != 0 {
		r = t.token(tok)
	} else if light, dark, ok := c.Pair(); ok {
		r = light
		if t.Dark {
			r = dark
		}
		r = t.Resolve(r)
	} else {
		return c
	}
	if c.A != 255 {
		r.A = alphaByte(float32(r.A) / 255 * float32(c.A) / 255)
	}
	return r
}

// themed reports whether c follows the theme: a color of style.Palette or
// of style.LightDark.
func themed(c style.Color) bool {
	if c.Token() != 0 {
		return true
	}
	_, _, ok := c.Pair()
	return ok
}

func sceneColor(c style.Color) scene.Color { return scene.Color{R: c.R, G: c.G, B: c.B, A: c.A} }

// grayColor returns the color in shades of gray of the same luminance.
func grayColor(c style.Color) style.Color {
	l := uint8(0.2126*float32(c.R) + 0.7152*float32(c.G) + 0.0722*float32(c.B) + 0.5)
	g := style.RGB(l, l, l)
	g.A = c.A
	return g
}

func alphaByte(a float32) uint8 {
	if a <= 0 {
		return 0
	}
	if a >= 1 {
		return 255
	}
	return uint8(a*255 + 0.5)
}
