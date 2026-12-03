package ui

import (
	"math"

	"github.com/egoist/mygo/style"
)

// inf is an unbounded size.
const inf = float32(1e30)

// layout lays out what changed since the last frame, and the whole window
// when it resized. A node whose layout and subtree are clean, arranged at
// the size it had, keeps its children where they were.
func (e *engine) layout() {
	e.resized = e.width != e.laidW || e.height != e.laidH
	defer func() { e.resized = false }()
	if e.resized {
		e.mark(e.root, dirtyLayout)
		for _, l := range e.layers {
			e.mark(l.root, dirtyLayout)
		}
		e.laidW, e.laidH = e.width, e.height
	}
	// A virtual container placing its rows may find that its content's
	// height changed its own, and lay it out anew: a few rounds settle it.
	e.pass++
rounds:
	for range 4 {
		root := e.n(e.root)
		switch {
		case layoutDirty(root):
			w := e.width
			if inspectorBuilt {
				// Beside the inspector's panel.
				w -= e.dock
			}
			e.arrange(e.root, w, e.height)
		case root.dirty&(dirtyWindow|dirtyWindow<<16) != 0:
			// Only virtual containers place rows again: scrolled, or a row
			// in them laid out anew. Nothing around them lays out.
			e.window(e.root)
		case e.placeShown != nil && e.placeShown():
			// What shows of an element placing only that changed, as a
			// container around it scrolled.
			e.window(e.root)
		default:
			break rounds
		}
		e.pass++
	}
	// The layers after the view, which they may be placed by, settled as
	// the view is: a virtual container in one places its rows again.
	for _, l := range e.layers {
		if l.ghost {
			continue
		}
		var saved Stats
		if inspectorBuilt {
			saved = e.stats
		}
		e.layoutLayer(l)
		for range 4 {
			r := e.n(l.root)
			if layoutDirty(r) {
				e.layoutLayer(l)
			} else if r.dirty&(dirtyWindow|dirtyWindow<<16) != 0 {
				e.window(l.root)
			} else {
				break
			}
			e.pass++
		}
		if inspectorBuilt && l.flags&layerUncounted != 0 {
			e.stats = saved
		}
	}
}

// window has the virtual containers marked dirtyWindow in id's subtree
// place their rows again.
func (e *engine) window(id nodeID) {
	n := e.n(id)
	if n.dirty&dirtyWindow != 0 {
		n.dirty &^= dirtyWindow
		if x := e.ext[id]; x != nil && x.virt != nil && n.laid {
			x.virt.layout(false)
		}
	}
	if n = e.n(id); n.dirty&(dirtyWindow<<16) == 0 {
		return
	}
	n.dirty &^= dirtyWindow << 16
	for c := n.first; c != 0; c = e.n(c).next {
		if e.n(c).dirty&(dirtyWindow|dirtyWindow<<16) != 0 {
			e.window(c)
		}
	}
}

// layoutDirty reports whether id or a node inside it lays out again.
func layoutDirty(n *node) bool { return n.dirty&(dirtyLayout|dirtyLayout<<16) != 0 }

// firstKid returns the first child of p in the flow: groups give their
// children in their place, and hidden nodes are skipped.
func (e *engine) firstKid(p nodeID) nodeID { return e.flowFrom(e.n(p).first, p) }

// nextKid returns the child of p in the flow after c.
func (e *engine) nextKid(c, p nodeID) nodeID { return e.flowFrom(e.after(c, p), p) }

func (e *engine) flowFrom(c, p nodeID) nodeID {
	for c != 0 {
		n := e.n(c)
		switch {
		case n.flags&flagHidden != 0 || n.flags&(flagExiting|flagCollapsing) == flagExiting:
			// Leaving nodes take no room: they stay where they were,
			// but for the room they collapse from.
			c = e.after(c, p)
		case n.kind == kindGroup:
			if n.first != 0 {
				c = n.first
			} else {
				c = e.after(c, p)
			}
		default:
			return c
		}
	}
	return 0
}

// after returns the node after c among the children of p, groups
// flattened: c's next sibling, or that of the group it ends.
func (e *engine) after(c, p nodeID) nodeID {
	for c != 0 && c != p {
		n := e.n(c)
		if n.next != 0 {
			return n.next
		}
		c = n.parent
	}
	return 0
}

// edges returns the room padding and border take on each side.
func (s *Style) edges() (l, t, r, b float32) {
	bw := s.BorderWidth
	return s.Padding.Left + bw, s.Padding.Top + bw, s.Padding.Right + bw, s.Padding.Bottom + bw
}

