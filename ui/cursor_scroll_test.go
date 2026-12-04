package ui

import (
	"testing"

	sty "github.com/egoist/mygo/style"
)

// A cursor set on a container shows over what is inside it, but where
// an element sets its own. (Before 1.0 what takes clicks showed the arrow
// too; in 1.0 an unset cursor shows its parent's, and CursorDefault sets
// the arrow: TestCursorDefaultOverridesAncestor.)
func TestCursorStopsAtClickable(t *testing.T) {
	tt := NewTester(func() {
		Row().Style(Style{Width: sty.Fill, Height: sty.Fill, Gap: 10, Padding: sty.Pad(10), Cursor: sty.CursorText}).Children(func() {
			Text("inherits").Label("inherits")
			ButtonBase().Label("button").Style(Style{Width: 30, Height: 30}).Children(func() { Text("+") })
			ButtonBase().Label("pointer").Style(Style{Width: 30, Height: 30, Cursor: sty.CursorPointer})
		})
	}, 200, 60)
	for _, want := range []struct {
		name   string
		cursor sty.Cursor
	}{{"inherits", sty.CursorText}, {"button", sty.CursorText}, {"+", sty.CursorText}, {"pointer", sty.CursorPointer}} {
		r := box(t, tt, want.name)
		if tt.MoveTo(r.Center()); tt.Cursor() != want.cursor {
			t.Errorf("the pointer is %v over %q, want %v", tt.Cursor(), want.name, want.cursor)
		}
	}
}

// Debug outlines an element, and CursorNone hides the pointer.
func TestDebugAndCursors(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(Style{Width: sty.Fill, Height: sty.Fill}).Debug().Children(func() {
			cellBox("box", Style{Width: 40, Height: 40, Margin: sty.Pad(10), Padding: sty.Pad(5), Cursor: sty.CursorNone})
		})
	}, 100, 100)
	r := box(t, tt, "box")
	tt.MoveTo(Point{r.X + 20, r.Y + 20})
	if tt.Cursor() != sty.CursorNone {
		t.Errorf("cursor %v over an element hiding it", tt.Cursor())
	}
	if c := tt.Image().RGBAAt(int(r.X), int(r.Y+20)); c.B < 150 {
		t.Errorf("no outline on the box's edge: %v", c)
	}
}

// A container scrolling both ways takes the wheel on both axes, and its
// horizontal thumb dragged to its end shows the content's.
func TestScrollBoth(t *testing.T) {
	s := NewScrollState()
	var sc Element
	tt := NewTester(func() {
		sc = Box().TrackScroll(s).Style(Style{Width: 100, Height: 100, Overflow: sty.ScrollBoth}).Children(func() {
			Box().Style(Style{Width: 400, Height: 300, NoShrink: true})
		})
	}, 200, 200)
	tt.Scroll(Point{50, 50}, 30, 40)
	if s.X() != 30 || s.Y() != 40 {
		t.Fatalf("scrolled to %v, %v", s.X(), s.Y())
	}
	tt.MoveTo(Point{50, 50})
	g := tt.e.barGeometry(sc.node(), tt.e.absRect(sc.node()))
	if !g.horizontal || !g.vertical {
		t.Fatalf("scroll bars %+v", g)
	}
	x, y := g.h.X+g.h.W/2, g.h.Y+g.h.H/2
	tt.Press(Point{x, y}, 0)
	tt.MoveTo(Point{x + 200, y})
	tt.Release(Point{x + 200, y})
	if s.X() != 300 || s.Y() != 40 {
		t.Errorf("dragging the horizontal thumb scrolled to %v, %v", s.X(), s.Y())
	}
}

// Content that no longer reaches as far shows from where it still
// reaches: the frame after it shrinks shows it from the top.
func TestScrollContentShrinks(t *testing.T) {
	long := NewSignal(true)
	tt := NewTester(func() {
		Column().Style(Style{Width: sty.Fill, Height: sty.Fill}).Children(func() {
			Button("Switch").OnClick(func() { long.Set(!long.Peek()) })
			ScrollView().Style(Style{Grow: 1}).Children(func() {
				cellBox("top", Style{Height: 20, NoShrink: true})
				Show(long, func() { Box().Style(Style{Height: 1000, NoShrink: true}) })
			})
		})
	}, 200, 200)
	start := box(t, tt, "top").Y
	tt.Scroll(Point{100, 150}, 0, 2000)
	if box(t, tt, "top").Y >= 0 {
		t.Fatalf("scrolled to the end, the top is at %v", box(t, tt, "top").Y)
	}
	tt.Click("Switch")
	if y := box(t, tt, "top").Y; y != start {
		t.Errorf("the short content starts at %v, not %v", y, start)
	}
}

