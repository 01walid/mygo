package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// Each Style call merges over the ones before it, over the widget's own
// style; a binding redoes its own layer, under the calls after it; a
// Style given again and again, as from a handler, merges into one layer.
func TestStyleCallsMerge(t *testing.T) {
	red, blue := style.RGB(255, 0, 0), style.RGB(0, 0, 255)
	wide := NewSignal(false)
	var later, base Element
	tt := NewTester(func() {
		Box().Style(Style{Padding: style.Pad(8), Gap: 4}).Style(Style{Width: 100}).Label("static")
		Box().Style(func() Style {
			if wide.Get() {
				return Style{Width: 200, Background: red}
			}
			return Style{Width: 50, Background: red}
		}).Style(Style{Background: blue}).Label("bound")
		later = Box().Style(Style{Height: 10}).Label("later")
		// A base style set after Style stays under it.
		base = Box().Style(Style{Width: 30}).Label("base")
		base.BaseStyle(Style{Width: 10, Height: 20})
	}, 400, 300)
	st := func(label string) *Style {
		t.Helper()
		return tt.e.style(tt.find(label))
	}
	if s := st("static"); s.Padding != style.Pad(8) || s.Gap != 4 || s.Width != 100 {
		t.Errorf("static: padding %v, gap %v, width %v; want both calls", s.Padding, s.Gap, s.Width)
	}
	if s := st("bound"); s.Width != 50 || s.Background != blue {
		t.Errorf("bound: width %v, background %v; want 50 and the call after the binding's blue", s.Width, s.Background)
	}
	wide.Set(true)
	tt.Frame()
	if s := st("bound"); s.Width != 200 || s.Background != blue {
		t.Errorf("bound once wide: width %v, background %v; want 200, still blue", s.Width, s.Background)
	}
	if s := st("base"); s.Width != 30 || s.Height != 20 {
		t.Errorf("base: width %v, height %v; want the app's 30 over the base's height 20", s.Width, s.Height)
	}
	for i := range 100 {
		later.Style(Style{Width: style.Length(i + 1)})
	}
	tt.Frame()
	if s := st("later"); s.Width != 100 || s.Height != 10 {
		t.Errorf("later: width %v, height %v; want the last call's 100 over the first's height", s.Width, s.Height)
	}
	if x := tt.e.ext[tt.find("later")]; x != nil && len(x.layers) != 0 {
		t.Errorf("styles given one after another make %d layers, not one", len(x.layers))
	}
}