// clampSize bounds v by the min and max lengths within base.
func clampSize(v float32, mn, mx style.Length, base float32) float32 {
	if m, ok := mx.Resolve(base); ok && v > m {
		v = m
	}
	if m, ok := mn.Resolve(base); ok && v < m {
		v = m
	}
	return max(v, 0)
}

// scrolls reports whether the style scrolls horizontally and vertically.
func (s *Style) scrolls() (x, y bool) {
	switch s.Overflow {
	case style.Scroll:
		return false, true
	case style.ScrollX:
		return true, false
	case style.ScrollBoth:
		return true, true
	}
	return false, false
}

// measure returns the size id takes within maxW×maxH, which percentages
// are of too (inf for unbounded).
func (e *engine) measure(id nodeID, maxW, maxH float32) (float32, float32) {
	n := e.n(id)
	if n.mpass != 0 && (!layoutDirty(n) || n.mpass == e.pass) && n.maxW == maxW && n.maxH == maxH {
		return n.mw, n.mh
	}
	if n.mpass2 != 0 && (!layoutDirty(n) || n.mpass2 == e.pass) && n.maxW2 == maxW && n.maxH2 == maxH {
		return n.mw2, n.mh2
	}
	e.stats.Measured++
	s := e.style(id)
	w, hasW := s.Width.Resolve(maxW)
	h, hasH := s.Height.Resolve(maxH)
	if hasW {
		// What is inside lays out within the width it is bounded to, as
		// arranging it does.
		w = clampSize(w, s.MinWidth, s.MaxWidth, maxW)
	}
	l, t, r, b := s.edges()
	var cw, ch float32
	if !hasW || !hasH {
		iw, ih := maxW, maxH
		if hasW {
			iw = w
		}
		if hasH {
			ih = h
		}
		if iw < inf {
			iw = max(iw-l-r, 0)
		}
		if ih < inf {
			ih = max(ih-t-b, 0)
		}
		if mx, ok := s.MaxWidth.Resolve(maxW); ok && !hasW {
			// What is inside lays out within its widest, as arranging it
			// does: a text wraps there.
			iw = min(iw, max(mx-l-r, 0))
		}
		if n.kind == kindText {
			if n.dirty&dirtyText != 0 {
				// Shaped anew here, which arranging it need not do again.
				e.tcache[id].ok = false
				n.dirty &^= dirtyText
			}
			tl := e.shape(id, iw)
			cw, ch = tl.Width, tl.Height
			if len(tl.Lines) == 0 {
				_, _, lh := e.text.Metrics(e.textStyleOf(id).ts)
				ch = lh
			}
			cw = float32(math.Ceil(float64(cw)))
		} else if m := e.measurer(id); m != nil {
			cw, ch = m.measureContent(iw, ih)
		} else {
			cw, ch = e.content(id, s, iw, ih)
		}
	}
	if !hasW {
		w = cw + l + r
	}
	if !hasH {
		h = ch + t + b
	}
	sx, sy := s.scrolls()
	if n.flags&flagVirtual != 0 {
		sy = true
	}
	if sx && maxW < inf && !hasW {
		w = min(w, maxW)
	}
	if sy && maxH < inf && !hasH {
		h = min(h, maxH)
	}
	w = clampSize(w, s.MinWidth, s.MaxWidth, maxW)
	h = clampSize(h, s.MinHeight, s.MaxHeight, maxH)
	n = e.n(id)
	if n.mpass == e.pass || !layoutDirty(n) {
		// The last measure stays good beside this one.
		n.maxW2, n.maxH2, n.mw2, n.mh2, n.mpass2 = n.maxW, n.maxH, n.mw, n.mh, n.mpass
	} else {
		n.mpass2 = 0
	}
	n.maxW, n.maxH, n.mw, n.mh, n.mpass = maxW, maxH, w, h, e.pass
	return w, h
}

// contentMeasurer is a widget that sizes its element's content itself,
// as a text area does its text, in place of children.
type contentMeasurer interface {
	measureContent(maxW, maxH float32) (w, h float32)
}

// measurer returns the widget of id that sizes its content, if it has
// one.
func (e *engine) measurer(id nodeID) contentMeasurer {
	if x := e.ext[id]; x != nil {
		m, _ := x.widget.(contentMeasurer)
		return m
	}
	return nil
}

