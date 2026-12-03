package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// The links of a RichText are reached as Links are: Tab and Shift+Tab
// stop at each, which shows the focus ring around its words, and Enter
// or Space opens it; assistive technology reads each as a link inside
// the text, and presses or focuses it.

// linkNodeID marks the IDs of the nodes standing for the links of a
// RichText in the tree of assistive technology: the text's node, and the
// link's run above it.
const linkNodeID = 1 << 61

// spanLinkAction does what assistive technology asks of a link of a
// RichText, set as a RichText first has links: apps without them link
// none of it.
var spanLinkAction func(e *engine, ev platform.SurfaceEvent)

// isLink reports whether run k is a link.
func (tn *textNode) isLink(k int) bool {
	sp := &tn.spans[k]
	return sp.Link != "" || sp.OnClick != nil
}

// nextLink returns the link after run k, or before it (back), -1 for
// none.
func (tn *textNode) nextLink(k int, back bool) int {
	step := 1
	if back {
		step = -1
	}
	for k += step; k >= 0 && k < len(tn.spans); k += step {
		if tn.isLink(k) {
			return k
		}
	}
	return -1
}

// takeLinks has the text's links take the keyboard and assistive
// technology's requests, as setSpans finds it has links.
func (tn *textNode) takeLinks() {
	e := tn.e
	e.n(tn.id).flags |= flagFocusable
	x := e.x(tn.id)
	if x.onKey == nil {
		x.onKey = tn.key
	}
	x.onTabIn = func(back bool) {
		if back {
			tn.focusLink(tn.nextLink(len(tn.spans), true))
		} else {
			tn.focusLink(tn.nextLink(-1, false))
		}
	}
	x.accessIn = tn.accessLinks
	spanLinkAction = linkAction
}

// focusLink puts the keyboard's focus on link k of the text.
func (tn *textNode) focusLink(k int) {
	if k != tn.fl {
		tn.fl = k
		tn.e.mark(tn.id, dirtyPaint|dirtyAccess)
		if tn.tips != nil && tn.e.tips != nil {
			tn.e.tips.update()
		}
	}
}

// linkKey moves the focus from link to link with Tab, and opens the
// link with the focus with Enter or Space.
func (tn *textNode) linkKey(k KeyEvent) bool {
	if tn.fl < 0 || tn.fl >= len(tn.spans) {
		return false
	}
	switch {
	case k.Key == KeyTab && k.Mods&^Shift == 0:
		next := tn.nextLink(tn.fl, k.Mods&Shift != 0)
		if next < 0 {
			return false // on to the element after the text
		}
		tn.focusLink(next)
		tn.e.focusVisible = true
		return true
	case (k.Key == KeyEnter || k.Key == KeySpace) && k.Mods == 0:
		tn.open(tn.fl)
		return true
	}
	return false
}

// open opens link k: runs its OnClick, or opens its URL.
func (tn *textNode) open(k int) {
	sp := tn.spans[k]
	if sp.OnClick != nil {
		sp.OnClick()
	} else {
		tn.e.openURL(sp.Link)
	}
}

// ownRing reports whether the text paints the focus ring itself: around
// the words of the link with the focus.
func (tn *textNode) ownRing() bool { return tn.links }

// paintRing rings the words of the link with the focus, on each line
// they take, while the keyboard gave it.
func (tn *textNode) paintRing(p *Painter, x, y float32) {
	e := tn.e
	if !tn.links || e.focused != tn.id || !e.focusVisible || tn.fl < 0 || tn.fl >= len(tn.spans) {
		return
	}
	l, _, _ := tn.layout()
	start := 0
	if tn.fl > 0 {
		start = tn.ends[tn.fl-1]
	}
	const w, off = 2, 1
	for _, r := range l.Selection(start, tn.ends[tn.fl]) {
		p.fill(Rect{x + r.X - off - w, y + r.Y - off - w, r.W + 2*(off+w), r.H + 2*(off+w)}, 3, style.Transparent, w, e.theme.Focus)
	}
}

