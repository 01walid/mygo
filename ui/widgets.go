package ui

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
)

// The widgets' own styles, under the app's.
var (
	buttonStyle = Style{
		Direction: style.Horizontal, Align: style.Center, Justify: style.Center, Gap: 6,
		Padding: style.Pad(5, 12), MinHeight: 28, Radius: 6,
		Background: style.Palette.Surface, BorderWidth: 1, BorderColor: style.Palette.Border,
		Hover:    &Style{Background: style.Palette.SurfaceHover},
		Pressed:  &Style{Background: style.Palette.SurfacePressed},
		Disabled: &Style{Opacity: style.Frac(0.45)},
	}
	primaryStyle = buttonStyle.With(Style{
		Background: style.Palette.Accent, BorderColor: style.Palette.Accent, TextColor: style.Palette.AccentText,
		Hover:   &Style{Background: style.Palette.AccentHover},
		Pressed: &Style{Background: style.Palette.AccentPressed},
	})
)

// Button returns a button showing label. Set what it does with OnClick.
func Button[V StringValue](label V) Element {
	return button(here(), label, buttonStyle)
}

// PrimaryButton returns a button for the main action of a view, in the
// theme's accent.
func PrimaryButton[V StringValue](label V) Element {
	return button(here(), label, primaryStyle)
}

func button[V StringValue](c *Context, label V, st Style) Element {
	el := c.add(kindBox).baseStyle(st).Focusable().Role(RoleButton)
	el.Children(func() { Text(label) })
	return el.Label(label)
}

// Checkbox returns a check box showing label, which turns checked on and
// off.
func Checkbox(checked *Signal[bool], label string) Element {
	c := here()
	el := c.add(kindBox).baseStyle(Style{Direction: style.Horizontal, Align: style.Center, Gap: 8, Cursor: style.CursorDefault}).
		Focusable().Role(RoleCheckBox).Label(label).Checked(checked)
	el.OnClick(func() { checked.Set(!checked.Peek()) })
	// What a CheckboxGroup around it checks.
	c.e.x(el.id).widget = checked
	el.Children(func() {
		box := c.add(kindBox).baseStyle(Style{
			Width: 16, Height: 16, Radius: 4, BorderWidth: 1, BorderColor: style.Palette.Border,
			Background: style.Palette.Background,
		})
		box.Style(func() Style {
			if checked.Get() {
				return Style{Background: style.Palette.Accent, BorderColor: style.Palette.Accent}
			}
			return Style{}
		})
		box.Draw(func(p *Painter, r Rect) {
			if !checked.Peek() {
				return
			}
			// A check: two strokes.
			c := p.Theme().AccentText
			p.Fill(Rect{r.X + 4, r.Y + 7.5, 3, 1.6}, c, 0.8)
			p.Fill(Rect{r.X + 6, r.Y + 5, 6, 1.6}, c, 0.8)
		})
		Effect(func() { checked.Get(); box.Repaint() })
		if label != "" {
			Text(label)
		}
	})
	return el
}

// Switch returns a switch, which turns on on and off.
func Switch(on *Signal[bool], label string) Element {
	c := here()
	el := c.add(kindBox).baseStyle(Style{Direction: style.Horizontal, Align: style.Center, Gap: 8}).
		Focusable().Role(RoleSwitch).Label(label).Checked(on)
	el.OnClick(func() { on.Set(!on.Peek()) })
	el.Children(func() {
		track := c.add(kindBox).baseStyle(Style{Width: 32, Height: 18, Radius: 9, Background: style.Palette.Border})
		track.Style(func() Style {
			if on.Get() {
				return Style{Background: style.Palette.Accent}
			}
			return Style{}
		})
		track.Children(func() {
			knob := c.add(kindBox).baseStyle(Style{Position: style.Absolute, Top: 2, Width: 14, Height: 14, Radius: 7,
				Background: style.RGB(255, 255, 255), Shadow: style.Shadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.25)}})
			knob.Style(func() Style {
				if on.Get() {
					return Style{Left: 16}
				}
				return Style{Left: 2}
			})
		})
		if label != "" {
			Text(label)
		}
	})
	return el
}

// Slider returns a slider setting value between lo and hi.
func Slider(value *Signal[float64], lo, hi float64) Element {
	c := here()
	el := c.add(kindBox).baseStyle(Style{Height: 20, MinWidth: 80, Justify: style.Center}).
		Focusable().Role(RoleSlider)
	e := c.e
	id := el.id
	frac := func(v float64) float32 {
		if hi <= lo {
			return 0
		}
		return float32(max(0, min((v-lo)/(hi-lo), 1)))
	}
	set := func(x, w float32) {
		f := float64(max(0, min(x/max(w, 1), 1)))
		value.Set(lo + f*(hi-lo))
	}
	el.OnPointer(func(ev PointerEvent) {
		if ev.Kind == PointerPress || ev.Kind == PointerMove {
			set(ev.X, e.n(id).w)
		}
	})
	el.OnKey(func(k KeyEvent) bool {
		step := (hi - lo) / 20
		switch k.Key {
		case KeyLeft, KeyDown:
			value.Set(max(lo, value.Peek()-step))
		case KeyRight, KeyUp:
			value.Set(min(hi, value.Peek()+step))
		default:
			return false
		}
		return true
	})
	el.Draw(func(p *Painter, r Rect) {
		f := frac(value.Peek())
		y := r.Y + r.H/2
		p.Fill(Rect{r.X, y - 2, r.W, 4}, style.Palette.Border, 2)
		p.Fill(Rect{r.X, y - 2, r.W * f, 4}, style.Palette.Accent, 2)
		x := r.X + (r.W-16)*f
		p.Shadow(Rect{x, y - 8, 16, 16}, 8, 0, 1, 2, 0, style.RGBA(0, 0, 0, 0.25))
		p.Fill(Rect{x, y - 8, 16, 16}, style.RGB(255, 255, 255), 8)
	})
	Effect(func() {
		v := value.Get()
		x := e.x(id)
		x.min, x.max, x.now = lo, hi, v
		x.value = strconv.FormatFloat(v, 'f', -1, 64)
		el.Repaint()
		e.mark(id, dirtyAccess)
	})
	return el
}

// ProgressBar returns a bar showing value, from 0 to 1.
func ProgressBar[V FloatValue](value V) Element {
	c := here()
	el := c.add(kindBox).baseStyle(Style{Height: 6, Radius: 3, Background: style.Palette.Border, MinWidth: 40}).
		Role(RoleProgress)
	e := c.e
	id := el.id
	var v float64
	el.Draw(func(p *Painter, r Rect) {
		f := float32(max(0, min(v, 1)))
		if f > 0 {
			p.Fill(Rect{r.X, r.Y, max(r.W*f, r.H), r.H}, style.Palette.Accent, r.H/2)
		}
	})
	bindFloat(value, func(f float64) {
		if math.IsNaN(f) {
			f = 0
		}
		v = f
		x := e.x(id)
		x.min, x.max, x.now = 0, 1, f
		el.Repaint()
	})
	return el
}

// Divider returns a thin line between parts of a view, across its
// parent's direction.
func Divider() Element {
	return here().add(kindBox).baseStyle(Style{MinHeight: 1, MinWidth: 1, Background: style.Palette.Border, AlignSelf: style.Stretch})
}

// ScrollView returns an element that scrolls its children vertically.
func ScrollView() Element {
	return here().add(kindBox).baseStyle(Style{Overflow: style.Scroll, Grow: 1}).Role(RoleScroll)
}
