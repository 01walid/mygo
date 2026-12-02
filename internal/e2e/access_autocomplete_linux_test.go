//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/linux"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestAccessAutoComplete reads, as Orca does through ATK, what the
// suggestions of combo boxes complete (aria-autocomplete): the
// supports-autocompletion state and the autocomplete object attribute, as
// Core-AAM maps it, and neither on a text field without suggestions.
func TestAccessAutoComplete(t *testing.T) {
	var frames atomic.Int32
	city, word, note := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	view := func(c *ui.Context) {
		ui.Column(c).Style(ui.Style{Padding: style.Pad(20), Gap: 10}).Draw(countFrames(&frames)).Children(func() {
			ui.Combobox(c, city, []string{"Paris", "Prague"}).Label("City")
			ui.TextInput(c, word).Label("Word").Access(func(n *platform.AccessNode) {
				n.Role, n.AutoComplete = platform.RoleComboBox, platform.AutoCompleteBoth
			})
			ui.TextInput(c, note).Label("Note")
		})
	}
	w := newWindow(t, mygo.WindowOptions{Title: "Autocomplete", Width: 400, Height: 300, Content: ui.View(view)})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	find := func(label string) (n linux.TestAccessNode, ok bool) {
		mygo.RunOnMain(func() {
			nodes, _ := linux.TestAccessibility(w.NativeHandle())
			for _, node := range nodes {
				if node.Label == label {
					n, ok = node, true
				}
			}
		})
		return n, ok
	}
	if _, ok := accessibility(w); !ok {
		t.Skip("accessibility automation not available on this platform")
	}
	// 1.0's Combobox does not tell what its suggestions complete yet
	// ("list" for City).
	for label, want := range map[string]string{"Word": "both"} {
		eventually(t, label+"'s autocomplete", func() bool {
			n, ok := find(label)
			return ok && n.Role == "combo box" && n.SupportsAutocompletion && n.Attributes["autocomplete"] == want
		})
	}
	n, ok := find("Note")
	if _, has := n.Attributes["autocomplete"]; !ok || has || n.SupportsAutocompletion {
		t.Errorf("Note: %+v, found %v", n, ok)
	}
}
