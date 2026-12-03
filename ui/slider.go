package ui

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// knobW is the width of a slider's knob, which moves across the slider,
// half of it past the values' ends on each side so that it stays on the
// track.
const knobW = 16

// sliderStep is the widget of a slider whose keys move by a step it
// tells assistive technology.
type sliderStep float64

func (s sliderStep) describe(n *platform.AccessNode) { n.Step = float64(s) }

// StepSlider returns a slider setting value to lo or a multiple of step
// from it, up to hi, with a tick mark at each while they are few enough
// to tell apart, as AppKit's sliders with tick marks: dragging snaps to
// them, and the arrows step by step, Home and End to the ends.
//
//	ui.StepSlider(app.quality, 0, 100, 25).Label("Quality")
func StepSlider(value *Signal[float64], lo, hi, step float64) Element {
	return slider(cur(), value, lo, hi, step)
}

// slider makes a Slider, or with a step a StepSlider.
func slider(c *Context, value *Signal[float64], lo, hi, step float64) Element {
	e := c.e
	ticks := tickCount(lo, hi, step)
	st := Style{Height: 20, MinWidth: 80, Justify: style.Center}
	if ticks > 0 {
		st.Height = 28
	}
	el := c.add(kindBox).baseStyle(st).Focusable().Role(RoleSlider)
	id := el.id
	keyStep := step
	if keyStep <= 0 {
		keyStep = (hi - lo) / 20
	} else {
		e.x(id).widget = sliderStep(step)
	}
	set := func(v float64) { value.Set(snap(max(lo, min(v, hi)), lo, hi, step)) }
	el.OnPointer(func(ev PointerEvent) {
		if ev.Kind == PointerPress || ev.Kind == PointerMove {
			x, w := ev.X, e.n(id).w
			if e.rtlAt(id) {
				// Right to left, it fills from the right.
				x = w - x
			}
			set(valueAt(x, w, lo, hi))
		}
	})
	el.OnKey(func(k KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch e.lineKey(id, k.Key) {
		case KeyLeft, KeyDown:
			set(value.Peek() - keyStep)
		case KeyRight, KeyUp:
			set(value.Peek() + keyStep)
		case KeyHome:
			set(lo)
		case KeyEnd:
			set(hi)
		default:
			return false
		}
		return true
	})
	el.Draw(func(p *Painter, r Rect) {
		f := fraction(value.Peek(), lo, hi)
		y := r.Y + 10
		p.Fill(Rect{r.X, y - 2, r.W, 4}, style.Palette.Border, 2)
		x := r.X + knobW/2 + (r.W-knobW)*f
		fill := Rect{r.X, y - 2, x - r.X, 4}
		if e.rtlAt(id) {
			x = r.X + r.W - (x - r.X)
			fill = Rect{x, y - 2, r.X + r.W - x, 4}
		}
		p.Fill(fill, style.Palette.Accent, 2)
		paintTicks(p, r, ticks, y+8)
		paintKnob(p, x, y)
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

// valueAt returns the value from lo to hi under x in a slider w wide,
// whose knob's middle goes from knobW/2 to w-knobW/2.
func valueAt(x, w float32, lo, hi float64) float64 {
	f := float64(max(0, min((x-knobW/2)/max(w-knobW, 1), 1)))
	return lo + f*(hi-lo)
}

// paintKnob paints a slider's knob with its middle at (x, y).
func paintKnob(p *Painter, x, y float32) {
	k := Rect{x - knobW/2, y - knobW/2, knobW, knobW}
	p.Shadow(k, knobW/2, 0, 1, 2, 0, style.RGBA(0, 0, 0, 0.25))
	p.Fill(k, style.RGB(255, 255, 255), knobW/2)
}

// paintTicks paints n tick marks across a slider's values, at y.
func paintTicks(p *Painter, r Rect, n int, y float32) {
	for i := range n {
		x := r.X + knobW/2 + (r.W-knobW)*float32(i)/float32(max(n-1, 1))
		p.Fill(Rect{x - 0.5, y, 1, 6}, style.Palette.TextMuted.Alpha(0.6), 0)
	}
}

// fraction returns where v is from lo to hi, from 0 to 1.
func fraction(v, lo, hi float64) float32 {
	if hi <= lo || math.IsNaN(v) {
		return 0
	}
	return float32(max(0, min(1, (v-lo)/(hi-lo))))
}

// snap returns v rounded to lo or a multiple of step from it, within hi;
// v itself for no step.
func snap(v, lo, hi, step float64) float64 {
	if step <= 0 {
		return v
	}
	v = lo + math.Round((v-lo)/step)*step
	if v > hi+step*1e-9 { // as tickCount, for steps that add up past hi
		v -= step
	}
	// Away from the rounding of floating point, as 0.1 steps add up: to
	// the decimals of the step and of lo, as browsers round the values of
	// their number inputs.
	d := max(decimals(step), decimals(lo))
	if d >= 15 {
		return min(v, hi)
	}
	r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', d, 64), 64)
	if err != nil {
		return min(v, hi)
	}
	return min(r, hi)
}

// decimals returns how many digits a number has after the decimal point,
// written as briefly as it reads back the same.
func decimals(v float64) int {
	s := strconv.FormatFloat(math.Abs(v), 'e', -1, 64)
	mant, exp, _ := strings.Cut(s, "e")
	e, _ := strconv.Atoi(exp)
	digits := 0
	if _, frac, ok := strings.Cut(mant, "."); ok {
		digits = len(frac)
	}
	return max(digits-e, 0)
}

// tickCount returns how many tick marks a slider of step shows, 0 for none
// or too many to tell apart.
func tickCount(lo, hi, step float64) int {
	if step <= 0 || hi <= lo {
		return 0
	}
	n := int(math.Floor((hi-lo)/step+1e-9)) + 1
	if n > 61 {
		return 0
	}
	return n
}

// rangeKnob is the widget of a knob of a RangeSlider: the slider whose
// label names it, as "Price minimum", and the step of its keys.
type rangeKnob struct {
	e     *engine
	group nodeID
	step  float64
}

func (k rangeKnob) describe(n *platform.AccessNode) {
	n.Step = k.step
	if x := k.e.ext[k.group]; x != nil && x.label != "" {
		n.Label = x.label + " " + n.Label
	}
}

// RangeSlider returns a slider of two knobs setting low and high between
// lo and hi, as a price range: each knob takes the focus, which Tab moves
// between, and the arrows, Home and End move it while it has the focus,
// up to the other knob; a press on the track moves the knob nearest to
// it, and dragging moves the one pressed. A step above 0 snaps the values
// to lo and multiples of step from it, with tick marks. Assistive
// technology sees a group of two sliders, named by the RangeSlider's
// Label and "minimum" and "maximum".
//
//	ui.RangeSlider(app.min, app.max, 0, 500, 10).Label("Price")
func RangeSlider(low, high *Signal[float64], lo, hi, step float64) Element {
	c := cur()
	e := c.e
	ticks := tickCount(lo, hi, step)
	h := float32(20)
	if ticks > 0 {
		h = 28
	}
	el := c.add(kindBox).baseStyle(Style{Height: style.Px(h), MinWidth: 100, NoShrink: true}).Role(RoleGroup)
	id := el.id
	keyStep := step
	if keyStep <= 0 {
		keyStep = (hi - lo) / 100
	}
	vals := [2]*Signal[float64]{low, high}
	// bounds returns how far knob k may go: up to the other one.
	bounds := func(k int) (float64, float64) {
		if k == 0 {
			return lo, high.Peek()
		}
		return low.Peek(), hi
	}
	set := func(k int, v float64) {
		from, to := bounds(k)
		vals[k].Set(snap(max(from, min(v, to)), lo, hi, step))
	}
	// dragging is the knob the pointer drags: -1 for none, -2 while it
	// pressed knobs that meet, until it moves from pressX to pick one.
	dragging := -1
	var pressX float32
	var knobs [2]Element
	// drag follows the pointer at window x pressing the slider (k -1),
	// knob k, or the knobs where they meet (-2).
	drag := func(kind PointerEventKind, k int, wx float32) {
		if e.n(id).flags&flagDisabled != 0 {
			return
		}
		switch kind {
		case PointerRelease, PointerCancel:
			dragging = -1
			return
		case PointerPress:
			dragging, pressX = k, wx
		}
		r := e.absRect(id)
		v := valueAt(wx-r.X, r.W, lo, hi)
		switch dragging {
		case -2:
			// The high knob covers the low one, which may be all that can
			// move: the way the pointer goes picks one.
			if wx == pressX {
				knobs[1].Focus()
				return
			}
			dragging = 0
			if wx > pressX {
				dragging = 1
			}
		case -1:
			// The nearest knob, the high one past it.
			l, h := low.Peek(), high.Peek()
			dragging = 0
			if math.Abs(v-h) < math.Abs(v-l) || v > h {
				dragging = 1
			}
		}
		set(dragging, v)
		knobs[dragging].Focus()
	}
	el.OnPointer(func(ev PointerEvent) { drag(ev.Kind, -1, ev.Window.X) })
	el.Children(func() {
		// The knobs move across a rail as wide as the slider but a knob,
		// from its start.
		rail := c.add(kindBox).baseStyle(Style{Position: style.Absolute, Left: style.Px(0), Top: style.Px(0), Right: style.Px(knobW), Height: style.Px(20)})
		rail.Children(func() {
			for k, name := range [2]string{"minimum", "maximum"} {
				v := vals[k]
				knob := c.add(kindBox).baseStyle(Style{Position: style.Absolute, Top: style.Px(0), Width: knobW, Height: 20}).
					Focusable().Role(RoleSlider).Label(name)
				knob.Style(func() Style {
					return Style{Left: style.Percent(fraction(v.Get(), lo, hi) * 100)}
				})
				kid := knob.id
				e.x(kid).widget = rangeKnob{e: e, group: id, step: keyStep}
				knob.OnPointer(func(ev PointerEvent) {
					which := k
					if low.Peek() == high.Peek() {
						which = -2
					}
					drag(ev.Kind, which, ev.Window.X)
				})
				knob.OnKey(func(ke KeyEvent) bool {
					if ke.Mods != 0 {
						return false
					}
					from, to := bounds(k)
					switch ke.Key {
					case KeyLeft, KeyDown:
						set(k, v.Peek()-keyStep)
					case KeyRight, KeyUp:
						set(k, v.Peek()+keyStep)
					case KeyHome:
						set(k, from)
					case KeyEnd:
						set(k, to)
					default:
						return false
					}
					return true
				})
				Effect(func() {
					now := v.Get()
					x := e.x(kid)
					x.min, x.max, x.now = lo, hi, now
					x.value = strconv.FormatFloat(now, 'f', -1, 64)
					e.mark(kid, dirtyAccess)
					el.Repaint()
				})
				knobs[k] = knob
			}
		})
	})
	el.Draw(func(p *Painter, r Rect) {
		y := r.Y + 10
		x0 := r.X + knobW/2 + (r.W-knobW)*fraction(low.Peek(), lo, hi)
		x1 := r.X + knobW/2 + (r.W-knobW)*fraction(high.Peek(), lo, hi)
		p.Fill(Rect{r.X, y - 2, r.W, 4}, style.Palette.Border, 2)
		p.Fill(Rect{x0, y - 2, x1 - x0, 4}, style.Palette.Accent, 2)
		paintTicks(p, r, ticks, y+8)
		paintKnob(p, x0, y)
		paintKnob(p, x1, y)
	})
	return el
}
