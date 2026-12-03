package chart

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A plot given a height lays its area out as high as it, less the bottom
// axis, and places marks up it: laying out the axes' rows grows the
// layout's scratch space, which must not lose what was found of the area.
func TestPlotAreaFillsItsHeight(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(ui.Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Gap: 12}).Children(func() {
			x := NewBand("a", "b").Padding(.2, .1)
			y := NewLinear(0, 10)
			Plot(Axes{Left: y.Ticks(4), Bottom: x.Ticks(), Gap: 6}, func(area ui.Element) {
				area.Label("area")
				Point(x.At(0), y.At(5), 8, 8).Label("mid")
				Point(x.At(1), y.At(10), 8, 8).Label("top")
			}).Style(ui.Style{Height: 200})
		})
	}, 700, 650)
	area, _ := tt.Find("area")
	if area.H < 150 {
		t.Fatalf("the plot's area is %v", area)
	}
	mid, _ := tt.Find("mid")
	top, _ := tt.Find("top")
	if d := mid.Y - top.Y; d < area.H/2-1 || d > area.H/2+1 {
		t.Errorf("half way up is %v above the top, in an area %v high", d, area.H)
	}
}
