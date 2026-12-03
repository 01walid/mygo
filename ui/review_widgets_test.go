package ui

import "testing"

// Typing that swaps the options for as many others highlights the first
// of the new ones, which Enter chooses.
func TestComboboxSameCountFilter(t *testing.T) {
	sel := NewSignal("")
	opts := []string{"ax", "ay", "az", "bx", "by", "bz"}
	tt := NewTester(func() {
		Combobox(sel, opts).Label("Pick")
	}, 400, 400)
	tt.Focus("Pick")
	tt.Type("a")
	tt.Frame()
	tt.Key(Cmd, KeyA)
	tt.Type("b")
	tt.Frame()
	tt.Key(0, KeyEnter)
	if sel.Peek() != "bx" {
		t.Errorf("Enter chose %q, want bx", sel.Peek())
	}
}