// content returns the size of the children of id laid out in its content
// box of iw×ih.
func (e *engine) content(id nodeID, s *Style, iw, ih float32) (float32, float32) {
	if e.n(id).flags&flagVirtual != 0 {
		// What a virtual container holds is as high as its rows, known or
		// estimated: it does not measure them.
		return e.ext[id].virt.contentSize()
	}
	row := s.Direction == style.Horizontal
	sx, sy := s.scrolls()
	if sx {
		iw = inf
	}
	if sy {
		ih = inf
	}
	var main, cross, shrinkable, gaps float32
	count := 0
	start := len(e.kidsBuf)
	defer func() { e.kidsBuf = e.kidsBuf[:start] }()
	for c := e.firstKid(id); c != 0; c = e.nextKid(c, id) {
		cs := e.style(c)
		if cs.Position == style.Absolute {
			continue
		}
		cw, ch := e.measure(c, iw, ih)
		f := e.collapsed(c)
		if row {
			main += cw * f
			cross = max(cross, ch)
			if !cs.NoShrink {
				shrinkable += cw
			}
			e.kidsBuf = append(e.kidsBuf, kid{id: c, main: cw, cross: ch, basis: cw})
		} else {
			main += ch * f
			cross = max(cross, cw)
		}
		if count > 0 {
			gaps += f
		}
		count++
	}
	main += s.Gap * gaps
	if over := main - iw; row && !sx && iw < inf && over > 0 && shrinkable > 0 {
		// Wider than the room: the children shrink as arrange shrinks
		// them, and a text wraps at its narrower width, taller.
		main, cross = s.Gap*gaps, 0
		for _, k := range e.kidsBuf[start:] {
			cs := e.style(k.id)
			if !cs.NoShrink {
				k.main = clampSize(max(k.main-over*k.basis/shrinkable, 0), cs.MinWidth, cs.MaxWidth, iw)
				if k.main != k.basis {
					_, k.cross = e.measure(k.id, k.main, ih)
				}
			}
			main += k.main * e.collapsed(k.id)
			cross = max(cross, k.cross)
		}
	}
	if row {
		return main, cross
	}
	return cross, main
}

