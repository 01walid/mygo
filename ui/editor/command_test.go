package editor

import "testing"

// The Edit menu's commands reach the focused editor, as the menu bar
// sends them, and say whether they act for the menu's items.
func TestCodeEditorEditMenu(t *testing.T) {
	ct := newEditorTest(t, "", "[one] two")
	if !ct.tt.Command("cut") {
		t.Fatal("the editor took no Edit command")
	}
	ct.want("| two")
	if !ct.tt.Command("paste") {
		t.Fatal("paste was not taken")
	}
	ct.want("one| two")
	if !ct.tt.Command("undo") {
		t.Fatal("undo was not taken")
	}
	ct.want("| two")
	ct.tt.Command("selectAll")
	ct.want("[ two]")
	ct.tt.SetClipboard("")
	ct.tt.Command("copy")
	if got := ct.tt.Clipboard(); got != " two" {
		t.Fatalf("copied %q", got)
	}
	ed := ct.st.ed
	if !ed.Command("redo", false) {
		t.Fatal("redo is not enabled after an undo")
	}
	if ed.Command("bold", false) || ed.Command("bold", true) {
		t.Fatal("the editor took a command it has none of")
	}
}

// A read-only editor copies and selects, and enables nothing that edits.
func TestCodeEditorEditMenuReadOnly(t *testing.T) {
	ct := newEditorTest(t, "", "[one] two")
	ct.st.ReadOnly = true
	ct.tt.Frame()
	ed := ct.st.ed
	for name, want := range map[string]bool{"copy": true, "selectAll": true, "cut": false, "paste": false, "delete": false, "undo": false} {
		if got := ed.Command(name, false); got != want {
			t.Errorf("%s enabled %v, want %v", name, got, want)
		}
	}
}
