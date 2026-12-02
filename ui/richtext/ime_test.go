package richtext

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Input methods read the caret's paragraph and the selection in it, and
// the caret's box in the window.
func TestTextInputState(t *testing.T) {
	doc := NewDocument(NewText("first\nsecond line"))
	tt, _ := richTester(t, doc)
	doc.SetSelection(9, 12)
	tt.Frame()
	s := tt.TextInputState()
	if !s.Active || s.Text != "second line" || s.Start != 3 || s.End != 6 || !s.Traits.Multiline {
		t.Fatalf("state %+v", s)
	}
	doc.SetSelection(6, 6)
	tt.Frame()
	at := tt.TextInputState().Caret
	doc.SetSelection(11, 11)
	tt.Frame()
	if c := tt.TextInputState().Caret; c.X <= at.X || c.Y != at.Y || c.H <= 0 {
		t.Fatalf("caret at 11 %+v, at 6 %+v", c, at)
	}
}

// What an input method composes shows at the caret, without being in the
// text, and goes in as one edit when committed: replacing a range of the
// paragraph it read, as accents do.
func TestComposition(t *testing.T) {
	doc := NewDocument(NewText("ab"))
	tt, _ := richTester(t, doc)
	doc.SetSelection(1, 1)
	tt.Frame()
	tt.Compose("ni", 2)
	if got := doc.Text().String(); got != "ab" {
		t.Fatalf("composing changed the text to %q", got)
	}
	before := tt.TextInputState().Caret
	tt.Compose("nihao", 5)
	if after := tt.TextInputState().Caret; after.X <= before.X {
		t.Fatalf("the caret stays at %v as more is composed (%v)", after.X, before.X)
	}
	tt.Type("你好")
	if got := doc.Text().String(); got != "a你好b" {
		t.Fatalf("committed %q", got)
	}
	if _, c := doc.Selection(); c != 3 {
		t.Fatalf("caret at %d", c)
	}
	// A composition the focus leaving drops.
	tt.Compose("x", 1)
	tt.Key(0, ui.KeyEscape)
	if got := doc.Text().String(); got != "a你好b" {
		t.Fatalf("a dropped composition left %q", got)
	}
}