// accessLinks tells assistive technology of the text's links, under the
// text's node at parent.
func (tn *textNode) accessLinks(t *platform.AccessTree, parent int) {
	e := tn.e
	if parent < 0 || !tn.links {
		return
	}
	lay, l, top := tn.layout()
	box := e.absRect(tn.id)
	start := 0
	for k, sp := range tn.spans {
		end := tn.ends[k]
		if !tn.isLink(k) {
			start = end
			continue
		}
		b := linkBox(lay, box, l, top, start, end, false)
		id := linkNodeID | uint64(k)<<32 | uint64(tn.id)
		an := platform.AccessNode{ID: id, Parent: parent, Role: platform.RoleLink, Label: sp.Text, Value: sp.Link,
			Bounds: rectF(b), States: platform.AccessFocusable, Actions: platform.ActionFocus | platform.ActionPress | platform.ActionScrollIntoView}
		if tn.tips != nil {
			// What its tip says describes it.
			an.Description = tn.tips.text(k)
		}
		t.Nodes = append(t.Nodes, an)
		if e.focused == tn.id && tn.fl == k {
			t.Focus = id
		}
		start = end
	}
}

// linkAction focuses or opens the link of a RichText that assistive
// technology names.
func linkAction(e *engine, ev platform.SurfaceEvent) {
	id, k := nodeID(uint32(ev.ID)), int(ev.ID>>32&0xfffffff)
	if int(id) >= len(e.nodes) || id == 0 || e.n(id).flags&(flagRemoved|flagDisabled) != 0 {
		return
	}
	tn, ok := e.ext[id].widgetOf().(*textNode)
	if !ok || k >= len(tn.spans) || !tn.isLink(k) {
		return
	}
	switch ev.Action {
	case platform.AccessFocus:
		e.setFocus(id, true)
		tn.focusLink(k)
		e.reveal(id)
	case platform.AccessScrollIntoView:
		e.reveal(id)
	default:
		e.setFocus(id, true)
		tn.focusLink(k)
		e.handle(func() { tn.open(k) })
	}
}

// LinkMenu gives the links of the text, a RichText, a context menu of
// their own: build fills the menu of link run k, its index among the
// spans, as it opens where the link is clicked with the secondary button,
// or Control-clicked on macOS, and for the menu key or Shift+F10 while
// the link has the focus. A link whose menu build leaves empty, and the
// text beside the links, keep the context menu around the text, as its
// Selectable container's. A chat gives a link to a file Copy Path and
// Reveal in Finder:
//
//	ui.RichText(spans).LinkMenu(func(m *ui.Menu, k int) {
//		path := spans[k].Link
//		m.Item("Copy Path").OnClick(func() { ui.Current().WriteClipboard(path) })
//	})
//
// The build function reads the app's state without following it (Peek
// for signals), as a context menu's does.
func (el Element) LinkMenu(build func(m *Menu, k int)) Element {
	id := el.node()
	if id == 0 || el.c.e.n(id).kind != kindText {
		return el
	}
	e := el.c.e
	tn := e.textNode(id)
	k := -1
	t := &menuTrigger{el: el, build: func(m *Menu) {
		if k >= 0 && k < len(tn.spans) {
			build(m, k)
		}
	}, open: NewSignal(false)}
	OnCleanup(t.close)
	x := e.x(id)
	own := x.onMenu
	x.onMenu = func(p Point, keys bool) {
		k = -1
		switch {
		case keys && e.focused == id:
			k = tn.fl
		case !keys:
			r := e.absRect(id)
			k = tn.linkAt(p.X-r.X, p.Y-r.Y)
		}
		if k >= 0 {
			// Built to tell whether it has items, then again as it shows.
			m := &Menu{e: e, owner: id}
			Untrack(func() struct{} { t.build(m); return struct{}{} })
			if len(m.items) > 0 {
				t.openAt(p, keys)
				return
			}
		}
		if own != nil {
			own(p, keys)
			return
		}
		// The menu around the text.
		for at := e.n(id).parent; at != 0; at = e.n(at).parent {
			if e.n(at).flags&flagDisabled != 0 {
				return
			}
			if ax := e.ext[at]; ax != nil && ax.onMenu != nil {
				ax.onMenu(p, keys)
				return
			}
		}
	}
	return el
}

// linkBox returns the box of the runes from start to end of lay, in the
// window, the text's box at box and its layout l, top in it: around all
// of its lines, or its first line's alone with first.
func linkBox(lay *text.Layout, box Rect, l, top float32, start, end int, first bool) Rect {
	var b Rect
	for i, q := range lay.Selection(start, end) {
		r := Rect{box.X + l + q.X, box.Y + top + q.Y, q.W, q.H}
		if i == 0 {
			b = r
			if first {
				break
			}
		} else {
			x0, y0 := min(b.X, r.X), min(b.Y, r.Y)
			b = Rect{x0, y0, max(b.X+b.W, r.X+r.W) - x0, max(b.Y+b.H, r.Y+r.H) - y0}
		}
	}
	return b
}