// Over a scroll bar, and while its thumb drags, the pointer is the
// arrow, whatever the content under it sets; let go, it shows what it is
// over again.
func TestScrollbarCursor(t *testing.T) {
	s := NewScrollState()
	var sc Element
	tt := NewTester(func() {
		Row().Children(func() {
			sc = ScrollView().TrackScroll(s).Style(Style{Width: 100, Height: 200}).Children(func() {
				Box().Style(Style{Width: 100, Height: 800, NoShrink: true, Cursor: sty.CursorText})
			})
			Box().Style(Style{Width: 100, Height: 200, Cursor: sty.CursorPointer})
		})
	}, 200, 200)
	tt.MoveTo(Point{50, 100})
	if tt.Cursor() != sty.CursorText {
		t.Fatalf("the pointer is %v over the text", tt.Cursor())
	}
	g := tt.e.barGeometry(sc.node(), tt.e.absRect(sc.node()))
	if tt.MoveTo(Point{g.vTrack.X + 1, g.vTrack.Y + g.vTrack.H - 5}); tt.Cursor() != sty.CursorDefault {
		t.Errorf("the pointer is %v over the track", tt.Cursor())
	}
	x, y := g.v.X+g.v.W/2, g.v.Y+g.v.H/2
	if tt.MoveTo(Point{x, y}); tt.Cursor() != sty.CursorDefault {
		t.Errorf("the pointer is %v over the thumb", tt.Cursor())
	}
	tt.Press(Point{x, y}, 0)
	if tt.Cursor() != sty.CursorDefault {
		t.Errorf("the pointer is %v pressing the thumb", tt.Cursor())
	}
	tt.MoveTo(Point{50, y + 20})
	if tt.Cursor() != sty.CursorDefault {
		t.Errorf("the pointer is %v dragging the thumb over the text", tt.Cursor())
	}
	tt.MoveTo(Point{150, y + 40})
	if tt.Cursor() != sty.CursorDefault {
		t.Errorf("the pointer is %v dragging the thumb out of the container", tt.Cursor())
	}
	if s.Y() <= 0 {
		t.Errorf("dragging the thumb scrolled to %v", s.Y())
	}
	tt.Release(Point{150, y + 40})
	if tt.Cursor() != sty.CursorPointer {
		t.Errorf("the pointer is %v after the drag, over a box setting the pointer", tt.Cursor())
	}
	if tt.MoveTo(Point{50, 100}); tt.Cursor() != sty.CursorText {
		t.Errorf("the pointer is %v back over the text", tt.Cursor())
	}
}

// ScrollbarInsets keep the track off the container's edges: a press
// there does not page, and the thumb dragged to the track's end shows the
// content's.
func TestScrollbarInsets(t *testing.T) {
	s := NewScrollState()
	var sc Element
	tt := NewTester(func() {
		sc = ScrollView().TrackScroll(s).Style(Style{Width: 100, Height: 200}).ScrollbarInsets(sty.Pad(50, 4, 10, 0)).Children(func() {
			Box().Style(Style{Width: 100, Height: 800, NoShrink: true})
		})
	}, 200, 200)
	tt.MoveTo(Point{50, 100})
	g := tt.e.barGeometry(sc.node(), tt.e.absRect(sc.node()))
	if g.vTrack.Y != 50 || g.vTrack.Y+g.vTrack.H != 190 || g.vTrack.X+g.vTrack.W != 96 {
		t.Fatalf("the track is %+v", g.vTrack)
	}
	tt.Press(Point{93, 20}, 0)
	tt.Release(Point{93, 20})
	if s.Y() != 0 {
		t.Errorf("a press above the track scrolled to %v", s.Y())
	}
	x, y := g.v.X+g.v.W/2, g.v.Y+g.v.H/2
	tt.Press(Point{x, y}, 0)
	tt.MoveTo(Point{x, y + 200})
	tt.Release(Point{x, y + 200})
	if s.Y() != 600 {
		t.Errorf("dragging the thumb scrolled to %v", s.Y())
	}
}
