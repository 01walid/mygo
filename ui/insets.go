package ui

import "github.com/egoist/mygo/internal/platform"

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
	st.Padding = Edges{float32(in.Top), float32(in.Right), float32(in.Bottom), float32(in.Left), true}
	b := e.styles.intern(st)
	e.n(e.root).base = b
	e.setStyle(e.root, b)
	e.moved++
}