// arrange gives id the size w×h, and lays its children out in it.
func (e *engine) arrange(id nodeID, w, h float32) {
	n := e.n(id)
	if (n.laid && (n.w != w || n.h != h || n.flags&flagMoving != 0) || n.flags&flagEntering != 0) && e.motion != nil {
		// A Size transition gives it the size it shows on the way.
		w, h = e.motion.sized(e, id, w, h)
		n = e.n(id)
	}
	if !layoutDirty(n) && n.laid && n.w == w && n.h == h {
		return
	}
	defer e.noteOverflow(id)
	resized := n.w != w || n.h != h
	n.w, n.h, n.laid = w, h, true
	if resized {
		e.moved++
		// What it paints, and what is inside it that it clips, changes.
		n.dirty |= dirtyPaint
		e.mark(id, dirtyPaint)
	}
	n.dirty &^= dirtyLayout | dirtyLayout<<16
	if n.kind == kindText {
		if n.dirty&dirtyText != 0 {
			e.tcache[id].ok = false
			n.dirty &^= dirtyText
		}
		return
	}
	e.stats.Arranged++
	if n.flags&flagVirtual != 0 {
		n.dirty &^= dirtyWindow
		e.ext[id].virt.layout(true)
		return
	}
	s := e.style(id)
	l, t, r, b := s.edges()
	iw, ih := max(w-l-r, 0), max(h-t-b, 0)
	row := s.Direction == style.Horizontal
	sx, sy := s.scrolls()
	mainSize, crossSize := ih, iw
	if row {
		mainSize, crossSize = iw, ih
	}
	scrollMain := row && sx || !row && sy
	scrollCross := row && sy || !row && sx

	// The children's sizes along the direction, from what they measure.
	// The children go on a stack the engine keeps, which the children's
	// own arranging grows past them and gives back.
	start := len(e.kidsBuf)
	defer func() { e.kidsBuf = e.kidsBuf[:start] }()
	var total, grow, shrinkable float32
	for c := e.firstKid(id); c != 0; c = e.nextKid(c, id) {
		cs := e.style(c)
		if cs.Position == style.Absolute {
			continue
		}
		mw, mh := iw, ih
		if sx {
			mw = inf
		}
		if sy {
			mh = inf
		}
		cw, ch := e.measure(c, mw, mh)
		k := kid{id: c, main: ch, cross: cw, f: 1}
		if row {
			k.main, k.cross = cw, ch
		}
		if f := e.collapsed(c); f < 1 {
			// Collapsing: laid out at its size, taking part of its room.
			k.f, k.full = f, k.main
			k.main *= f
		}
		k.basis = k.main
		total += k.main
		grow += cs.Grow
		if !cs.NoShrink {
			shrinkable += k.main
		}
		e.kidsBuf = append(e.kidsBuf, k)
	}
	kids := e.kidsBuf[start:]
	for i := 1; i < len(kids); i++ {
		total += s.Gap * kids[i].f
	}
	free := mainSize - total
	switch {
	case free > 0 && grow > 0 && !scrollMain:
		for i := range kids {
			if g := e.style(kids[i].id).Grow; g > 0 {
				kids[i].main += free * g / grow
			}
		}
		free = 0
	case free < 0 && shrinkable > 0 && !scrollMain:
		over := -free
		for i := range kids {
			if !e.style(kids[i].id).NoShrink {
				kids[i].main = max(kids[i].main-over*kids[i].basis/shrinkable, 0)
			}
		}
		free = 0
	}
	// Across: stretched, or as measured at the size along.
	var extentMain, extentCross float32
	for i := range kids {
		k := &kids[i]
		cs := e.style(k.id)
		align := cs.AlignSelf
		if align == 0 {
			align = s.Align
		}
		if align == 0 {
			align = style.Stretch
		}
		_, fixedCross := cs.Height.Resolve(ih)
		if row {
			k.main = clampSize(k.main, cs.MinWidth, cs.MaxWidth, iw)
		} else {
			k.main = clampSize(k.main, cs.MinHeight, cs.MaxHeight, ih)
			_, fixedCross = cs.Width.Resolve(iw)
		}
		if k.main != k.basis {
			// A text wraps anew at its new width, and so is taller.
			if row {
				_, k.cross = e.measure(k.id, k.main, ih)
			} else if e.n(k.id).kind == kindText {
				k.cross, _ = e.measure(k.id, iw, k.main)
			}
		}
		if align == style.Stretch && !fixedCross && !scrollCross {
			if row {
				k.cross = clampSize(crossSize, cs.MinHeight, cs.MaxHeight, ih)
			} else {
				k.cross = clampSize(crossSize, cs.MinWidth, cs.MaxWidth, iw)
			}
		}
		k.align = align
		extentCross = max(extentCross, k.cross)
	}
	// Right to left, the children's boxes mirror across the content box,
	// or across what scrolls of it.
	rtl := e.rtlAt(id)
	span := iw
	if rtl && sx {
		if row {
			var along float32
			for i, k := range kids {
				if i > 0 {
					along += s.Gap * k.f
				}
				along += k.main
			}
			span = max(iw, along)
		} else {
			span = max(iw, extentCross)
		}
	}
	// Along: where the first goes, and the room between.
	var pos, between float32
	if free > 0 {
		n := float32(len(kids))
		switch s.Justify {
		case style.Center:
			pos = free / 2
		case style.End:
			pos = free
		case style.SpaceBetween:
			if len(kids) > 1 {
				between = free / (n - 1)
			}
		case style.SpaceAround:
			between = free / n
			pos = between / 2
		case style.SpaceEvenly:
			between = free / (n + 1)
			pos = between
		}
	}
	for i, k := range kids {
		if i > 0 {
			pos += (s.Gap + between) * k.f
		}
		var off float32
		switch k.align {
		case style.Center:
			off = (crossSize - k.cross) / 2
		case style.End:
			off = crossSize - k.cross
		}
		if scrollCross {
			off = 0
		}
		var x, y, cw, ch float32
		full := k.main
		if k.f < 1 {
			full = max(k.full, k.main)
		}
		if row {
			x, y, cw, ch = l+pos, t+off, full, k.cross
		} else {
			x, y, cw, ch = l+off, t+pos, k.cross, full
		}
		if rtl {
			x = 2*l + span - x - cw
		}
		e.place(k.id, x, y)
		e.arrange(k.id, cw, ch)
		if k.f < 1 {
			e.collapseBox(k.id, row, k.main)
		}
		pos += k.main
		extentMain = pos
	}
	// Out of the flow: placed from the edges.
	for c := e.firstKid(id); c != 0; c = e.nextKid(c, id) {
		cs := e.style(c)
		if cs.Position != style.Absolute {
			continue
		}
		cw, ch := e.measure(c, iw, ih)
		left, hasL := cs.Left.Resolve(iw)
		right, hasR := cs.Right.Resolve(iw)
		top, hasT := cs.Top.Resolve(ih)
		bottom, hasB := cs.Bottom.Resolve(ih)
		if hasL && hasR {
			if _, fixed := cs.Width.Resolve(iw); !fixed {
				cw = max(w-left-right, 0)
			}
		}
		if hasT && hasB {
			if _, fixed := cs.Height.Resolve(ih); !fixed {
				ch = max(h-top-bottom, 0)
			}
		}
		x, y := left, top
		if !hasL && (hasR || rtl) {
			x = w - right - cw
		}
		if !hasT && hasB {
			y = h - bottom - ch
		}
		e.place(c, x, y)
		e.arrange(c, cw, ch)
	}
	if sx || sy {
		x := e.x(id)
		was := x.contentW
		if row {
			x.contentW, x.contentH = extentMain+l+r, extentCross+t+b
		} else {
			x.contentW, x.contentH = extentCross+l+r, extentMain+t+b
		}
		switch {
		case rtl && sx:
			// Right to left, scrolling sideways starts at the right, and
			// keeps the right where it is as what it holds grows.
			x.contentW = max(x.contentW, span+l+r)
			if was == 0 || !x.scrollRTL {
				x.scrollX = x.contentW - w
			} else {
				x.scrollX += x.contentW - was
			}
			x.scrollRTL = true
		case x.scrollRTL:
			x.scrollX, x.scrollRTL = 0, false
		}
		e.clampScroll(id)
	}
}

