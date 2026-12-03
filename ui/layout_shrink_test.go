package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// linesOf returns how many lines the text showing s is laid out on.
func linesOf(tt *Tester, s string) int {
	for id, c := range tt.e.tcache {
		if c.l != nil && tt.e.texts[nodeID(id)] == s {
			return len(c.l.Lines)
		}
	}
	return 0
}

// A row too narrow for its children shrinks them no narrower than their
// widest word, as CSS's flex items: a button's label stays whole, a text
// wraps between its words, and what a child at its floor cannot give the
// others give.
func TestRowShrinksToWidestWord(t *testing.T) {
	var button, prose, last Element
	tt := NewTester(func() {
		Row().Style(Style{Width: s(150), Gap: 4, Align: style.Start}).Children(func() {
			button = Button("Pick").Style(Style{Padding: style.Pad(2, 6), MinHeight: style.Px(0)})
			prose = Text("one two three four five six seven eight").Label("prose")
			last = Button("Close").Style(Style{Padding: style.Pad(2, 6), MinHeight: style.Px(0)})
		})
	}, 400, 200)
	tt.Frame()
	if n := linesOf(tt, "Pick"); n != 1 {
		t.Errorf("the button's label is on %d lines: %+v", n, button.Bounds())
	}
	if n := linesOf(tt, "Close"); n != 1 {
		t.Errorf("the last button's label is on %d lines: %+v", n, last.Bounds())
	}
	if n := linesOf(tt, "one two three four five six seven eight"); n < 2 {
		t.Errorf("the text did not wrap: %+v", prose.Bounds())
	}
	b, l := button.Bounds(), last.Bounds()
	if l.X+l.W > 150+0.5 || prose.Bounds().W >= 150 || b.W < 20 {
		t.Errorf("the button %+v, the text %+v, the last %+v in 150 DIPs", b, prose.Bounds(), l)
	}
}

// MinWidth 0 lets a child shrink to nothing, as min-width: 0 in CSS, and
// a text that does not wrap is cut where the row gives it less room.
func TestRowShrinksPastWordWithMinWidth(t *testing.T) {
	var free, nowrap Element
	NewTester(func() {
		Row().Style(Style{Width: s(60)}).Children(func() {
			free = Text("Unbreakable").Style(Style{MinWidth: style.Px(0)})
		})
		Row().Style(Style{Width: s(60)}).Children(func() {
			nowrap = Text("Unbreakable").Style(Style{NoWrap: true})
		})
	}, 400, 200)
	if w := free.Bounds().W; w > 60 {
		t.Errorf("with MinWidth 0, %v wide in a row of 60", w)
	}
	if w := nowrap.Bounds().W; w > 60 {
		t.Errorf("not wrapping, %v wide in a row of 60", w)
	}
}

// A word wider than the row overflows it rather than break, as in CSS.
func TestRowWordWiderThanRow(t *testing.T) {
	var word Element
	tt := NewTester(func() {
		Row().Style(Style{Width: s(30)}).Children(func() {
			word = Text("Unbreakable")
		})
	}, 400, 200)
	if n := linesOf(tt, "Unbreakable"); n != 1 || word.Bounds().W <= 30 {
		t.Errorf("the word is on %d lines, %+v", n, word.Bounds())
	}
}
