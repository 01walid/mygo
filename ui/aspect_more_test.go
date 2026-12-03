package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A height bounded by MaxHeight gives the width its aspect ratio asks,
// as one bounded by MinHeight does: the bound comes first.
func TestAspectRatioOfABoundedHeight(t *testing.T) {
	for _, c := range []struct {
		name string
		s    Style
		w, h float32
	}{
		{"max", Style{Height: style.Fill, MaxHeight: 100, AspectRatio: 2}, 200, 100},
		{"min", Style{Height: 20, MinHeight: 50, AspectRatio: 2}, 100, 50},
	} {
		t.Run(c.name, func(t *testing.T) {
			var el Element
			tt := NewTester(func() {
				Row().Style(Style{Width: style.Fill, Height: style.Fill, Align: style.Start}).Children(func() {
					el = Box().Style(c.s)
				})
			}, 500, 500)
			if r := tt.e.absRect(el.id); r.W != c.w || r.H != c.h {
				t.Errorf("laid out %v×%v, want %v×%v", r.W, r.H, c.w, c.h)
			}
		})
	}
}
