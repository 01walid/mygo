package ui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
)

// The style table keeps one copy of each distinct style, telling apart
// styles that differ only in fields its hash leaves out.
func TestStyleTableIntern(t *testing.T) {
	tb := newStyleTable()
	if id := tb.intern(Style{}); id != 0 {
		t.Fatalf("the empty style is id %d, not 0", id)
	}
	hover := &Style{Background: style.RGB(1, 2, 3)}
	styles := []Style{
		{Width: 10},
		{Width: 10, Hover: hover},
		{Width: 10, Pose: style.Pose{SkewX: 10}}, // fields the hash leaves out
		{Width: 10, Pose: style.Pose{SkewX: 20}},
		{Width: 10, Collapse: true},
		{Width: 10, Shadows: &style.Shadows{}},
		{Width: 10, Gradient: &LinearGradient{}},
	}
	ids := map[uint32]bool{}
	for _, s := range styles {
		id := tb.intern(s)
		if ids[id] {
			t.Fatalf("%+v shares id %d with another style", s, id)
		}
		ids[id] = true
		if again := tb.intern(s); again != id {
			t.Fatalf("%+v is id %d, then %d", s, id, again)
		}
		if *tb.get(id) != s {
			t.Fatalf("id %d holds another style", id)
		}
	}
	// Equal styles share an id, as == takes them: +0 and -0 alike.
	negZero := float32(math.Copysign(0, -1))
	if a, b := tb.intern(Style{Gap: 0, Width: 10}), tb.intern(Style{Gap: negZero, Width: 10}); a != b {
		t.Fatalf("+0 and -0 gaps are ids %d and %d", a, b)
	}
	if n := len(tb.list); n != len(styles)+1 {
		t.Fatalf("the table holds %d styles, not %d", n, len(styles)+1)
	}
}
