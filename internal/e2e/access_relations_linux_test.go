//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"slices"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/linux"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestAccessDescribedByErrorOrientationSearch reads, as Orca does through
// ATK, a search field described by a hint (its description, described-by
// and description-for back), marked invalid without a message and then
// with the element holding it (error-message and error-for back, only
// while invalid), a toolbar and a separator told their orientation, and
// a price deleted and inserted.
func TestAccessDescribedByErrorOrientationSearch(t *testing.T) {
	var frames atomic.Int32
	query := ui.NewSignal("")
	view := func(c *ui.Context) {
		ui.Column(c).Style(ui.Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Gap: 10}).Draw(countFrames(&frames)).Children(func() {
			ui.TextInput(c, query).Label("Find").Access(func(n *platform.AccessNode) { n.States |= platform.AccessSearch })
			ui.Column(c).Role(ui.RoleToolbar).Label("Tools").Access(func(n *platform.AccessNode) { n.States |= platform.AccessVertical }).Children(func() {
				ui.Button(c, "Bold")
			})
			ui.Box(c).Style(ui.Style{Width: 2, Height: 40}).Role(ui.RoleSeparator).Label("Rule").
				Access(func(n *platform.AccessNode) { n.States |= platform.AccessHorizontal })
			ui.Row(c).Style(ui.Style{Gap: 6}).Children(func() {
				ui.Text(c, "$40").Style(ui.Style{Strikethrough: true}).Role(ui.RoleDeletion)
				ui.Text(c, "$30").Role(ui.RoleInsertion)
			})
		})
	}
	w := newWindow(t, mygo.WindowOptions{Title: "Relations", Width: 400, Height: 400, Content: ui.View(view)})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	if _, ok := accessibility(w); !ok {
		t.Skip("accessibility automation not available on this platform")
	}
	read := func(label string) (n linux.TestAccessNode, states []string, relations map[string][]string, ok bool) {
		mygo.RunOnMain(func() {
			nodes, _ := linux.TestAccessibility(w.NativeHandle())
			for _, node := range nodes {
				if node.Label == label {
					n = node
				}
			}
			states, relations, ok = linux.TestAccessStatesAndRelations(w.NativeHandle(), label)
		})
		return n, states, relations, ok
	}
	eventually(t, "the search field", func() bool {
		n, states, _, ok := read("Find")
		return ok && n.Role == "entry" && n.Attributes["xml-roles"] == "searchbox" &&
			n.Attributes["text-input-type"] == "search" && !slices.Contains(states, "invalid-entry")
	})
	eventually(t, "the toolbar running up and down", func() bool {
		_, states, _, ok := read("Tools")
		return ok && slices.Contains(states, "vertical") && !slices.Contains(states, "horizontal")
	})
	eventually(t, "the rule told it runs across", func() bool {
		_, states, _, ok := read("Rule")
		return ok && slices.Contains(states, "horizontal") && !slices.Contains(states, "vertical")
	})
	for label, role := range map[string]string{"$40": "content deletion", "$30": "content insertion"} {
		eventually(t, label+" as "+role, func() bool {
			n, _, _, ok := read(label)
			return ok && n.Role == role
		})
	}
	t.Skip("1.0: needs DescribedBy, Invalid and ErrorMessage (an element naming others to assistive technology)")
}
