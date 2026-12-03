package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// cardStrip is a strip of n cards w DIPs wide, that snaps as mode says,
// in a window 400 DIPs wide, with s tracking its offset.
func cardStrip(s *ScrollState, mode style.Snap, n int, w float32, align style.Align) func() {
	return func() {
		Row().ScrollSnap(mode).TrackScroll(s).Style(Style{Overflow: style.ScrollX, Grow: 1, Height: 200}).Children(func() {
			for range n {
				Box().Style(Style{Width: style.Px(w), Height: 100, NoShrink: true, SnapAlign: align})
			}
		})
	}
}

// settle lets what scrolls come to rest: the touchpad settle, and the
// glides end.
func settle(tt *Tester) {
	tt.Advance(snapSettle)
	for i := 0; tt.Animating() && i < 1000; i++ {
		tt.Frame()
	}
}

// notch turns the wheel at p by (dx, dy), not precisely, as a notch does.
func notch(tt *Tester, p Point, dx, dy float32) { tt.Wheel(p, dx, dy, false, 0) }

func TestSnapTouchpadSettles(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(cardStrip(s, style.SnapMandatory, 10, 150, style.Start), 400, 200)
	at := Point{200, 50}
	// The fingers move it freely, and it rests once they settle.
	tt.Scroll(at, 100, 0)
	if s.X() != 100 {
		t.Fatalf("a touchpad scrolled to %v, want 100 at once", s.X())
	}
	tt.Advance(snapSettle / 2)
	if s.X() != 100 {
		t.Errorf("snapped before the touchpad settled: at %v", s.X())
	}
	// The momentum of a fling keeps it going.
	tt.Scroll(at, 20, 0)
	tt.Advance(snapSettle / 2)
	if s.X() != 120 {
		t.Errorf("snapped during the momentum: at %v", s.X())
	}
	tt.Advance(snapSettle)
	tt.Frame()
	if s.X() <= 120 || s.X() >= 150 {
		t.Errorf("settled, on the way to 150: at %v", s.X())
	}
	settle(tt)
	if s.X() != 150 || tt.Animating() {
		t.Errorf("at rest at %v, animating %v; want 150, not", s.X(), tt.Animating())
	}
	// Nearer the card it came from, it goes back to it.
	tt.Scroll(at, 60, 0)
	settle(tt)
	if s.X() != 150 {
		t.Errorf("60 past a card: at %v, want 150", s.X())
	}
	// The end, where the last cards' starts can't come, is a place too.
	tt.Scroll(at, 2000, 0)
	settle(tt)
	if s.X() != 1100 || s.MaxX() != 1100 {
		t.Errorf("at the end: at %v of %v, want 1100", s.X(), s.MaxX())
	}
}

func TestSnapWheelGoesToNext(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(cardStrip(s, style.SnapMandatory, 10, 150, style.Start), 400, 200)
	at := Point{200, 50}
	// A notch goes to the next card, however short it is.
	notch(tt, at, 40, 0)
	tt.Advance(50 * time.Millisecond)
	if s.X() <= 0 || s.X() >= 150 {
		t.Errorf("a notch on its way: at %v", s.X())
	}
	settle(tt)
	if s.X() != 150 || tt.Animating() {
		t.Errorf("after a notch: at %v, animating %v; want 150", s.X(), tt.Animating())
	}
	// Notches on the way go a card further each.
	notch(tt, at, 40, 0)
	tt.Advance(20 * time.Millisecond)
	notch(tt, at, 40, 0)
	settle(tt)
	if s.X() != 450 {
		t.Errorf("after two notches: at %v, want 450", s.X())
	}
	// Back, a card.
	notch(tt, at, -40, 0)
	settle(tt)
	if s.X() != 300 {
		t.Errorf("a notch back: at %v, want 300", s.X())
	}
	// Notches far past the end stop there; at the end, a notch moves
	// nothing.
	for range 10 {
		notch(tt, at, 40, 0)
		tt.Advance(20 * time.Millisecond)
	}
	settle(tt)
	if s.X() != 1100 {
		t.Errorf("past the end: at %v, want 1100", s.X())
	}
	notch(tt, at, 40, 0)
	if tt.Animating() {
		t.Error("a notch at the end moved it")
	}
}

