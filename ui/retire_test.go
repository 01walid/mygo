package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A tooltip waiting to show for an element that goes, its node then made
// again for another element, shows nothing.
func TestTooltipWaitingForAnElementGone(t *testing.T) {
	first, second := NewSignal(true), NewSignal(false)
	var tipped Element
	tt := NewTester(func() {
		Column().Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
			Show(first, func() {
				tipped = Box().Style(Style{Width: 100, Height: 40}).Tooltip("tip")
			})
			Show(second, func() { Box().Style(Style{Width: 100, Height: 40}) })
		})
	}, 300, 200)
	id := tipped.node()
	tt.MoveTo(Point{50, 20})
	tt.Advance(tooltipDelay / 3)
	first.Set(false)
	tt.Frame()
	second.Set(true)
	tt.Frame()
	if tt.e.n(id).flags&flagRemoved != 0 || tt.e.ext[id] != nil {
		t.Skipf("node %d was not made again for a plain element", id)
	}
	tt.Advance(tooltipDelay)
	if tt.HasText("tip") {
		t.Error("the tip of the element gone shows")
	}
}
