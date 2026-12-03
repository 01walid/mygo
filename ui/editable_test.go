package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

func TestEditableText(t *testing.T) {
	title := NewSignal("Untitled.md")
	changes := 0
	tt := NewTester(func() {
		Column().Style(Style{Padding: style.Pad(10), Gap: 8, Align: style.Start}).Children(func() {
			EditableText(title)
			Button("Other")
		})
		Watch(title.Get, func(_, _ string) { changes++ })
	}, 400, 300)
	changes = 0
	r, _ := tt.Find("Untitled.md")
	shown := tt.e.absRect(tt.e.n(tt.find("Untitled.md")).parent)
	tt.ClickCount(Point{r.X + 5, r.Y + 5}, 2)
	ed := editOfFocus(tt)
	if ed == nil {
		t.Fatal("a double click shows no input with the focus")
	}
	if a, b := ed.sel(); a != 0 || b != 8 {
		t.Fatalf("a double click selected %d to %d, not the name before .md", a, b)
	}
	if in := tt.e.absRect(ed.id); in.H != shown.H || in.Y != shown.Y || in.X != shown.X {
		t.Errorf("the input is at %+v, the text's box at %+v", in, shown)
	}
	tt.Type("Notes")
	if title.Peek() != "Untitled.md" {
		t.Fatalf("typing set the value: %q", title.Peek())
	}
	tt.Key(0, KeyTab)
	if title.Peek() != "Notes.md" || changes != 1 || tt.HasText("Untitled.md") {
		t.Fatalf("after Tab: %q (%d)", title.Peek(), changes)
	}
	if !tt.Focused("Other") {
		t.Error("Tab from the input did not go on to Other")
	}
	tt.Key(Shift, KeyTab)
	tt.Key(0, KeyEnter)
	tt.Key(Cmd, KeyA)
	tt.Type("Plan")
	before := tt.Stats()
	tt.Key(0, KeyEnter)
	if title.Peek() != "Plan" || !tt.HasText("Plan") {
		t.Errorf("after Enter: %q", title.Peek())
	}
	if d := diff(tt.Stats(), before); d.Made > 3 {
		t.Errorf("ending an edit: %+v", d)
	}
	// Escape goes back, and the focus with it.
	tt.Key(0, KeyEnter)
	tt.Type("Nope")
	tt.Key(0, KeyEscape)
	if title.Peek() != "Plan" || !tt.HasText("Plan") || editOfFocus(tt) != nil {
		t.Errorf("after Escape: %q", title.Peek())
	}
	tt.Key(0, KeyEnter)
	if editOfFocus(tt) == nil {
		t.Error("Escape did not give the focus back to the text")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// editOfFocus returns the editor that has the focus, nil for none.
func editOfFocus(tt *Tester) *textEdit {
	ed, _ := tt.e.editor().(*textEdit)
	return ed
}