// kid is a child being laid out.
type kid struct {
	id                 nodeID
	main, cross, basis float32
	align              style.Align
	// f is the part of its room it takes as it collapses, full the room
	// it collapses from.
	f, full float32
}

// collapsed returns the part of its room along its parent's direction
// that c takes, from 0 to 1, as it collapses (Style.Collapse).
func (e *engine) collapsed(c nodeID) float32 {
	if e.n(c).flags&flagMoving != 0 {
		return e.ext[c].motion.collapse
	}
	if e.style(c).Collapse {
		return 0
	}
	return 1
}

// collapseBox notes the part of id that shows as it collapses: main
// along its parent's direction.
func (e *engine) collapseBox(id nodeID, row bool, main float32) {
	n := e.n(id)
	if n.flags&flagMoving == 0 {
		return
	}
	m := e.ext[id].motion
	m.cw, m.ch = n.w, main
	if row {
		m.cw, m.ch = main, n.h
	}
}

// collapsedClip returns the part of id's box that shows, box where the
// layout put it, and whether it collapses: none of it at rest.
func (e *engine) collapsedClip(id nodeID, box Rect) (Rect, bool) {
	n := e.n(id)
	if n.flags&flagMoving != 0 {
		m := e.ext[id].motion
		if m.collapse >= 1 {
			return box, false
		}
		return Rect{box.X, box.Y, min(m.cw, box.W), min(m.ch, box.H)}, true
	}
	if e.style(id).Collapse {
		return Rect{box.X, box.Y, 0, 0}, true
	}
	return box, false
}

// place moves id to (x, y) in its flow parent, marking it to paint where
// it moved.
func (e *engine) place(id nodeID, x, y float32) {
	n := e.n(id)
	if n.x == x && n.y == y {
		return
	}
	ox, oy := n.x, n.y
	n.x, n.y = x, y
	e.moved++
	// Its parent paints again, and it where it moved to: anew, or what it
	// painted translated, when it moved by whole device pixels
	// (Painter.copyMoved).
	if n.parent != 0 {
		e.mark(n.parent, dirtyPaint)
	} else {
		e.mark(id, dirtyPaint)
	}
	// The groups between it and its flow parent stay at the origin.
	if n.laid && e.motion != nil && !e.resized {
		// A Position transition glides it from where it showed.
		e.motion.glide(e, id, ox-x, oy-y)
	}
}

// clampScroll keeps the scroll offset of id within its content.
func (e *engine) clampScroll(id nodeID) {
	x := e.ext[id]
	if x == nil {
		return
	}
	n := e.n(id)
	sx := max(min(x.scrollX, x.contentW-n.w), 0)
	sy := max(min(x.scrollY, x.contentH-n.h), 0)
	if sx != x.scrollX || sy != x.scrollY {
		x.scrollX, x.scrollY = sx, sy
		e.moved++
		// What it holds paints anew where it moved to (Painter.node sees
		// that they moved): nothing inside it needs marking.
		e.mark(id, dirtyPaint)
	}
}

// noteOverflow notes whether something inside id reaches out of its box
// (flagOverflows), for hit testing to skip what does not.
func (e *engine) noteOverflow(id nodeID) {
	n := e.n(id)
	over := false
	for c := e.firstKid(id); c != 0 && !over; c = e.nextKid(c, id) {
		cn := e.n(c)
		over = cn.x < 0 || cn.y < 0 || cn.x+cn.w > n.w || cn.y+cn.h > n.h ||
			cn.flags&(flagOverflows|flagPosed|flagMoving) != 0
	}
	n = e.n(id)
	if over {
		n.flags |= flagOverflows
	} else {
		n.flags &^= flagOverflows
	}
}
