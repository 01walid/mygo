//go:build darwin && !ios

package e2e

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestAccessDescribedByErrorMessageSearch reads, as VoiceOver does, a
// search field of the app's own described by a hint (AXHelp), invalid,
// and pointing at the element holding its error (AXErrorMessageElements,
// as WebKit's aria-errormessage), which it names only while invalid.
func TestAccessDescribedByErrorMessageSearch(t *testing.T) {
	var frames atomic.Int32
	query := ui.NewSignal("")
	view := func(c *ui.Context) {
		ui.Column(c).Style(ui.Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Gap: 10}).Draw(countFrames(&frames)).Children(func() {
			ui.TextInput(c, query).Label("Find").Access(func(n *platform.AccessNode) { n.States |= platform.AccessSearch })
		})
	}
	w := newWindow(t, mygo.WindowOptions{Title: "Relations", Width: 400, Height: 300, Content: ui.View(view)})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	eventually(t, "the field's AXSubrole", func() bool {
		v, _, _, ok := axAttribute(w, "Find", "AXSubrole")
		return ok && strings.Contains(v, "AXSearchField")
	})
	t.Skip("1.0: needs DescribedBy, Invalid and ErrorMessage (an element naming others to assistive technology)")
}
