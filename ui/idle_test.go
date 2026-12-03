package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestIdleFrameDoesNothing: a frame asked for with nothing changed lays
// out, paints and presents nothing, and asks for no next one; with a
// screen reader, it tells no tree either, until something it reads
// changes.
func TestIdleFrameDoesNothing(t *testing.T) {
	label := NewSignal("a")
	tt := NewTester(func() {
		Column().Style(Style{Height: style.Fill}).Children(func() {
			Text(label)
			Button("Go")
			Box().Style(Style{Height: style.Px(40), Overflow: style.Scroll}).Children(func() {
				for range 10 {
					Text("row")
				}
			})
		})
	}, 300, 200)
	tt.Frame()
	before := tt.Stats()
	tt.Frame()
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Frames != 0 || d.Painted != 0 || d.Reused != 0 {
		t.Errorf("idle frames worked: %+v", d)
	}
	if tt.FrameRequested() {
		t.Error("an idle frame asked for another")
	}
	label.Set("b")
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Frames != 1 {
		t.Errorf("a change made %d frames, want 1", d.Frames)
	}
	if tt.FrameRequested() {
		t.Error("the frame of a change asked for another")
	}

	tt.UseScreenReader()
	tt.Frame()
	told := tt.h.access
	if told == nil {
		t.Fatal("no tree told to the screen reader")
	}
	before = tt.Stats()
	tt.Frame()
	if tt.h.access != told || tt.Stats().Frames != before.Frames {
		t.Error("an idle frame told the tree again")
	}
	// A change only assistive technology reads tells the tree, and lays
	// out and paints nothing.
	tt.e.mark(tt.e.root, dirtyAccess)
	if !tt.FrameRequested() {
		t.Error("a change of what assistive technology reads asked for no frame")
	}
	tt.Frame()
	if tt.h.access == told {
		t.Error("a change of what assistive technology reads told no tree")
	}
	if d := diff(tt.Stats(), before); d.Frames != 0 {
		t.Errorf("a change of what assistive technology reads laid out and painted: %+v", d)
	}
	// Text changing tells the tree, in the frame that paints it.
	told = tt.h.access
	label.Set("c")
	tt.Frame()
	if tt.h.access == told {
		t.Error("a text changed told no tree")
	}
}

// TestFrameAsksAfterWindowMark: a virtual container marked to place its
// rows again during a frame (dirtyWindow alone) has the frame ask for the
// next.
func TestFrameAsksAfterWindowMark(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(NewSignalFunc(ints(100), nil), self, textRow).RowHeight(20)
	}, 300, 200)
	tt.Frame()
	once := true
	tt.e.afterFrame(func() {
		if once {
			once = false
			tt.e.mark(l.id, dirtyWindow)
		}
	})
	tt.e.mark(tt.e.root, dirtyPaint)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("a frame leaving a list to place its rows asked for no next")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("the frame placing the rows asked for another")
	}
}

// A container's restyle changing its font and its visibility at once
// tells assistive technology, as each alone does.
func TestRestyleFontAndInvisibleTellsAccess(t *testing.T) {
	hide := NewSignal(false)
	tt := NewTester(func() {
		Box().Style(func() Style {
			if hide.Get() {
				return Style{FontSize: 20, Invisible: true}
			}
			return Style{}
		}).Children(func() { Text("inside") })
	}, 200, 100)
	tt.Frame()
	if tt.e.accessDirty {
		t.Fatal("what assistive technology reads stays changed after a frame")
	}
	hide.Set(true)
	if !tt.e.accessDirty {
		t.Error("hiding a container as its font changed told assistive technology nothing")
	}
}
