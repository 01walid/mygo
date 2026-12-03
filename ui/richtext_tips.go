package ui

// linkTips make the tooltips of a text's links (Element.LinkTooltip).
type linkTips struct {
	text func(k int) string
	look func(k int) func(tip Element)
}

// LinkTooltip gives the links of the text, a RichText, tooltips of their
// own, as Tooltip gives an element one: text returns what the tip of
// link run k (its index among the spans) says, which describes the link
// to assistive technology; look, when set, returns a function making the
// tip of link k, styling and filling it, as TooltipBase's does, or nil
// for the theme's look around its text. A link whose text is "" and
// whose look is nil has no tip. A tip shows by the link's first line
// while the pointer rests on the link, or as the keyboard's focus comes
// to it, and goes as they leave it; from one link to the next, the next
// shows at once. A chat shows a link's
// address, or a preview of the page it goes to:
//
//	ui.RichText(spans).LinkTooltip(func(k int) string { return spans[k].Link }, nil)
//
// The functions read the app's state without following it (Peek for
// signals), as they run when a tip shows.
func (el Element) LinkTooltip(text func(k int) string, look func(k int) func(tip Element)) Element {
	id := el.node()
	if id == 0 || el.c.e.n(id).kind != kindText || text == nil {
		return el
	}
	e := el.c.e
	if _, ok := e.tips.(*tipState); !ok {
		newTips(el.c)
	}
	e.n(id).flags |= flagTip | flagHovers
	e.textNode(id).tips = &linkTips{text: text, look: look}
	e.mark(id, dirtyAccess)
	return el
}

// tipLink returns the link whose tip shows: the one the pointer is on,
// or with focus, the one with the keyboard's focus; -1 for none.
func (tn *textNode) tipLink(focus bool) int {
	k := tn.hover
	if focus {
		k = tn.fl
	}
	if k < 0 || k >= len(tn.spans) || !tn.isLink(k) {
		return -1
	}
	has := false
	Untrack(func() struct{} {
		has = tn.tips.text(k) != "" || tn.tips.look != nil && tn.tips.look(k) != nil
		return struct{}{}
	})
	if !has {
		return -1
	}
	return k
}

// linkTip returns what the tip of link k says, how it looks (nil for the
// theme's look), and the box of the link's first line in the window.
func (tn *textNode) linkTip(k int) (string, func(tip Element), Rect) {
	var s string
	var look func(Element)
	Untrack(func() struct{} {
		s = tn.tips.text(k)
		if tn.tips.look != nil {
			look = tn.tips.look(k)
		}
		return struct{}{}
	})
	start := 0
	if k > 0 && k-1 < len(tn.ends) {
		start = tn.ends[k-1]
	}
	lay, l, top := tn.layout()
	box := linkBox(lay, tn.e.absRect(tn.id), l, top, start, tn.ends[k], true)
	return s, look, box
}
