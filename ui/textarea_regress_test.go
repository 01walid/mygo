package ui

import (
	"strings"
	"testing"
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
