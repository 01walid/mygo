package ui

import (
	"strconv"
	"testing"
	
	sty "github.com/egoist/mygo/style"
)

// What does not change the layout lays out nothing anew, and what changes
// it lays out what it changes.
func TestLayoutCacheReuses(t *testing.T) {
	dy, size := NewSignal[float32](0), NewSignal[float32](13)
	label, color := NewSignal("Row"), NewSignal(sty.RGB(0, 0, 0))
	tt := NewTester(func() {
		Box().Style(Style{Width: sty.Fill, Height: sty.Fill, Overflow: sty.Clip}).Children(func() {
			Column().Style(func() Style { return Style{Pose: sty.Pose{Y: dy.Get()}, FontSize: size.Get()} }).Children(func() {
				for i := range 100 {
					Row().Style(func() Style { return Style{Height: 28, Gap: 8, TextColor: color.Get()} }).Children(func() {
						Text(func() string { return label.Get() + " " + strconv.Itoa(i) })
						Spacer()
						Text(strconv.Itoa(i * 7 % 100))
					})
				}
			})
		})
	}, 400, 300)
	frame := func(what string, want func(d Stats) bool) {
		t.Helper()
		before := tt.Stats()
		tt.Frame()
		if d := diff(tt.Stats(), before); !want(d) {
			t.Errorf("%s: measured %d, arranged %d, shaped %d", what, d.Measured, d.Arranged, d.Shaped)
		}
	}
	none := func(d Stats) bool { return d.Measured == 0 && d.Arranged == 0 && d.Shaped == 0 }
	frame("an unchanged frame", none)
	dy.Set(-40)
	frame("a column moved", none)
	color.Set(sty.RGB(255, 0, 0))
	frame("a text color", none)
	label.Set("Item")
	frame("the rows' first texts", func(d Stats) bool { return d.Shaped == 100 && d.Arranged >= 100 })
	size.Set(15)
	frame("the column's font size", func(d Stats) bool { return d.Shaped == 200 })
	frame("an unchanged frame again", none)
	before := tt.Stats()
	tt.Resize(500, 300)
	// The rows widen; their texts keep their shapes.
	if d := diff(tt.Stats(), before); d.Arranged < 100 || d.Shaped != 0 {
		t.Errorf("a wider window: arranged %d, shaped %d", d.Arranged, d.Shaped)
	}
}
