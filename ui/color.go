package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/internal/scene"
)

// Color is a color with straight (not premultiplied) alpha, or a color of
// the theme (Palette), which follows the window's light or dark
// appearance. The zero Color is "not set": Transparent is set.
type Color struct {
	R, G, B, A uint8
	// token is the index of a color of the theme plus one, 0 for none.
	token uint8
	set   bool
}

// Transparent is the color of nothing.
var Transparent = Color{set: true}

// RGB returns an opaque color.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255, set: true} }

// RGBA returns a color with alpha between 0 and 1.
func RGBA(r, g, b uint8, alpha float32) Color {
	return Color{R: r, G: g, B: b, A: alphaByte(alpha), set: true}
}

// Hex parses "#rgb", "#rgba", "#rrggbb" or "#rrggbbaa". It panics on other
// input, which is a mistake in the program.
func Hex(s string) Color {
	c, err := parseHex(s)
	if err != nil {
		panic(err)
	}
	return c
}

func parseHex(s string) (Color, error) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	var v [8]uint8
	for i := 0; i < len(h) && i < len(v); i++ {
		d, ok := hexDigit(h[i])
		if !ok {
			return Color{}, fmt.Errorf("ui: invalid color %q", s)
		}
		v[i] = d
	}
	switch len(h) {
	case 3, 4:
		a := uint8(15)
		if len(h) == 4 {
			a = v[3]
		}
		return Color{R: v[0] * 17, G: v[1] * 17, B: v[2] * 17, A: a * 17, set: true}, nil
	case 6, 8:
		a := uint8(255)
		if len(h) == 8 {
			a = v[6]<<4 | v[7]
		}
		return Color{R: v[0]<<4 | v[1], G: v[2]<<4 | v[3], B: v[4]<<4 | v[5], A: a, set: true}, nil
	}
	return Color{}, fmt.Errorf("ui: invalid color %q", s)
}

func hexDigit(c byte) (uint8, bool) {
	switch {
	case '0' <= c && c <= '9':
		return c - '0', true
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10, true
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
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

// IsSet reports whether the color was set, Transparent included.
func (c Color) IsSet() bool { return c.set }

// Alpha returns the color with its alpha multiplied by a. A color of the
// theme keeps following it.
func (c Color) Alpha(a float32) Color {
	if c.token != 0 {
		// Kept as a factor in A, applied as the theme resolves it.
		c.A = alphaByte(float32(c.A) / 255 * a)
		return c
	}
	c.A = alphaByte(float32(c.A) / 255 * a)
	return c
}

// Mix returns the color t of the way from c to o, in sRGB.
func (c Color) Mix(o Color, t float32) Color {
	t = max(0, min(t, 1))
	m := func(a, b uint8) uint8 { return uint8(float32(a)*(1-t) + float32(b)*t + 0.5) }
	return Color{R: m(c.R, o.R), G: m(c.G, o.G), B: m(c.B, o.B), A: m(c.A, o.A), set: true}
}

// resolve returns the color as the theme shows it.
func (c Color) resolve(t *Theme) Color {
	if c.token == 0 {
		return c
	}
	var r Color
	if c.token >= adaptiveBase {
		r = adaptiveColor(c.token, t)
	} else {
		r = t.token(c.token)
	}
	if c.A != 255 {
		r.A = alphaByte(float32(r.A) / 255 * float32(c.A) / 255)
	}
	return r
}

func (c Color) scene() scene.Color { return scene.Color{R: c.R, G: c.G, B: c.B, A: c.A} }

// gray returns the color in shades of gray of the same luminance.
func (c Color) gray() Color {
	l := uint8(0.2126*float32(c.R) + 0.7152*float32(c.G) + 0.0722*float32(c.B) + 0.5)
	return Color{R: l, G: l, B: l, A: c.A, set: true}
}

// In returns c as the theme t shows it: a Palette color, or one of
// LightDark, as t's, and any other color as it is. For drawing that takes
// colors whole, as a bitmap tinted in the text's color.
func (c Color) In(t *Theme) Color { return c.resolve(t) }
