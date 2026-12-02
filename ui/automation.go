//go:build !mygo_noinspector

package ui

import (
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/surface"
)

// automate hands the window's content to plugins/automation, when the app
// links it and MYGO_AUTOMATION asks for it (surface.Automate). Production
// builds leave it out, as they do the inspector.
func (h *windowHost) automate() {
	if a := surface.Automate; a != nil {
		a(h.conn, automated{h})
	}
}

// automated is a window's content as plugins/automation reads it.
type automated struct{ h *windowHost }

// AutomationTree returns what assistive technology reads of the last
// frame, and the keys of the rows of For and the collections, by element.
func (a automated) AutomationTree() (*platform.AccessTree, map[uint64]any) {
	e := a.h.e
	keys := map[uint64]any{}
	if e.closed {
		return &platform.AccessTree{}, keys
	}
	for id, x := range e.ext {
		if x != nil && x.key != nil && e.nodes[id].flags&flagRemoved == 0 {
			keys[uint64(id)] = x.key
		}
	}
	return e.accessTree(), keys
}

// FramePending reports whether the content asked for a frame that has not
// come, as after input and while something changes.
func (a automated) FramePending() bool {
	h := a.h
	return !h.detached && (h.e.asked || h.unshown)
}

// Settle builds at once the frame the content waits to build, whose
// surface may draw none before the window shows: the view takes the input
// plugins/automation gave it, and the plugin reads and captures what the
// window shows now. The surface presents the frame when it next draws.
func (a automated) Settle() {
	h := a.h
	if !h.detached && !h.e.inFrame && h.e.asked {
		h.size()
		h.e.frame(time.Now())
	}
}
