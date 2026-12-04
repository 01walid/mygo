package ui

import (
	"slices"
	"testing"
)

// TestSelectableTextSelecting checks Selecting on a Selectable text
// alone: true while the pointer selects, false once it lets go with the
// selection made, and an effect follows it (a container's is
// TestSelectableSelectedTextsAndCopyData).
func TestSelectableTextSelecting(t *testing.T) {
	const s = "Alpha beta\nGamma delta"
	var text Element
	var seen []bool
	tt := NewTester(func() {
		text = Text(s).Selectable()
		Effect(func() { seen = append(seen, text.Selecting()) })
	}, 300, 150)
	from, to := textAt(t, tt, s, 2), textAt(t, tt, s, 14)
	if text.Selecting() {
		t.Fatal("selecting before a press")
	}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(to)
	if !text.Selecting() {
		t.Error("not selecting while dragging")
	}
	tt.ReleaseButton(to, 0)
	if text.Selecting() {
		t.Error("still selecting after the release")
	}
	if got, want := copied(tt), "pha beta\nGam"; got != want {
		t.Errorf("copied %q, want %q", got, want)
	}
	if !slices.Equal(seen, []bool{false, true, false}) {
		t.Errorf("the effect saw %v", seen)
	}
}