func TestSnapWheelPassesOnAtTheEnd(t *testing.T) {
	outer, inner := NewScrollState(), NewScrollState()
	tt := NewTester(func() {
		Row().TrackScroll(outer).Style(Style{Overflow: style.ScrollX, Grow: 1, Height: 200}).Children(func() {
			Row().ScrollSnap(style.SnapMandatory).TrackScroll(inner).Style(Style{Overflow: style.ScrollX, Width: 300, Height: 100, NoShrink: true}).Children(func() {
				for range 2 {
					Box().Style(Style{Width: 300, Height: 100, NoShrink: true, SnapAlign: style.Start})
				}
			})
			Box().Style(Style{Width: 1000, Height: 100, NoShrink: true})
		})
	}, 400, 200)
	at := Point{100, 50}
	notch(tt, at, 40, 0)
	settle(tt)
	if inner.X() != 300 || outer.X() != 0 {
		t.Fatalf("a notch: inner at %v, outer at %v; want 300, 0", inner.X(), outer.X())
	}
	// At the last place, notches scroll the container around it.
	notch(tt, at, 40, 0)
	settle(tt)
	if inner.X() != 300 || outer.X() != 40 {
		t.Errorf("a notch at the end: inner at %v, outer at %v; want 300, 40", inner.X(), outer.X())
	}
}

func TestSnapProximity(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(func() {
		Row().ScrollSnap(style.SnapProximity).TrackScroll(s).Style(Style{Overflow: style.ScrollX, Grow: 1, Height: 200, Gap: 300}).Children(func() {
			for range 5 {
				Box().Style(Style{Width: 150, Height: 100, NoShrink: true, SnapAlign: style.Start})
			}
		})
	}, 400, 200)
	at := Point{200, 50}
	// Far from a place, within a third of the view of none, it rests
	// where it stops.
	tt.Scroll(at, 200, 0)
	settle(tt)
	if s.X() != 200 {
		t.Errorf("between places: at %v, want 200", s.X())
	}
	// Near one, it snaps.
	tt.Scroll(at, 200, 0)
	settle(tt)
	if s.X() != 450 {
		t.Errorf("near a place: at %v, want 450", s.X())
	}
	// A notch goes to the next place only near it, and otherwise as far
	// as it scrolls.
	notch(tt, at, 40, 0)
	settle(tt)
	if s.X() != 490 {
		t.Errorf("a notch from a place: at %v, want 490", s.X())
	}
	notch(tt, at, 340, 0)
	settle(tt)
	if s.X() != 900 {
		t.Errorf("a notch near the next place: at %v, want 900", s.X())
	}
}

func TestSnapAlignments(t *testing.T) {
	for _, tc := range []struct {
		align style.Align
		rtl   bool
		// The third card, 350 to 500 DIPs from the start of the content,
		// after a gap of 50, rests at want.
		want float32
	}{
		{style.Start, false, 350},
		{style.Center, false, 225},
		{style.End, false, 100},
		// Right to left, the offset and Start count from the right, where
		// the content starts: the same.
		{style.Start, true, 350},
		{style.Center, true, 225},
		{style.End, true, 100},
	} {
		t.Run(fmt.Sprint(tc.align, tc.rtl), func(t *testing.T) {
			s := NewScrollState()
			tt := NewTester(func() {
				Row().ScrollSnap(style.SnapMandatory).TrackScroll(s).Style(Style{Overflow: style.ScrollX, Grow: 1, Height: 200}).Children(func() {
					Box().Style(Style{Width: 50, NoShrink: true})
					for range 10 {
						Box().Style(Style{Width: 150, Height: 100, NoShrink: true, SnapAlign: tc.align})
					}
				})
			}, 400, 200)
			if tc.rtl {
				tt.SetDirection(RightToLeft)
			}
			tt.Frame()
			s.ScrollTo(tc.want+30, 0)
			tt.Frame()
			// The user scrolls a bit, and lets go.
			dx := float32(0.1)
			if tc.rtl {
				dx = -dx
			}
			tt.Scroll(Point{200, 50}, dx, 0)
			settle(tt)
			if s.X() != tc.want {
				t.Errorf("at %v, want %v", s.X(), tc.want)
			}
		})
	}
}

