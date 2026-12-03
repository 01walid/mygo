package ui

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/internal/text"
)

// Inline elements are the elements made inside a Text or a RichText
// (Element.Inline): each stands in the text's lines as one box, as CSS's
// inline-block, in place of an object replacement character (U+FFFC) of
// the text, the first child at the first, or after the text's end once
// those run out. The text lays out each child's box as an inline object
// (text.Span.ObjectWidth) as wide as the child measured, standing on the
// baseline as high as the child's own first baseline, and then places
// the child where its object went. A child the text's lines cut, as
// MaxLines does, is hidden as a toolbar hides what does not fit.
//
// The code is reached through engine.inline, which Inline sets, so that
// apps without inline elements link none of it.

// inliner fits, places and names the elements inside texts.
type inliner interface {
	// fit measures the children of text id within width, the width it
	// lays out in, making the text and runs it lays out with
	// (inlineText), and drops its shaping if they changed.
	fit(id nodeID, width float32)
	// place puts the children of text id, laid out iw wide from (l, t)
	// in its box, where their objects went, hiding those its lines cut.
	place(id nodeID, l, t, iw float32)
	// label returns the text of id as assistive technology reads it,
	// each child's name in its place.
	label(id nodeID) string
	// plain returns runes a up to b of text id's own text, the children
	// it holds there as their text, as copying gives them.
	plain(id nodeID, a, b int) string
}

// Inline makes the elements in the lines of a Text or a RichText: fn
// runs once, now, as for Children, and each element it makes stands in
// the text as one box, as CSS's inline-block, wrapping with its words:
// a button, a key cap, a badge, a mention.
//
//	ui.Text("Press \uFFFC to save.").Inline(func() {
//		ui.Button("Save").OnClick(save)
//	})
//
// The elements take the text's object replacement characters (U+FFFC,
// written "\uFFFC") in order, groups (Show, For) giving theirs in their place,
// and those left follow the text's end. In a RichText, a U+FFFC of a
// span with an ObjectWidth stays the app's object (DrawObjects). Each
// element is as wide as it measures within the text's width, and stands
// on the line's baseline by its own first baseline, or by its bottom when
// it has none; its margins go around it. The text's text properties
// (TextColor, FontSize…) are inherited inside it, as by any element.
//
// The elements take the pointer, the focus (after the text's links, in
// the order made) and their tooltips as anywhere; those the text's lines
// cut, as MaxLines, are hidden until they fit. Assistive technology
// reads the text with each element's name in its place, and finds those
// more than text inside the text's node. Selecting and copying the text
// copies what they show in their place.
//
// On another element, Inline is Children.
func (el Element) Inline(fn func()) Element {
	if id := el.node(); id != 0 {
		if e := el.c.e; e.inline == nil && e.n(id).kind == kindText {
			e.inline = inlineCode{e}
		}
		el.c.in(id, 0, fn)
	}
	return el
}

// inlineCode is the inliner.
type inlineCode struct{ e *engine }

// inlineText is what a text holding elements lays out with.
type inlineText struct {
	// src and srcSpans are the text's own text and runs (spanSource)
	// the rest was made from; base are the runs decoded, slots the runes
	// of src that children take, and n how many runes src has.
	src, srcSpans string
	base          []text.Span
	slots         []int
	n             int
	// kids are the children as fit last measured them, next a buffer of
	// the same, ids the children found.
	kids, next []inlineKid
	ids        []nodeID
	// placed says which kids place found an object of in the lines.
	placed []bool
	// text and spans are what the text lays out: its own text, with an
	// object replacement character for each child past its slots, and
	// runs making each child's rune an object of its size.
	text, spans string
	ok          bool
}

// inlineKid is a child of a text as an inline object: the rune it takes
// in the text laid out, its object's width and how far it stands above
// the baseline and reaches below, its margins at the left and the top,
// and its size; shown says it takes room, not hidden by the app nor
// leaving.
type inlineKid struct {
	id             nodeID
	at             int
	w, asc, desc   float32
	ml, mt, cw, ch float32
	shown          bool
}

// minObject is the width of the object of a child that takes no room,
// which keeps its rune an object (text.Span.ObjectWidth is set).
const minObject = 1.0 / 1024

