package ui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// Pre-1.0's tests of the wheel and of scrolls the window takes
// (ui/wheel_test.go at 53e31139c).

// wheelNotch turns a mouse wheel at p by dy DIPs.
func wheelNotch(tt *Tester, p Point, dy float32) bool {
	return tt.e.event(platform.SurfaceEvent{Kind: platform.PointerScroll, X: float64(p.X), Y: float64(p.Y), DY: float64(dy)})
}

// wheelView is a scroll view filling a window 200 square over content
// 1000 tall, tracked by s.
func wheelView(s *ScrollState) *Tester {
	return NewTester(func() {
		ScrollView().TrackScroll(s).Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
			Box().Style(Style{Height: style.Px(1000), NoShrink: true})
		})
	}, 200, 200)
}

// What a touchpad keeps on scrolling with after the fingers left it
// comes to what hears the scroll as momentum.
func TestWheelMomentumReachesInput(t *testing.T) {
	var got ScrollEvent
	tt := NewTester(func() {
		Box().Style(Style{Width: style.Fill, Height: style.Fill}).OnScroll(func(ev ScrollEvent) bool {
			got = ev
			return true
		})
	}, 200, 200)
	tt.MoveTo(Point{100, 100})
	tt.e.event(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 100, Y: 100, DY: -40, Precise: true, Momentum: true})
	if got.DY != -40 || !got.Precise || !got.Momentum {
		t.Errorf("heard %+v; want DY -40, precise, momentum", got)
	}
}

// With less motion, a notch scrolls at once.
func TestWheelReducedMotion(t *testing.T) {
	s := NewScrollState()
	tt := wheelView(s)
	tt.SetReduceMotion(true)
	tt.MoveTo(Point{100, 100})
	wheelNotch(tt, Point{100, 100}, 100)
	tt.Frame()
	if s.Y() != 100 {
		t.Errorf("with less motion, a notch scrolled to %v", s.Y())
	}
}

// The inner container takes the notches it has room for, the outer the
// next.
func TestWheelInnerAtEnd(t *testing.T) {
	outer, inner := NewScrollState(), NewScrollState()
	tt := NewTester(func() {
		ScrollView().TrackScroll(outer).Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
			ScrollView().TrackScroll(inner).Style(Style{Height: style.Px(100), NoShrink: true}).Children(func() {
				Box().Style(Style{Height: style.Px(150), NoShrink: true})
			})
			Box().Style(Style{Height: style.Px(1000), NoShrink: true})
		})
	}, 200, 200)
	p := Point{100, 50}
	tt.MoveTo(p)
	wheelNotch(tt, p, 40)
	wheelNotch(tt, p, 40)
	tt.Advance(time.Second)
	if inner.Y() != 50 || outer.Y() != 0 {
		t.Errorf("two notches: inner at %v, outer at %v", inner.Y(), outer.Y())
	}
	wheelNotch(tt, p, 40)
	tt.Advance(time.Second)
	if inner.Y() != 50 || outer.Y() != 40 {
		t.Errorf("three notches: inner at %v, outer at %v", inner.Y(), outer.Y())
	}
}

// The app scrolling a List takes over from the notches of a wheel on
// their way, and a notch after glides as usual.
func TestWheelListScrollTakesOver(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(200), self, func(int, ListRow) {
			Box().Style(Style{Height: style.Px(20), NoShrink: true})
		}).RowHeight(20)
		l.Style(Style{Width: style.Fill, Height: style.Fill})
	}, 200, 200)
	offset := func() float32 { off, _, _ := l.v.bar(); return float32(off) }
	p := Point{100, 100}
	tt.MoveTo(p)
	wheelNotch(tt, p, 300)
	tt.Advance(30 * time.Millisecond)
	if offset() <= 0 {
		t.Fatalf("a notch on its way: at %v", offset())
	}
	l.ScrollTo(0, style.Start)
	tt.Advance(time.Second)
	if offset() != 0 {
		t.Errorf("ScrollTo(0) on the way: at %v", offset())
	}
	wheelNotch(tt, p, 100)
	tt.Advance(time.Second)
	if math.Abs(float64(offset()-100)) > 0.01 {
		t.Errorf("a notch after ScrollTo: at %v", offset())
	}
	wheelNotch(tt, p, -100)
	tt.Advance(30 * time.Millisecond)
	l.ScrollToEnd()
	tt.Advance(time.Second)
	_, total, view := l.v.bar()
	if end := float32(total - view); math.Abs(float64(offset()-end)) > 0.01 {
		t.Errorf("ScrollToEnd on the way up: at %v, want %v", offset(), end)
	}
}

