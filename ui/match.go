package ui

import "github.com/egoist/mygo/style"

// Shared elements (Transition.Match): an element with a Match appearing
// where one with an equal Match showed in the frame before comes from
// that one's box and look. The window notes, after each frame, where the
// elements with a Match showed; only apps with a Match note anything.

// matchRec is where an element with a Match showed in a frame.
type matchRec struct {
	_     [0]func() // not comparable (motionState)
	id    nodeID
	gen   uint32
	box   Rect
	look  Style
	frame int
	fly   bool
	// text is what a text with a Morph showed (contentCode.shot), for a
	// text of its Match to morph from: a *morphShot, whose type apps
	// without a ContentTransition lack.
	text any
}

// matchTable is the window's elements with a Match.
type matchTable struct {
	recs  map[any]*matchRec
	nodes []movingRef
}

// matchState is an element of a Match coming from another's box.
type matchState struct {
	from  matchRec
	start bool
	// morphs: its text's characters move from the other's, laid out at
	// its own size on the way.
	morphs bool
}

// noteMatch has the window note where id, of match, shows after each
// frame.
func (e *engine) noteMatch(id nodeID) {
	t, _ := e.matches.(*matchTable)
	if t == nil {
		t = &matchTable{recs: map[any]*matchRec{}}
		e.matches = t
		e.afterFrame(func() { e.recordMatches(t) })
	}
	for _, r := range t.nodes {
		if r.id == id && r.gen == e.n(id).gen {
			return
		}
	}
	t.nodes = append(t.nodes, movingRef{id, e.n(id).gen})
}

// recordMatches notes where the elements with a Match showed.
func (e *engine) recordMatches(t *matchTable) {
	live := t.nodes[:0]
	for _, r := range t.nodes {
		n := e.n(r.id)
		if n.gen != r.gen || n.flags&flagRemoved != 0 {
			continue
		}
		live = append(live, r)
		tr := transitionOf(e.style(r.id))
		if tr == nil || tr.Match == nil || !n.laid || !e.shown(r.id) {
			continue
		}
		rec := t.recs[tr.Match]
		if rec == nil {
			rec = &matchRec{}
			t.recs[tr.Match] = rec
		}
		var shot any
		if x := e.ext[r.id]; x != nil && x.content != nil && x.content.morphs() {
			shot = x.content.shot(e, r.id, rec.text)
		}
		*rec = matchRec{id: r.id, gen: r.gen, box: e.shownRect(r.id), look: *e.paintStyle(r.id), frame: e.stats.Frames, fly: tr.Fly, text: shot}
	}
	t.nodes = live
	for k, rec := range t.recs {
		if rec.frame < e.stats.Frames-1 {
			delete(t.recs, k)
		}
	}
}

// shownRect returns the box id shows in, in window DIPs: where the
// layout put it, moved and sized by what its transitions show.
func (e *engine) shownRect(id nodeID) Rect {
	r := e.absRect(id)
	if e.n(id).flags&flagMoving != 0 {
		m := e.ext[id].motion
		r.X += m.dx
		r.Y += m.dy
		if m.tracks[propSize] != nil && e.ext[id].motion.match != nil {
			r.W, r.H = m.w, m.h
		}
	}
	return r
}

// matched reports whether id, being made with a Match, comes from where
// the element of its Match showed in the frame before: its tracks start
// as it is first laid out (matchStart).
func (e *engine) matched(id nodeID, b *Style, tr *Transition) bool {
	e.noteMatch(id)
	t, _ := e.matches.(*matchTable)
	rec := t.recs[tr.Match]
	if rec == nil || rec.frame != e.stats.Frames || rec.id == id && rec.gen == e.n(id).gen || e.reduceMotion {
		return false
	}
	m := e.motionOf(id)
	m.match = &matchState{from: *rec, start: true}
	// Its text, if it morphs from the other's, is its own now.
	rec.text = nil
	e.n(id).flags |= flagEntering
	look := rec.look
	look.Pose = b.Pose
	if tr.Fly {
		// It fades in over the other.
		look.Opacity = style.Frac(0)
	}
	e.animate(id, &look, b, tr)
	if e.n(id).flags&flagMoving == 0 {
		e.startMoving(id, m)
	}
	return true
}

// matchStart starts the Position and Size tracks of id, of a Match, laid
// out for the first time at w×h, from the box of the element it came
// from: the size it shows now.
func (e *engine) matchStart(id nodeID, m *motionState, tr *Transition, w, h float32) (float32, float32) {
	ms := m.match.(*matchState)
	ms.start = false
	r := e.absRect(id)
	now := e.clock()
	pos := &track{}
	pos.jump([]float64{float64(ms.from.box.X - r.X), float64(ms.from.box.Y - r.Y)}, now)
	pos.to([]float64{0, 0}, tr.Animation, now)
	m.tracks[propPosition] = pos
	size := &track{}
	size.jump([]float64{float64(ms.from.box.W), float64(ms.from.box.H)}, now)
	size.to([]float64{float64(w), float64(h)}, tr.Animation, now)
	m.tracks[propSize] = size
	morphs := false
	if ms.from.text != nil {
		// A text with a Morph: its characters move from the other's,
		// which fade no more as it fades in.
		if x := e.ext[id]; x != nil && x.content != nil && x.content.matchFrom(e, id, ms.from.text) {
			morphs = true
			if tr.Fly {
				m.tracks[propOpacity] = nil
			}
		}
		ms.from.text = nil
	}
	ms.morphs = morphs
	e.startMoving(id, m)
	m.show(e.style(id))
	if tr.ScaleContent || morphs {
		// Laid out at its size: a morphing text's characters move to
		// where they show at rest, not wrapped in the box on its way.
		return w, h
	}
	return m.w, m.h
}
