package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// setInsets keeps the view out from under what covers the window's edges,
// as a phone's bars, cutout and keyboard: the root lays its children out
// inside them, its background under them. As the keyboard comes up, the
// input with the focus scrolls into view.
func (e *engine) setInsets(in platform.Insets) {
	if in == e.insets {
		return
	}
	if in.Bottom > e.insets.Bottom && e.focused != 0 && e.n(e.focused).flags&flagTextInput != 0 {
		e.revealFocus = true
	}
	e.insets = in
	st := *e.styles.get(e.n(e.root).base)
	st.Padding = style.Pad(float32(in.Top), float32(in.Right), float32(in.Bottom), float32(in.Left))
	b := e.styles.intern(st)
	e.n(e.root).base = b
	e.setStyle(e.root, b)
	e.moved++
}
