package ui

// truncations are the window's elements telling whether their text is
// cut (Element.Truncated).
type truncations struct {
	list []*truncation
	// moved and shaped are the engine's counts as the list was last
	// looked through: frames that moved no box and shaped no text leave
	// every answer as it was.
	moved  uint32
	shaped int
	first  bool
}

type truncation struct {
	id  nodeID
	gen uint32
	cut *Signal[bool]
}

// Truncated returns whether the element's text was cut with an ellipsis
// in the window's last frame, by MaxLines or a single line too narrow
// for it: false until the element was laid out, and while its text fits.
// On an element without text of its own, as a Button, it tells whether a
// text shown inside it is cut. It changes after the frame that cut the
// text or let it fit, as a tooltip shows the whole text only when it is
// cut:
//
//	name := ui.Text(file.Name).Style(ui.Style{MaxLines: 1})
//	cut := name.Truncated()
//	name.Tooltip(func() string {
//		if cut.Get() {
//			return file.Name
//		}
//		return ""
//	})
func (el Element) Truncated() Reader[bool] {
	sig := NewSignal(false)
	id := el.node()
	if id == 0 {
		return sig
	}
	e := el.c.e
	v, _ := e.truncs.(*truncations)
	if v == nil {
		v = &truncations{}
		e.truncs = v
		e.afterFrame(func() { e.checkTruncated(v) })
	}
	v.list = append(v.list, &truncation{id: id, gen: e.n(id).gen, cut: sig})
	v.first = true
	return sig
}

// checkTruncated tells the elements whether their text is cut, after a
// frame that moved boxes or shaped text.
func (e *engine) checkTruncated(v *truncations) {
	if !v.first && v.moved == e.moved && v.shaped == e.stats.Shaped {
		return
	}
	v.first, v.moved, v.shaped = false, e.moved, e.stats.Shaped
	live := v.list[:0]
	for _, w := range v.list {
		n := e.n(w.id)
		if n.gen != w.gen || n.flags&flagRemoved != 0 {
			continue
		}
		live = append(live, w)
		cut := e.truncatedIn(w.id)
		if cut != w.cut.Peek() {
			e.handle(func() { w.cut.Set(cut) })
		}
	}
	clear(v.list[len(live):])
	v.list = live
}

// truncatedIn reports whether the text of id, or of a text shown inside
// it, was cut in its last layout.
func (e *engine) truncatedIn(id nodeID) bool {
	n := e.n(id)
	if !n.laid || n.flags&flagHidden != 0 {
		return false
	}
	if n.kind == kindText {
		tc := &e.tcache[id]
		return tc.l != nil && tc.l.Truncated
	}
	for c := n.first; c != 0; c = e.n(c).next {
		if e.truncatedIn(c) {
			return true
		}
	}
	return false
}
