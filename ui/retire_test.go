package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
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

// The hovered element going, what held it is left as the pointer leaves
// the window, and hears it entered once.
func TestHoveredGoneLeavesAncestors(t *testing.T) {
	inner := NewSignal(true)
	var heard []bool
	var outer Element
	tt := NewTester(func() {
		outer = Box().Style(Style{Width: 200, Height: 100, Padding: style.Pad(10)}).OnHover(func(in bool) { heard = append(heard, in) }).Children(func() {
			Show(inner, func() { Box().Style(Style{Width: 50, Height: 50}).OnHover(func(bool) {}) })
		})
	}, 300, 200)
	tt.MoveTo(Point{20, 20})
	inner.Set(false)
	tt.Frame()
	tt.send(platform.SurfaceEvent{Kind: platform.PointerLeave})
	tt.Frame()
	if len(heard) != 2 || !heard[0] || heard[1] {
		t.Errorf("the element around the one hovered heard %v, want entered then left", heard)
	}
	if tt.e.n(outer.node()).state&stateHover != 0 {
		t.Error("the element around the one hovered stays hovered")
	}
}

// A node retired twice is freed once, and made again once.
func TestRetireTwiceFreesOnce(t *testing.T) {
	tt := NewTester(func() {}, 100, 100)
	e := tt.e
	id := e.alloc(kindBox)
	e.retire(id)
	e.retire(id)
	e.recycle()
	n := 0
	for _, f := range e.free {
		if f == id {
			n++
		}
	}
	if n != 1 {
		t.Errorf("node in the free list %d times, want 1", n)
	}
}

// The element with the focus going, a FocusBind's signal hears that the
// focus is nowhere, and the scroll bars' pointer state forgets it.
func TestFocusedGoneTellsFocusBind(t *testing.T) {
	shown := NewSignal(true)
	focus := NewSignal("")
	var under Element
	tt := NewTester(func() {
		Column().Children(func() {
			Show(shown, func() {
				under = Button("Go").FocusBind(focus, "go")
			})
		})
	}, 300, 200)
	focus.Set("go")
	tt.Frame()
	if !tt.Focused("Go") {
		t.Fatal("the bound button took no focus")
	}
	tt.e.under, tt.e.barOver = under.node(), under.node()
	shown.Set(false)
	tt.Frame()
	if focus.Peek() != "" {
		t.Errorf("the element with the focus gone, the bound signal holds %q", focus.Peek())
	}
	if tt.e.under != 0 || tt.e.barOver != 0 {
		t.Error("the pointer's state keeps the element gone")
	}
}
