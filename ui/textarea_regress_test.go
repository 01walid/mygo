package ui

import (
	"strings"
	"testing"
	"time"
)

// TestTextAreaKeepsViewOnAppText checks that a text the app sets, as a
// log growing, leaves the view where the wheel put it.
func TestTextAreaKeepsViewOnAppText(t *testing.T) {
	v := NewSignal(strings.Repeat("a line of the log\n", 2000))
	tt := NewTester(func() {
		TextArea(v).Label("area").Style(Style{Grow: 1}).AutoFocus()
	}, 400, 300)
	ed := editOf(t, tt, "area")
	tt.Key(Ctrl, KeyHome)
	tt.Scroll(Point{100, 100}, 0, 5000)
	at := ed.scrollY
	if at == 0 {
		t.Fatal("the wheel scrolled nothing")
	}
	v.Set(v.Peek() + "another line\n")
	tt.Frame()
	if y := ed.scrollY; y != at {
		t.Errorf("the view went from %v to %v", at, y)
	}
}

// An input without the focus shows the start of a text too long for it;
// with the focus, the caret's end.
func TestInputShowsItsStartUnfocused(t *testing.T) {
	long := NewSignal(strings.Repeat("abc ", 60))
	tt := NewTester(func() {
		Column().Children(func() {
			TextInput(long).Label("Long").Style(Style{Width: 120})
			TextInput(NewSignal("")).Label("Other").Style(Style{Width: 120})
		})
	}, 300, 80)
	ed := editOf(t, tt, "Long")
	if ed.scrollX != 0 {
		t.Errorf("the input without the focus is scrolled %v to its caret at the end", ed.scrollX)
	}
	tt.Focus("Long")
	tt.Key(0, KeyEnd)
	if ed.scrollX == 0 {
		t.Error("the focused input keeps its start, not its caret, in view")
	}
	tt.Key(0, KeyTab)
	if ed.scrollX != 0 {
		t.Errorf("the input the focus left stays scrolled %v", ed.scrollX)
	}
}

// TestTextAreaAppTextWhileDragging checks a drag that goes on as the app
// replaces the text with one of fewer paragraphs, as a chat's input
// cleared while the pointer is still down, from a value or a TextBuffer.
func TestTextAreaAppTextWhileDragging(t *testing.T) {
	long := strings.Repeat("a line of the text area\n", 30)
	for _, buffer := range []bool{false, true} {
		v, buf := NewSignal(long), NewTextBuffer(long)
		set := func(s string) {
			if buffer {
				buf.Set(s)
			} else {
				v.Set(s)
			}
		}
		tt := NewTester(func() {
			if buffer {
				TextAreaBuffer(buf).Label("area").Style(Style{Grow: 1})
			} else {
				TextArea(v).Label("area").Style(Style{Grow: 1})
			}
		}, 300, 200)
		ed := editOf(t, tt, "area")
		tt.Press(Point{100, 150}, 0) // far below the first paragraph
		tt.MoveTo(Point{120, 160})
		set("one line")
		tt.MoveTo(Point{130, 170})
		tt.Release(Point{130, 170})
		if got := ed.whole(); got != "one line" || ed.caret > ed.n() || ed.anchor > ed.n() {
			t.Errorf("buffer %v: the area holds %q, selected %d to %d", buffer, got, ed.anchor, ed.caret)
		}
		// A longer text again, while another drag goes on.
		tt.Advance(time.Second)
		tt.Press(Point{100, 10}, 0)
		set(long)
		tt.MoveTo(Point{120, 150})
		tt.Release(Point{120, 150})
		if got := ed.whole(); got != long || ed.caret == 0 {
			t.Errorf("buffer %v: after a longer text, the area holds %d bytes, the caret at %d", buffer, len(got), ed.caret)
		}
	}
}