func TestSnapBothAxes(t *testing.T) {
	s := NewScrollState()
	grid := func(st Style) func() {
		return func() {
			Box().ScrollSnap(style.SnapMandatory).TrackScroll(s).Style(Style{Overflow: style.ScrollBoth, Grow: 1}).Children(func() {
				Column().Children(func() {
					for range 5 {
						Row().Children(func() {
							for range 5 {
								Box().Style(st)
							}
						})
					}
				})
			})
		}
	}
	tt := NewTester(grid(Style{Width: 200, Height: 200, NoShrink: true, SnapAlign: style.Start}), 300, 300)
	tt.Scroll(Point{150, 150}, 130, 250)
	settle(tt)
	if s.X() != 200 || s.Y() != 200 {
		t.Errorf("at %v, %v; want 200, 200", s.X(), s.Y())
	}
	// SnapAlignX snaps sideways only.
	s = NewScrollState()
	tt = NewTester(grid(Style{Width: 200, Height: 1000, NoShrink: true, SnapAlignX: style.Start}), 300, 300)
	tt.Scroll(Point{150, 150}, 130, 250)
	settle(tt)
	if s.X() != 200 || s.Y() != 250 {
		t.Errorf("snapping sideways only: at %v, %v; want 200, 250", s.X(), s.Y())
	}
}

func TestSnapLargeElementRestsAnywhereInIt(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(func() {
		ScrollView().ScrollSnap(style.SnapMandatory).TrackScroll(s).Children(func() {
			for _, h := range []float32{200, 1000, 200} {
				Box().Style(Style{Height: style.Px(h), NoShrink: true, SnapAlign: style.Start})
			}
		})
	}, 200, 200)
	at := Point{100, 100}
	// Inside the tall element, it rests where it stops.
	tt.Scroll(at, 0, 500)
	settle(tt)
	if s.Y() != 500 {
		t.Errorf("in the tall element: at %v, want 500", s.Y())
	}
	// Notches scroll through it, and stop at its end, before the next.
	notch(tt, at, 0, 40)
	settle(tt)
	if s.Y() != 540 {
		t.Errorf("a notch in it: at %v, want 540", s.Y())
	}
	notch(tt, at, 0, 500)
	settle(tt)
	if s.Y() != 1000 {
		t.Errorf("a notch past its end: at %v, want 1000, its end", s.Y())
	}
	notch(tt, at, 0, 40)
	settle(tt)
	if s.Y() != 1200 {
		t.Errorf("a notch at its end: at %v, want 1200, the next", s.Y())
	}
}

func TestSnapStaysAtItsElementAsTheLayoutMoves(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(cardStrip(s, style.SnapMandatory, 10, 150, style.Center), 400, 200)
	at := Point{200, 50}
	notch(tt, at, 40, 0)
	notch(tt, at, 40, 0)
	settle(tt)
	// The third card, from 300 to 450, is centered.
	if s.X() != 175 {
		t.Fatalf("after two notches: at %v, want 175", s.X())
	}
	tt.Resize(500, 200)
	tt.Frame()
	if s.X() != 125 {
		t.Errorf("wider: at %v, want 125, still centering the third card", s.X())
	}
	// Where the app scrolls it, it stays.
	s.ScrollTo(210, 0)
	tt.Frame()
	tt.Resize(400, 200)
	tt.Frame()
	if s.X() != 210 {
		t.Errorf("set by the app: at %v, want 210", s.X())
	}
}

