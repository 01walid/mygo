package ui

import (
	"slices"
	"testing"
	"time"
)

// chosenKeys returns the keys of set, sorted.
func chosenKeys(set *Set[int]) []int {
	k := slices.Clone(set.PeekKeys())
	slices.Sort(k)
	return k
}

func TestListDragSelect(t *testing.T) {
	set := NewSet[int]()
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(1000), self, textRow).RowHeight(20).SelectMany(set).DragSelect()
	}, 300, 408) // rows from y 4, 20 high
	at := func(i int) Point { return Point{100, float32(4 + 20*i + 10)} }
	tt.PressButton(at(2), 0, 1)
	if got := chosenKeys(set); !slices.Equal(got, []int{2}) || l.DragSelecting() {
		t.Fatalf("pressed row 2: chose %v, dragging %v", got, l.DragSelecting())
	}
	tt.MoveTo(at(6))
	if got := chosenKeys(set); !slices.Equal(got, []int{2, 3, 4, 5, 6}) || !l.DragSelecting() {
		t.Fatalf("dragged to row 6: chose %v, dragging %v", got, l.DragSelecting())
	}
	// Back: the rows it leaves are no longer chosen; up past the press,
	// the other way.
	tt.MoveTo(at(4))
	if got := chosenKeys(set); !slices.Equal(got, []int{2, 3, 4}) {
		t.Fatalf("back to row 4: chose %v", got)
	}
	tt.MoveTo(at(0))
	if got := chosenKeys(set); !slices.Equal(got, []int{0, 1, 2}) {
		t.Fatalf("up to row 0: chose %v", got)
	}
	tt.ReleaseButton(at(0), 0)
	if l.DragSelecting() {
		t.Fatal("released: still dragging")
	}
	// With Cmd, the rows chosen stay.
	tt.HoldModifiers(Cmd)
	tt.PressButton(at(8), 0, 1)
	tt.MoveTo(at(10))
	tt.ReleaseButton(at(10), 0)
	tt.HoldModifiers(0)
	if got := chosenKeys(set); !slices.Equal(got, []int{0, 1, 2, 8, 9, 10}) {
		t.Fatalf("Cmd-drag 8 to 10: chose %v", got)
	}
	// Held at the bottom, it scrolls, choosing the rows coming, and the
	// row pressed, scrolled away, keeps the drag.
	tt.PressButton(at(5), 0, 1)
	tt.MoveTo(Point{100, 404})
	for range 60 {
		tt.Advance(16 * time.Millisecond)
	}
	first, last := l.Visible()
	if first < 20 {
		t.Fatalf("held at the bottom: rows %d to %d show", first, last)
	}
	got := chosenKeys(set)
	if got[0] != 5 || got[len(got)-1] < last-2 || len(got) != got[len(got)-1]-4 {
		t.Fatalf("held at the bottom, rows to %d in view: chose %d from %d to %d", last, len(got), got[0], got[len(got)-1])
	}
	tt.ReleaseButton(Point{100, 404}, 0)
	stopped, _ := l.Visible()
	tt.Advance(time.Second)
	if f, _ := l.Visible(); f != stopped {
		t.Errorf("released: scrolled on from %d to %d", stopped, f)
	}
}

func TestListDragSelectOff(t *testing.T) {
	// Without DragSelect a drag chooses the row pressed alone.
	set := NewSet[int]()
	tt := NewTester(func() {
		List(ints(100), self, textRow).RowHeight(20).SelectMany(set)
	}, 300, 408)
	tt.Drag(Point{100, 54}, Point{100, 154})
	if got := chosenKeys(set); !slices.Equal(got, []int{2}) {
		t.Errorf("chose %v", got)
	}
}
