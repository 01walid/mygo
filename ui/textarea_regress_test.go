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
