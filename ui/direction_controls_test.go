package ui

import (
	"math"
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/scene"
	sty "github.com/egoist/mygo/style"
)

// fillsOf returns the rectangles the last frame filled with c.
func fillsOf(tt *Tester, c sty.Color) []scene.Rect {
	var out []scene.Rect
	for _, op := range tt.scene().Ops {
		if op.Kind == scene.OpFill && op.Color == sceneColor(c) {
			out = append(out, op.Rect)
		}
	}
	return out
}

// glyphXs returns the left edges of the glyphs the last frame painted.
func glyphXs(tt *Tester) []float32 {
	var xs []float32
	s := tt.scene()
	for _, op := range s.Ops {
		if op.Kind == scene.OpGlyphs {
			for _, g := range s.Glyphs[op.Start:op.End] {
				xs = append(xs, g.X)
			}
		}
	}
	return xs
}

// rtlTester is a Tester whose window is laid out right to left.
func rtlTester(view func(), w, h float32) *Tester {
	tt := NewTester(view, w, h)
	tt.SetDirection(RightToLeft)
	return tt
}

// at returns where the element labeled or showing s is, failing the test
// without one.
func at(t *testing.T, tt *Tester, s string) Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("no element named %q", s)
	}
	return r
}

// TestRTLProgress fills progress bars and meters from the right, and a
// reversed progress bar from the left.
func TestRTLProgress(t *testing.T) {
	reverse := NewSignal(false)
	tt := rtlTester(func() {
		Column().Style(Style{Gap: 10}).Children(func() {
			ProgressBar(0.25).Style(func() Style { return Style{Width: 200, Reverse: reverse.Get()} })
			Meter(0.25, 0, 1, nil).Style(Style{Width: 200})
		})
	}, 200, 100)
	th := tt.e.theme
	for _, f := range [][]scene.Rect{fillsOf(tt, th.Accent), fillsOf(tt, th.Success)} {
		if len(f) != 1 || f[0].X != 150 || f[0].W != 50 {
			t.Errorf("right to left, a quarter fills %v, want 150+50", f)
		}
	}
	reverse.Set(true)
	tt.Frame()
	if f := fillsOf(tt, th.Accent); len(f) != 1 || f[0].X != 0 {
		t.Errorf("reversed right to left, a quarter fills %v, want from 0", f)
	}
}

// TestRTLTextInput starts the text of a single-line input at the right
// right to left, whatever it reads, its placeholder and its caret too.
func TestRTLTextInput(t *testing.T) {
	value := NewSignal("")
	tt := rtlTester(func() {
		Column().Children(func() {
			TextInput(value).Placeholder("Name").Label("Name field").Style(Style{Width: 200})
		})
	}, 200, 100)
	field := at(t, tt, "Name field")
	tt.Click("Name field")
	if caret := tt.TextInputState().Caret; float32(caret.X) < field.X+field.W-20 {
		t.Errorf("right to left, an empty input's caret is at %v, want at the right of %v+%v", caret.X, field.X, field.W)
	}
	if xs := glyphXs(tt); len(xs) == 0 || slices.Min(xs) < 100 {
		t.Errorf("right to left, the placeholder's glyphs start at %v, want at the right", xs)
	}
	tt.Type("Hello")
	if xs := glyphXs(tt); len(xs) == 0 || slices.Min(xs) < 100 {
		t.Errorf("right to left, a short English text starts at %v, want at the right", xs)
	}
}

// TestRTLWordArrows moves by words the way the arrows point in a
// right-to-left paragraph, as AppKit does.
func TestRTLWordArrows(t *testing.T) {
	value := NewSignal("שלום עולם")
	tt := NewTester(func() {
		TextInput(value).Label("Field").Style(Style{Width: 300})
	}, 300, 100)
	tt.Click("Field")
	ed := editOfFocus(tt)
	tt.Key(0, KeyHome)
	word := Ctrl
	if runtime.GOOS == "darwin" {
		word = Alt
	}
	tt.Key(word, KeyLeft)
	if ed.caret == 0 {
		t.Errorf("the word arrow pointing left stayed at the start of a right-to-left paragraph")
	}
}

// TestRTLColorPicker keeps the square of a color picker left to right:
// assistive technology's increment raises the saturation it reads out,
// as its Right does, not the brightness of its Up.
func TestRTLColorPicker(t *testing.T) {
	color := NewSignal(hsva{200, 0.5, 0.5, 1}.color())
	tt := rtlTester(func() { ColorPicker(color) }, 400, 500)
	sq := accessNode(t, accessOn(tt), RoleSlider, "Saturation and brightness")
	was := toHSVA(color.Peek())
	tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: sq.ID, Action: platform.AccessIncrement})
	if h := toHSVA(color.Peek()); h.s <= was.s || math.Abs(h.v-was.v) > 0.005 {
		t.Errorf("right to left, incrementing set saturation %.3f and brightness %.3f, from %.3f and %.3f", h.s, h.v, was.s, was.v)
	}
	if now := accessNode(t, accessOn(tt), RoleSlider, "Saturation and brightness").Now; now != sq.Now+1 {
		t.Errorf("right to left, incrementing read %v then %v", sq.Now, now)
	}
}
