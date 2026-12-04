package ui

import (
	"testing"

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

// rtlTester is a Tester whose window is laid out right to left.
func rtlTester(view func(), w, h float32) *Tester {
	tt := NewTester(view, w, h)
	tt.SetDirection(RightToLeft)
	return tt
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
