package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A list holding a row keeps it where it is as rows above it grow, the
// rows above moving up; scrolled to the top, the top stays.
func TestListHoldRow(t *testing.T) {
	grow := NewSignal[float32](20)
	hold := 8
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(100), self, func(i int, r ListRow) {
			h := func() Style { return Style{Height: style.Px(20)} }
			if i == 5 {
				h = func() Style { return Style{Height: style.Px(grow.Get())} }
			}
			Box().Style(h).Children(func() { Textf("Row %d", i) })
		}).Style(Style{Padding: style.Pad(0)}).HoldRow(func() (int, float32, bool) { return hold, 5, hold >= 0 })
	}, 300, 400)
	r8, _ := rowBox(l, 8)
	r2, _ := rowBox(l, 2)
	grow.Set(60)
	tt.Frame()
	if r, _ := rowBox(l, 8); r.Y != r8.Y+40 {
		t.Fatalf("at the top, row 8 went from %v to %v, want 40 down", r8.Y, r.Y)
	}
	if r, _ := rowBox(l, 2); r.Y != r2.Y {
		t.Fatalf("at the top, row 2 moved from %v to %v", r2.Y, r.Y)
	}
	l.ScrollBy(30)
	tt.Frame()
	r8, _ = rowBox(l, 8)
	r6, _ := rowBox(l, 6)
	grow.Set(100)
	tt.Frame()
	if r, _ := rowBox(l, 8); r.Y != r8.Y {
		t.Fatalf("row 8, held, went from %v to %v", r8.Y, r.Y)
	}
	if r, _ := rowBox(l, 6); r.Y != r6.Y {
		t.Fatalf("row 6, between, went from %v to %v", r6.Y, r.Y)
	}
	// Holding none, the first row in view stays.
	hold = -1
	tt.Frame()
	first, _ := l.Visible()
	rf, _ := rowBox(l, first)
	grow.Set(60)
	tt.Frame()
	if r, _ := rowBox(l, first); r.Y != rf.Y {
		t.Fatalf("holding none, row %d went from %v to %v", first, rf.Y, r.Y)
	}
}
