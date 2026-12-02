package ui

import "time"

// What widgets of their own use, as the code editor of package
// ui/editor: an element that places its children itself, as a virtual
// list does its rows, the wheel, the pointer moving over an element, the
// timers and the clipboard.

// Placer places the children of an element itself, as a code editor its
// lines: Place puts each where it goes, made as they come into view and
// removed as they leave it, while the elements around it lay out as they
// do. It is a virtual container (virtual.go): Element.Relayout has it
// place its children again, without laying anything else out.
type Placer interface {
	// ContentSize returns the size of what the element holds, which an
	// element sized by its content (Auto) takes, without placing it.
	ContentSize() (w, h float32)
	// Place places the element's children in its content box, w×h, with
	// Element.Place, after its size changed or Relayout asked for it. It
	// may make children and remove them as it goes.
	Place(w, h float32)
}

// placer is a Placer as the engine's virtual layout.
type placer struct {
	e  *engine
	id nodeID
	p  Placer
	// h is the height of the content as last measured.
	h float32
}

func (pl *placer) contentSize() (float32, float32) {
	w, h := pl.p.ContentSize()
	pl.h = h
	return w, h
}

func (pl *placer) layout(full bool) {
	e := pl.e
	n := e.n(pl.id)
	st := e.style(pl.id)
	l, t, r, b := st.edges()
	saved := e.windowing
	e.windowing = pl.id
	defer func() { e.windowing = saved }()
	// Cleared first: what Place asks for again (Relayout) is placed in
	// another round of the frame's layout.
	n.dirty &^= dirtyWindow
	w, h := max(n.w-l-r, 0), max(n.h-t-b, 0)
	handle(func() { pl.p.Place(w, h) })
	// An element as high as its content lays out again when placing it
	// changed its height.
	if n = e.n(pl.id); n.mpass != 0 {
		if _, fixed := e.style(pl.id).Height.resolve(n.maxH); !fixed {
			if _, ch := pl.p.ContentSize(); ch != pl.h {
				e.mark(pl.id, dirtyLayout)
			}
		}
	}
}

func (pl *placer) reveal(y, h float32)              {}
func (pl *placer) bar() (float64, float64, float64) { return 0, 0, 0 }

// Placer has p place the element's children (see Placer).
func (el Element) Placer(p Placer) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		e.n(id).flags |= flagVirtual
		e.x(id).virt = &placer{e: e, id: id, p: p}
		e.mark(id, dirtyLayout|dirtyPaint)
	}
	return el
}

// Relayout has an element with a Placer place its children again in the
// next frame, and paint, without laying out what is around it: as it
// scrolls, or what it shows changes.
func (el Element) Relayout() {
	if id := el.node(); id != 0 {
		el.c.e.mark(id, dirtyWindow|dirtyPaint|dirtyAccess)
	}
}

// Place puts the element at (x, y) in its parent's content box, w×h, and
// lays out what is inside it: from a Placer's Place. An element that only
// moves by whole device pixels replays what it painted, translated.
func (el Element) Place(x, y, w, h float32) {
	if id := el.node(); id != 0 {
		e := el.c.e
		pst := e.style(e.n(id).parent)
		l, t, _, _ := pst.edges()
		e.place(id, l+x, t+y)
		e.arrange(id, w, h)
	}
}

// Measure returns the size the element takes within maxW×maxH, as its
// parent's layout would measure it: for a Placer sizing what it places.
// Pass a large size, as 1e30, for unbounded.
func (el Element) Measure(maxW, maxH float32) (w, h float32) {
	if id := el.node(); id != 0 {
		return el.c.e.measure(id, min(maxW, inf), min(maxH, inf))
	}
	return 0, 0
}

// Remove takes the element and what is inside it out of the window, as a
// Placer does with the children leaving its view. Its Elements no longer
// do anything; what its children closures made with bindings is
// disposed with it when it was made in a Show, For or Dynamic.
func (el Element) Remove() {
	if id := el.node(); id != 0 {
		el.c.e.remove(id)
	}
}

// OnScroll runs fn with the wheel and trackpad scrolling over the
// element, in DIPs, before the scroll containers around it: fn reports
// whether it scrolled, and the containers scroll when it did not, as
// at its ends.
func (el Element) OnScroll(fn func(dx, dy float32) bool) Element {
	if id := el.node(); id != 0 {
		el.c.e.x(id).onScroll = fn
	}
	return el
}

// OnPointerMove runs fn as the pointer moves over the element without a
// press (OnPointer hears moves while pressed), and shows the cursor fn
// returns there: 0 for the one the element's style gives.
func (el Element) OnPointerMove(fn func(PointerEvent) Cursor) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		e.x(id).onMove = fn
		e.n(id).flags |= flagHovers
	}
	return el
}

// After runs fn on the main thread once d has passed, as an event
// handler: its changes are batched and untracked. It returns a function
// cancelling it. In a Tester, d passes as its clock advances.
func (c *Context) After(d time.Duration, fn func()) (cancel func()) {
	return c.e.schedule(d, fn)
}

// ReadClipboard returns the text on the system clipboard.
func (c *Context) ReadClipboard() string {
	if cb := c.e.host.clipboard(); cb != nil {
		return cb.ReadText()
	}
	return ""
}

// WriteClipboard puts s on the system clipboard.
func (c *Context) WriteClipboard(s string) {
	if cb := c.e.host.clipboard(); cb != nil {
		cb.WriteText(s)
	}
}

// Modifiers returns the modifier keys held, as of the last input event.
func (c *Context) Modifiers() Modifiers { return c.e.mods }