// A wheel gliding to the end of the content, turned the other way while
// the notches are still on their way: the travel left does not absorb
// the turn, or the wheel seems not to respond until the old notches run
// out.
func TestWheelReverseAtEnd(t *testing.T) {
	s := NewScrollState()
	tt := wheelView(s)
	p := Point{100, 100}
	tt.MoveTo(p)
	for range 10 {
		wheelNotch(tt, p, 100)
	}
	tt.Advance(wheelDuration / 10)
	if s.Y() <= 0 || s.Y() >= 800 {
		t.Fatalf("setup: gliding at %v, want between 0 and 800", s.Y())
	}
	for range 10 {
		wheelNotch(tt, p, 100)
	}
	// Frame by frame until the end, rather than a time that may land it
	// a hair short: what matters is reaching it.
	for i := 0; s.Y() < 800 && i < 100; i++ {
		tt.Advance(16 * time.Millisecond)
	}
	if s.Y() != 800 {
		t.Fatalf("setup: at the end %v, want 800", s.Y())
	}
	wheelNotch(tt, p, -100)
	tt.Advance(50 * time.Millisecond)
	if s.Y() >= 800 {
		t.Fatalf("the wheel did not turn back at the end: still at %v, want < 800", s.Y())
	}
}

// A scroll is taken only where something moved, or a handler took it:
// a swipe between pages, or a page in a browser, goes on otherwise.
func TestPointerScrollConsumed(t *testing.T) {
	scroll := func(tt *Tester, dy float64, precise bool) bool {
		return tt.e.event(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 100, Y: 100, DY: dy, Precise: precise})
	}
	t.Run("non-scrollable", func(t *testing.T) {
		tt := NewTester(func() { Box().Style(Style{Width: style.Fill, Height: style.Fill}) }, 200, 200)
		if scroll(tt, 40, true) {
			t.Error("precise scroll over non-scrollable box reported taken")
		}
		if scroll(tt, 40, false) {
			t.Error("wheel scroll over non-scrollable box reported taken")
		}
	})
	t.Run("scrollable and boundaries", func(t *testing.T) {
		tt := NewTester(func() {
			ScrollView().Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
				Box().Style(Style{Height: style.Px(500), NoShrink: true})
			})
		}, 200, 200)
		if scroll(tt, -40, true) {
			t.Error("precise scroll up at top reported taken")
		}
		if scroll(tt, -40, false) {
			t.Error("wheel scroll up at top reported taken")
		}
		if !scroll(tt, 100, true) {
			t.Error("precise scroll down with room reported not taken")
		}
		if !scroll(tt, 200, false) {
			t.Error("wheel glide with room reported not taken")
		}
	})
	t.Run("snap container", func(t *testing.T) {
		tt := NewTester(func() {
			ScrollView().ScrollSnap(style.SnapMandatory).Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
				Box().Style(Style{Height: style.Px(200), NoShrink: true, SnapAlign: style.Start})
				Box().Style(Style{Height: style.Px(200), NoShrink: true, SnapAlign: style.Start})
			})
		}, 200, 200)
		if scroll(tt, -40, false) {
			t.Error("snap notch up at first item reported taken")
		}
		if !scroll(tt, 40, false) {
			t.Error("snap notch down to next item reported not taken")
		}
		tt.Advance(time.Second)
		if scroll(tt, 40, false) {
			t.Error("snap notch down at last item reported taken")
		}
	})
	t.Run("handler", func(t *testing.T) {
		take := true
		tt := NewTester(func() {
			Box().Style(Style{Width: style.Fill, Height: style.Fill}).OnScroll(func(ScrollEvent) bool { return take })
		}, 200, 200)
		if !scroll(tt, 40, true) {
			t.Error("OnScroll returning true reported not taken")
		}
		take = false
		if scroll(tt, 40, true) {
			t.Error("OnScroll returning false over non-scrollable box reported taken")
		}
	})
}