// fit finds the children of the text and the runes they take, measures
// them at width, and makes the text's text and runs anew when what they
// take changed.
func (ic inlineCode) fit(id nodeID, width float32) {
	e := ic.e
	x := e.x(id)
	st := x.inline
	if st == nil {
		st = &inlineText{}
		x.inline = st
	}
	src, srcSpans := e.texts[id], ""
	if s, ok := x.widget.(spanSource); ok {
		srcSpans = s.spanParams()
	}
	if !st.ok || src != st.src || srcSpans != st.srcSpans {
		st.src, st.srcSpans, st.ok = src, srcSpans, false
		st.base = nil
		if srcSpans != "" {
			st.base = text.DecodeSpans(srcSpans)
		}
		st.slots = st.slots[:0]
		i, r := 0, 0
		for _, ch := range src {
			for r < len(st.base) && st.base[r].End <= i {
				r++
			}
			// An object of the app's own (DrawObjects) is no child's.
			if ch == '\uFFFC' && (r >= len(st.base) || st.base[r].ObjectWidth <= 0) {
				st.slots = append(st.slots, i)
			}
			i++
		}
		st.n = i
	}
	st.ids = ic.collect(st.ids[:0], id)
	kids := st.next[:0]
	for i, c := range st.ids {
		k := inlineKid{id: c, at: st.n + i - len(st.slots), w: minObject}
		if i < len(st.slots) {
			k.at = st.slots[i]
		}
		n := e.n(c)
		if n.flags&flagExiting == 0 && (n.flags&flagHidden == 0 || e.overHidden(c)) {
			ic.measure(&k, width)
		}
		kids = append(kids, k)
	}
	if st.ok && slices.Equal(kids, st.kids) {
		st.next = kids
	} else {
		st.kids, st.next = kids, st.kids
		ic.build(st)
	}
	if tc := &e.tcache[id]; tc.l != nil && (tc.l.Params.Text != st.text || tc.l.Params.Spans != st.spans) {
		tc.ok = false
	}
}

// collect appends the children of p to ids, those of the groups in it
// (Show, For) in their place.
func (ic inlineCode) collect(ids []nodeID, p nodeID) []nodeID {
	e := ic.e
	for c := e.n(p).first; c != 0; c = e.n(c).next {
		if e.n(c).kind == kindGroup {
			ids = ic.collect(ids, c)
			continue
		}
		ids = append(ids, c)
	}
	return ids
}

// measure sizes the child k within width, its margins around it, and
// lays it out at that size to find its first baseline: the object it
// takes stands that high on the text's, as CSS's inline-block, or on its
// bottom when it has none.
func (ic inlineCode) measure(k *inlineKid, width float32) {
	e := ic.e
	cs := e.style(k.id)
	var mt, mr, mb, ml float32
	if m := &cs.Margin; m.IsSet() {
		mt, mr, mb, ml = noAuto(m.Top), noAuto(m.Right), noAuto(m.Bottom), noAuto(m.Left)
	}
	avail := width
	if avail < inf {
		avail = max(avail-ml-mr, 0)
	}
	cw, ch := e.measure(k.id, avail, inf)
	e.arrange(k.id, cw, ch)
	b, ok := e.baselineOf(k.id)
	if !ok {
		b = ch
	}
	k.w, k.asc, k.desc = max(ml+cw+mr, minObject), mt+b, ch-b+mb
	k.ml, k.mt, k.cw, k.ch = ml, mt, cw, ch
	k.shown = true
}

// build makes the text and runs the text lays out with from its own and
// its children's objects.
func (ic inlineCode) build(st *inlineText) {
	extra := 0
	for _, k := range st.kids {
		if k.at >= st.n {
			extra++
		}
	}
	st.text = st.src
	if extra > 0 {
		st.text = st.src + strings.Repeat("\uFFFC", extra)
	}
	total := st.n + extra
	// The runs of the text, split so that each child's rune is one of its
	// own: an object, in the font of the run around it.
	runs := make([]text.Span, 0, len(st.base)+2*len(st.kids)+1)
	r, pos := 0, 0
	styleAt := func(i int) (text.Span, int) {
		for r < len(st.base) && st.base[r].End <= i {
			r++
		}
		if r < len(st.base) {
			return st.base[r], st.base[r].End
		}
		return text.Span{}, total
	}
	upTo := func(end int) {
		for pos < end {
			s, e := styleAt(pos)
			s.End = min(e, end)
			runs = append(runs, s)
			pos = s.End
		}
	}
	for _, k := range st.kids {
		upTo(k.at)
		s, _ := styleAt(k.at)
		s.End = k.at + 1
		s.ObjectWidth, s.ObjectHeight, s.ObjectDescent = k.w, k.asc, k.desc
		s.PaddingX, s.PaddingStart = 0, 0
		runs = append(runs, s)
		pos = k.at + 1
	}
	upTo(total)
	st.spans = text.EncodeSpans(runs)
	st.ok = true
}