func TestSnapFreshMandatoryRests(t *testing.T) {
	s := NewScrollState()
	s.ScrollTo(160, 0)
	tt := NewTester(cardStrip(s, style.SnapMandatory, 10, 150, style.Start), 400, 200)
	tt.Frame()
	if s.X() != 150 {
		t.Errorf("first shown at 160: at %v, want 150", s.X())
	}
}

func TestSnapAppTakesOver(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(cardStrip(s, style.SnapMandatory, 10, 150, style.Start), 400, 200)
	at := Point{200, 50}
	notch(tt, at, 40, 0)
	tt.Advance(50 * time.Millisecond)
	s.ScrollTo(620, 0, Animation{Duration: 100 * time.Millisecond})
	settle(tt)
	if s.X() != 620 {
		t.Errorf("ScrollTo on the way: at %v, want 620", s.X())
	}
	tt.Scroll(at, 10, 0)
	tt.Advance(snapSettle / 2)
	s.ScrollTo(10, 0)
	settle(tt)
	if s.X() != 10 {
		t.Errorf("set while settling: at %v, want 10", s.X())
	}
}

func TestSnapReducedMotion(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(cardStrip(s, style.SnapMandatory, 10, 150, style.Start), 400, 200)
	tt.SetReduceMotion(true)
	at := Point{200, 50}
	notch(tt, at, 40, 0)
	if s.X() != 150 {
		t.Errorf("a notch: at %v, want 150 at once", s.X())
	}
	tt.Scroll(at, 100, 0)
	tt.Advance(snapSettle)
	tt.Frame()
	if s.X() != 300 {
		t.Errorf("a touchpad settled: at %v, want 300 at once", s.X())
	}
}

func TestSnapScrollbarTrack(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(cardStrip(s, style.SnapMandatory, 10, 150, style.Start), 400, 200)
	tt.MoveTo(Point{200, 100})
	// A press on the track past the thumb goes to the place nearest a
	// page on, 360 DIPs, past where it was.
	tt.Press(Point{390, 196}, 0)
	tt.Release(Point{390, 196})
	settle(tt)
	if s.X() != 300 {
		t.Errorf("a press on the track: at %v, want 300", s.X())
	}
}

func TestSnapOff(t *testing.T) {
	s := NewScrollState()
	tt := NewTester(cardStrip(s, 0, 10, 150, style.Start), 400, 200)
	tt.Scroll(Point{200, 50}, 100, 0)
	settle(tt)
	if s.X() != 100 {
		t.Errorf("without ScrollSnap: at %v, want 100", s.X())
	}
}

func TestSnapList(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(1000), self, func(i int, r ListRow) {
			Box().Style(Style{Height: style.Px(varied(i) * 3), SnapAlign: style.Start})
		}).Style(Style{Padding: style.Pad(0), Grow: 1})
		l.ScrollSnap(style.SnapMandatory)
	}, 300, 400)
	at := Point{100, 100}
	// Through rows not measured before, the touchpad settles at the top
	// of one.
	for range 5 {
		tt.Scroll(at, 0, 333)
	}
	settle(tt)
	// The boxes marking the places, inside the rows' padding.
	marked := func(i int) (Rect, bool) {
		for _, r := range l.v.rows {
			if r.i == i {
				return tt.e.absRect(tt.e.n(r.node).first), true
			}
		}
		return Rect{}, false
	}
	first := -1
	for i := range 1000 {
		if r, ok := marked(i); ok && r.Y >= -0.5 && r.Y < 0.5 {
			first = i
			break
		}
	}
	if first <= 0 {
		t.Fatal("at rest, no row starts at the top")
	}
	// A notch goes on to the next row.
	for i := 1; i <= 3; i++ {
		notch(tt, at, 0, 40)
		settle(tt)
		if r, _ := marked(first + i); r.Y < -0.5 || r.Y > 0.5 {
			t.Errorf("after %d notches, row %d starts at %v, want 0", i, first+i, r.Y)
		}
	}
}