// place lays the text out at iw, which fits its children there, and puts
// each child where its object went; those it finds no object of were cut.
func (ic inlineCode) place(id nodeID, l, t, iw float32) {
	e := ic.e
	lay := e.shape(id, iw)
	st := e.ext[id].inline
	if st == nil || lay == nil {
		return
	}
	st.placed = slices.Grow(st.placed[:0], len(st.kids))[:len(st.kids)]
	clear(st.placed)
	for li := range lay.Lines {
		for _, g := range lay.Lines[li].Glyphs {
			if !g.Object {
				continue
			}
			i, ok := slices.BinarySearchFunc(st.kids, g.Cluster, func(k inlineKid, at int) int { return k.at - at })
			if !ok || !st.kids[i].shown || st.placed[i] {
				continue
			}
			kd := &st.kids[i]
			st.placed[i] = true
			e.arrange(kd.id, kd.cw, kd.ch)
			e.place(kd.id, l+g.X+kd.ml, t+g.Y-kd.asc+kd.mt)
			ic.cut(id, kd.id, false)
		}
	}
	for i, kd := range st.kids {
		if kd.shown && !st.placed[i] {
			ic.cut(id, kd.id, true)
		}
	}
}

// cut hides child c of text id as its lines cut it, or shows it again,
// as a toolbar hides what does not fit (nodeExt.over).
func (ic inlineCode) cut(id, c nodeID, on bool) {
	e := ic.e
	n := e.n(c)
	if on == (n.flags&flagHidden != 0) {
		return
	}
	if on {
		n.flags |= flagHidden
		e.x(c).over = true
	} else {
		if !e.overHidden(c) {
			return // hidden by the app
		}
		n.flags &^= flagHidden
		e.ext[c].over = false
	}
	e.moved++
	e.mark(id, dirtyPaint|dirtyAccess)
}

// inlineName returns what assistive technology reads of child c.
func (e *engine) inlineName(c nodeID) string {
	if x := e.ext[c]; x != nil && x.accessHidden {
		return ""
	} else if x != nil && x.label != "" {
		return x.label
	}
	return e.innerText(c)
}

// shownText returns the words child c shows, as copying gives them: its
// texts', with the elements in them, one after the other.
func (e *engine) shownText(c nodeID) string {
	n := e.n(c)
	if n.flags&(flagHidden|flagExiting) != 0 {
		return ""
	}
	if n.kind == kindText {
		if n.first != 0 && e.inline != nil {
			return e.inline.plain(c, 0, utf8.RuneCountInString(e.texts[c]))
		}
		return e.texts[c]
	}
	var b strings.Builder
	for k := n.first; k != 0; k = e.n(k).next {
		b.WriteString(e.shownText(k))
	}
	return b.String()
}

func (ic inlineCode) label(id nodeID) string {
	return ic.text(id, 0, -1, ic.e.inlineName)
}

func (ic inlineCode) plain(id nodeID, a, b int) string {
	return ic.text(id, a, b, ic.e.shownText)
}

// text returns runes a up to b of the text's own, each child there as
// of gives it, and those after its text when b is its end; b < 0 for all
// of it.
func (ic inlineCode) text(id nodeID, a, b int, of func(nodeID) string) string {
	e := ic.e
	src := e.texts[id]
	st := e.ext[id].inline
	all := b < 0
	if st == nil || !st.ok || st.src != src {
		if all {
			return src
		}
		return string([]rune(src)[a:b])
	}
	var out strings.Builder
	k, i := 0, 0
	for _, ch := range src {
		if !all && (i < a || i >= b) {
			i++
			continue
		}
		for k < len(st.kids) && st.kids[k].at < i {
			k++
		}
		if k < len(st.kids) && st.kids[k].at == i {
			if c := st.kids[k].id; e.n(c).flags&(flagHidden|flagExiting) == 0 {
				out.WriteString(of(c))
			}
		} else {
			out.WriteRune(ch)
		}
		i++
	}
	if all || b >= st.n {
		// The children after its text, which a selection to its end
		// holds.
		for _, kd := range st.kids {
			if kd.at >= st.n && e.n(kd.id).flags&(flagHidden|flagExiting) == 0 {
				out.WriteString(of(kd.id))
			}
		}
	}
	return out.String()
}

// ownRune returns rune i of text id's layout as one of its own text:
// past it, the objects of its children that follow it, its end.
func (e *engine) ownRune(id nodeID, i int) int {
	if e.n(id).first == 0 {
		return i
	}
	return min(i, utf8.RuneCountInString(e.texts[id]))
}
